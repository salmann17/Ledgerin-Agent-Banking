package app

import (
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/ledgerin/backend/internal/httpx"
	"github.com/ledgerin/backend/internal/ledger"
)

type adjustmentRow struct {
	DocumentID    int64             `json:"document_id"`
	DocNo         string            `json:"doc_no"`
	OccurredAt    time.Time         `json:"occurred_at"`
	CreatedByName *string           `json:"created_by_name"`
	FundingName   string            `json:"funding_name"`
	Kind          string            `json:"kind"`
	Amount        int64             `json:"amount"`
	AdminAmount   int64             `json:"admin_amount"`
	Note          *string           `json:"note"`
	Entries       []ledgerEntryView `json:"entries"`
}

func (a *App) ListAdjustments(w http.ResponseWriter, r *http.Request) {
	outletID, err := a.outletFromPath(r)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	id := identityOf(r)
	page, perPage := httpx.Pagination(r)

	from, err := httpx.QueryDate(r, "date_from", a.Loc, false)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	to, err := httpx.QueryDate(r, "date_to", a.Loc, true)
	if err != nil {
		httpx.Fail(w, err)
		return
	}

	where := `
		d.tenant_id = $1 AND d.outlet_id = $2 AND d.status = 'posted'
		AND ($3::timestamptz IS NULL OR d.occurred_at >= $3)
		AND ($4::timestamptz IS NULL OR d.occurred_at <= $4)`
	args := []any{id.TenantID, outletID, from, to}

	var total, totalDeposit, totalWithdrawal int64
	if err := a.Pool.QueryRow(r.Context(), `
		SELECT count(*),
		       COALESCE(sum(ba.amount) FILTER (WHERE ba.kind = 'deposit'),0),
		       COALESCE(sum(ba.amount + ba.admin_amount) FILTER (WHERE ba.kind = 'withdrawal'),0)
		FROM ledger_documents d JOIN balance_adjustments ba ON ba.document_id = d.id
		WHERE `+where, args...).Scan(&total, &totalDeposit, &totalWithdrawal); err != nil {
		httpx.Fail(w, err)
		return
	}

	rows, err := a.Pool.Query(r.Context(), `
		SELECT d.id, d.doc_no, d.occurred_at, u.full_name, fs.name,
		       ba.kind, ba.amount, ba.admin_amount, d.note
		FROM ledger_documents d
		JOIN balance_adjustments ba ON ba.document_id = d.id
		JOIN funding_sources fs ON fs.id = ba.funding_source_id
		LEFT JOIN users u ON u.id = d.created_by
		WHERE `+where+`
		ORDER BY d.occurred_at DESC, d.id DESC
		LIMIT $5 OFFSET $6`, append(args, perPage, (page-1)*perPage)...)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	defer rows.Close()

	list := []adjustmentRow{}
	ids := []int64{}
	for rows.Next() {
		var row adjustmentRow
		if err := rows.Scan(&row.DocumentID, &row.DocNo, &row.OccurredAt, &row.CreatedByName,
			&row.FundingName, &row.Kind, &row.Amount, &row.AdminAmount, &row.Note); err != nil {
			httpx.Fail(w, err)
			return
		}
		row.Entries = []ledgerEntryView{}
		list = append(list, row)
		ids = append(ids, row.DocumentID)
	}
	if err := rows.Err(); err != nil {
		httpx.Fail(w, err)
		return
	}

	entries, err := a.entriesByDocument(r.Context(), id.TenantID, ids)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	for i := range list {
		if found, ok := entries[list[i].DocumentID]; ok {
			list[i].Entries = found
		}
	}

	httpx.List(w, list, httpx.BuildMeta(page, perPage, total), map[string]any{
		"total_deposit":    totalDeposit,
		"total_withdrawal": totalWithdrawal,
		"balancing":        totalDeposit - totalWithdrawal,
	})
}

type adjustmentRequest struct {
	OutletID        int64   `json:"outlet_id"`
	FundingSourceID int64   `json:"funding_source_id"`
	Kind            string  `json:"kind"`
	Amount          int64   `json:"amount"`
	AdminAmount     int64   `json:"admin_amount"`
	Note            *string `json:"note"`
	OccurredAt      string  `json:"occurred_at"`
}

func (a *App) CreateAdjustment(w http.ResponseWriter, r *http.Request) {
	var req adjustmentRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.Fail(w, err)
		return
	}
	if req.Kind != "deposit" && req.Kind != "withdrawal" {
		httpx.Fail(w, httpx.BadRequest("jenis harus deposit atau withdrawal"))
		return
	}
	if req.Amount <= 0 {
		httpx.Fail(w, httpx.BadRequest("nominal wajib lebih dari nol"))
		return
	}
	if req.Kind == "deposit" && req.AdminAmount != 0 {
		httpx.Fail(w, httpx.BadRequest("tambah saldo tidak memakai biaya admin"))
		return
	}
	if req.AdminAmount < 0 {
		httpx.Fail(w, httpx.BadRequest("admin tidak boleh negatif"))
		return
	}

	id := identityOf(r)
	if err := a.authorizeOutlet(r.Context(), id, req.OutletID); err != nil {
		httpx.Fail(w, err)
		return
	}
	if err := a.assertFundingInOutlet(r.Context(), id.TenantID, req.OutletID, &req.FundingSourceID); err != nil {
		httpx.Fail(w, err)
		return
	}
	occurredAt, err := a.parseOccurredAt(req.OccurredAt)
	if err != nil {
		httpx.Fail(w, err)
		return
	}

	delta := req.Amount
	if req.Kind == "withdrawal" {
		delta = -(req.Amount + req.AdminAmount)
	}

	var documentID int64
	err = withTx(r.Context(), a, func(tx pgx.Tx) error {
		docID, err := ledger.Post(r.Context(), tx, ledger.Document{
			TenantID:   id.TenantID,
			OutletID:   req.OutletID,
			DocType:    ledger.DocBalanceAdjustment,
			OccurredAt: occurredAt,
			CreatedBy:  &id.UserID,
			Note:       req.Note,
		}, []ledger.Entry{{FundingSourceID: req.FundingSourceID, Delta: delta}})
		if err != nil {
			return err
		}
		documentID = docID
		_, err = tx.Exec(r.Context(), `
			INSERT INTO balance_adjustments (document_id, tenant_id, funding_source_id, kind, amount, admin_amount)
			VALUES ($1,$2,$3,$4,$5,$6)`,
			docID, id.TenantID, req.FundingSourceID, req.Kind, req.Amount, req.AdminAmount)
		return err
	})
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	a.respondDocument(w, r, documentID)
}

func (a *App) DeleteAdjustment(w http.ResponseWriter, r *http.Request) {
	a.voidDocument(w, r, ledger.DocBalanceAdjustment)
}
