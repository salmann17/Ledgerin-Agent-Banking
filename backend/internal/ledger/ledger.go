package ledger

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/ledgerin/backend/internal/httpx"
)

const (
	DocOpeningBalance    = "opening_balance"
	DocTransaction       = "transaction"
	DocBalanceTransfer   = "balance_transfer"
	DocBalanceAdjustment = "balance_adjustment"
	DocDebt              = "debt"
	DocDebtPayment       = "debt_payment"
	DocExpense           = "expense"
	DocPayroll           = "payroll"
)

var docPrefix = map[string]string{
	DocOpeningBalance:    "OPN",
	DocTransaction:       "TRX",
	DocBalanceTransfer:   "PDS",
	DocBalanceAdjustment: "ADJ",
	DocDebt:              "HTG",
	DocDebtPayment:       "HTB",
	DocExpense:           "EXP",
	DocPayroll:           "GAJ",
}

type Entry struct {
	FundingSourceID int64
	Delta           int64
}

type Document struct {
	TenantID            int64
	OutletID            int64
	CounterpartOutletID *int64
	DocType             string
	OccurredAt          time.Time
	CreatedBy           *int64
	Note                *string
	ReplacesDocumentID  *int64
}

func Post(ctx context.Context, tx pgx.Tx, doc Document, entries []Entry) (int64, error) {
	docNo, err := nextDocNo(ctx, tx, doc.TenantID, doc.DocType)
	if err != nil {
		return 0, err
	}

	var docID int64
	err = tx.QueryRow(ctx, `
		INSERT INTO ledger_documents (
			tenant_id, outlet_id, counterpart_outlet_id, doc_no, doc_type,
			status, occurred_at, created_by, replaces_document_id, note
		) VALUES ($1,$2,$3,$4,$5,'posted',$6,$7,$8,$9)
		RETURNING id`,
		doc.TenantID, doc.OutletID, doc.CounterpartOutletID, docNo, doc.DocType,
		doc.OccurredAt, doc.CreatedBy, doc.ReplacesDocumentID, doc.Note,
	).Scan(&docID)
	if err != nil {
		return 0, fmt.Errorf("insert ledger document: %w", err)
	}

	if err := writeEntries(ctx, tx, doc.TenantID, docID, doc.OccurredAt, entries); err != nil {
		return 0, err
	}
	return docID, nil
}

func Void(ctx context.Context, tx pgx.Tx, tenantID, documentID int64, actorID *int64) error {
	var status string
	var occurredAt time.Time
	err := tx.QueryRow(ctx, `
		SELECT status, occurred_at FROM ledger_documents
		WHERE tenant_id = $1 AND id = $2 FOR UPDATE`, tenantID, documentID).Scan(&status, &occurredAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return httpx.NotFound("dokumen tidak ditemukan")
	}
	if err != nil {
		return err
	}
	if status == "void" {
		return httpx.Conflict("dokumen sudah dibatalkan")
	}

	rows, err := tx.Query(ctx, `
		SELECT funding_source_id, sum(delta)::bigint
		FROM ledger_entries
		WHERE tenant_id = $1 AND document_id = $2
		GROUP BY funding_source_id`, tenantID, documentID)
	if err != nil {
		return err
	}
	var reversal []Entry
	for rows.Next() {
		var e Entry
		if err := rows.Scan(&e.FundingSourceID, &e.Delta); err != nil {
			rows.Close()
			return err
		}
		e.Delta = -e.Delta
		reversal = append(reversal, e)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}

	if err := writeEntries(ctx, tx, tenantID, documentID, time.Now(), reversal); err != nil {
		return err
	}

	_, err = tx.Exec(ctx, `
		UPDATE ledger_documents
		SET status = 'void', voided_at = now(), voided_by = $3
		WHERE tenant_id = $1 AND id = $2`, tenantID, documentID, actorID)
	return err
}

func writeEntries(ctx context.Context, tx pgx.Tx, tenantID, documentID int64, occurredAt time.Time, entries []Entry) error {
	merged := map[int64]int64{}
	for _, e := range entries {
		if e.FundingSourceID == 0 {
			continue
		}
		merged[e.FundingSourceID] += e.Delta
	}
	ids := make([]int64, 0, len(merged))
	for id := range merged {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })

	for _, fundingID := range ids {
		delta := merged[fundingID]

		var before int64
		var outletID int64
		err := tx.QueryRow(ctx, `
			SELECT b.balance, b.outlet_id
			FROM funding_source_balances b
			WHERE b.funding_source_id = $1 AND b.tenant_id = $2
			FOR UPDATE`, fundingID, tenantID).Scan(&before, &outletID)
		if errors.Is(err, pgx.ErrNoRows) {
			return httpx.NotFound("sumber dana tidak ditemukan")
		}
		if err != nil {
			return err
		}

		after := before + delta
		if after < 0 {
			var name string
			if err := tx.QueryRow(ctx, `SELECT name FROM funding_sources WHERE id = $1`, fundingID).Scan(&name); err != nil {
				name = "sumber dana"
			}
			return httpx.Unprocessable(fmt.Sprintf("saldo %s tidak mencukupi", name))
		}

		if _, err := tx.Exec(ctx, `
			INSERT INTO ledger_entries (
				tenant_id, document_id, outlet_id, funding_source_id,
				delta, balance_before, balance_after, occurred_at
			) VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`,
			tenantID, documentID, outletID, fundingID, delta, before, after, occurredAt); err != nil {
			return fmt.Errorf("insert ledger entry: %w", err)
		}

		if _, err := tx.Exec(ctx, `
			UPDATE funding_source_balances
			SET balance = $2, updated_at = now()
			WHERE funding_source_id = $1`, fundingID, after); err != nil {
			return err
		}
	}
	return nil
}

func nextDocNo(ctx context.Context, tx pgx.Tx, tenantID int64, docType string) (string, error) {
	prefix, ok := docPrefix[docType]
	if !ok {
		return "", fmt.Errorf("unknown doc type %q", docType)
	}
	var seq int64
	err := tx.QueryRow(ctx, `
		SELECT COALESCE(max(substring(doc_no FROM 5)::bigint), 0) + 1
		FROM ledger_documents
		WHERE tenant_id = $1 AND doc_no LIKE $2`, tenantID, prefix+"-%").Scan(&seq)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%s-%06d", prefix, seq), nil
}
