package app

import (
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/ledgerin/backend/internal/httpx"
	"github.com/ledgerin/backend/internal/ledger"
)

type debtRow struct {
	ID              int64             `json:"id"`
	OutletID        int64             `json:"outlet_id"`
	OutletName      string            `json:"outlet_name"`
	CustomerID      int64             `json:"customer_id"`
	CustomerName    string            `json:"customer_name"`
	CustomerWA      *string           `json:"customer_whatsapp"`
	FundingName     string            `json:"funding_name"`
	BorrowedAt      time.Time         `json:"borrowed_at"`
	Amount          int64             `json:"amount"`
	Description     *string           `json:"description"`
	RecordAsExpense bool              `json:"record_as_expense"`
	Status          string            `json:"status"`
	PaidAt          *time.Time        `json:"paid_at"`
	Entries         []ledgerEntryView `json:"entries"`
}

func (a *App) ListDebts(w http.ResponseWriter, r *http.Request) {
	id := identityOf(r)
	page, perPage := httpx.Pagination(r)
	status := httpx.QueryString(r, "status")
	outletFilter := httpx.QueryInt64(r, "outlet_id")

	outletIDs, err := a.accessibleOutletIDs(r.Context(), id)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	if len(outletIDs) == 0 {
		httpx.List(w, []debtRow{}, httpx.BuildMeta(page, perPage, 0), map[string]any{"total_amount": 0})
		return
	}
	if outletFilter != nil {
		if err := a.authorizeOutlet(r.Context(), id, *outletFilter); err != nil {
			httpx.Fail(w, err)
			return
		}
		outletIDs = []int64{*outletFilter}
	}

	where := `
		d.tenant_id = $1 AND d.outlet_id = ANY($2)
		AND ($3::text IS NULL OR d.status = $3)`
	args := []any{id.TenantID, outletIDs, status}

	var total, totalAmount int64
	if err := a.Pool.QueryRow(r.Context(), `
		SELECT count(*), COALESCE(sum(d.amount) FILTER (WHERE d.status = 'unpaid'),0)
		FROM debts d WHERE `+where, args...).Scan(&total, &totalAmount); err != nil {
		httpx.Fail(w, err)
		return
	}

	rows, err := a.Pool.Query(r.Context(), `
		SELECT d.id, d.outlet_id, o.name, d.customer_id, c.name, c.whatsapp, fs.name,
		       d.borrowed_at, d.amount, d.description, d.record_as_expense, d.status, d.paid_at,
		       d.document_id
		FROM debts d
		JOIN outlets o ON o.id = d.outlet_id
		JOIN customers c ON c.id = d.customer_id
		JOIN funding_sources fs ON fs.id = d.funding_source_id
		WHERE `+where+`
		ORDER BY d.borrowed_at DESC, d.id DESC
		LIMIT $4 OFFSET $5`, append(args, perPage, (page-1)*perPage)...)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	defer rows.Close()

	list := []debtRow{}
	ids := []int64{}
	docIDs := map[int64]int64{}
	for rows.Next() {
		var d debtRow
		var documentID int64
		if err := rows.Scan(&d.ID, &d.OutletID, &d.OutletName, &d.CustomerID, &d.CustomerName,
			&d.CustomerWA, &d.FundingName, &d.BorrowedAt, &d.Amount, &d.Description,
			&d.RecordAsExpense, &d.Status, &d.PaidAt, &documentID); err != nil {
			httpx.Fail(w, err)
			return
		}
		d.Entries = []ledgerEntryView{}
		list = append(list, d)
		ids = append(ids, documentID)
		docIDs[d.ID] = documentID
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
		if found, ok := entries[docIDs[list[i].ID]]; ok {
			list[i].Entries = found
		}
	}

	httpx.List(w, list, httpx.BuildMeta(page, perPage, total), map[string]any{"total_unpaid": totalAmount})
}

type debtRequest struct {
	OutletID        int64   `json:"outlet_id"`
	CustomerID      int64   `json:"customer_id"`
	FundingSourceID *int64  `json:"funding_source_id"`
	BorrowedAt      string  `json:"borrowed_at"`
	Amount          int64   `json:"amount"`
	Description     *string `json:"description"`
	RecordAsExpense bool    `json:"record_as_expense"`
}

func (a *App) CreateDebt(w http.ResponseWriter, r *http.Request) {
	var req debtRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.Fail(w, err)
		return
	}
	if req.Amount <= 0 {
		httpx.Fail(w, httpx.BadRequest("nominal hutang wajib lebih dari nol"))
		return
	}
	id := identityOf(r)
	if err := a.authorizeOutlet(r.Context(), id, req.OutletID); err != nil {
		httpx.Fail(w, err)
		return
	}

	var customerExists bool
	err := a.Pool.QueryRow(r.Context(), `
		SELECT true FROM customers WHERE tenant_id = $1 AND id = $2 AND deleted_at IS NULL`,
		id.TenantID, req.CustomerID).Scan(&customerExists)
	if err != nil {
		httpx.Fail(w, notFoundIfNoRows(err, "pelanggan tidak ditemukan"))
		return
	}

	fundingID, err := a.resolveFunding(r.Context(), id.TenantID, req.OutletID, req.FundingSourceID)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	occurredAt, err := a.parseOccurredAt(req.BorrowedAt)
	if err != nil {
		httpx.Fail(w, err)
		return
	}

	var debtID int64
	err = withTx(r.Context(), a, func(tx pgx.Tx) error {
		docID, err := ledger.Post(r.Context(), tx, ledger.Document{
			TenantID:   id.TenantID,
			OutletID:   req.OutletID,
			DocType:    ledger.DocDebt,
			OccurredAt: occurredAt,
			CreatedBy:  &id.UserID,
			Note:       req.Description,
		}, []ledger.Entry{{FundingSourceID: fundingID, Delta: -req.Amount}})
		if err != nil {
			return err
		}

		if err := tx.QueryRow(r.Context(), `
			INSERT INTO debts (tenant_id, outlet_id, customer_id, document_id, funding_source_id,
				borrowed_at, amount, description, record_as_expense, created_by)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10) RETURNING id`,
			id.TenantID, req.OutletID, req.CustomerID, docID, fundingID,
			occurredAt, req.Amount, req.Description, req.RecordAsExpense, id.UserID).Scan(&debtID); err != nil {
			return err
		}

		if req.RecordAsExpense {
			_, err = tx.Exec(r.Context(), `
				INSERT INTO expenses (tenant_id, outlet_id, source, debt_id, expense_date, amount, note, created_by)
				VALUES ($1,$2,'debt',$3,$4,$5,$6,$7)`,
				id.TenantID, req.OutletID, debtID, occurredAt, req.Amount,
				"Hutang pelanggan dicatat sebagai pengeluaran", id.UserID)
		}
		return err
	})
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.Data(w, http.StatusCreated, map[string]any{
		"id":       debtID,
		"amount":   req.Amount,
		"balances": a.fundingSnapshots(r.Context(), id.TenantID, []int64{fundingID}),
	})
}

type debtPaymentRequest struct {
	FundingSourceID *int64 `json:"funding_source_id"`
	PaidAt          string `json:"paid_at"`
}

func (a *App) PayDebt(w http.ResponseWriter, r *http.Request) {
	debtID, err := pathID(r, "debtID")
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	var req debtPaymentRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.Fail(w, err)
		return
	}
	id := identityOf(r)

	var (
		outletID      int64
		amount        int64
		status        string
		debtFundingID int64
		recordExpense bool
	)
	err = a.Pool.QueryRow(r.Context(), `
		SELECT outlet_id, amount, status, funding_source_id, record_as_expense
		FROM debts WHERE tenant_id = $1 AND id = $2`, id.TenantID, debtID).
		Scan(&outletID, &amount, &status, &debtFundingID, &recordExpense)
	if err != nil {
		httpx.Fail(w, notFoundIfNoRows(err, "hutang tidak ditemukan"))
		return
	}
	if status == "paid" {
		httpx.Fail(w, httpx.Conflict("hutang sudah lunas"))
		return
	}
	if err := a.authorizeOutlet(r.Context(), id, outletID); err != nil {
		httpx.Fail(w, err)
		return
	}

	fundingID := debtFundingID
	if req.FundingSourceID != nil {
		resolved, err := a.resolveFunding(r.Context(), id.TenantID, outletID, req.FundingSourceID)
		if err != nil {
			httpx.Fail(w, err)
			return
		}
		fundingID = resolved
	}
	paidAt, err := a.parseOccurredAt(req.PaidAt)
	if err != nil {
		httpx.Fail(w, err)
		return
	}

	err = withTx(r.Context(), a, func(tx pgx.Tx) error {
		docID, err := ledger.Post(r.Context(), tx, ledger.Document{
			TenantID:   id.TenantID,
			OutletID:   outletID,
			DocType:    ledger.DocDebtPayment,
			OccurredAt: paidAt,
			CreatedBy:  &id.UserID,
			Note:       ptr("Pelunasan hutang pelanggan"),
		}, []ledger.Entry{{FundingSourceID: fundingID, Delta: amount}})
		if err != nil {
			return err
		}

		if _, err := tx.Exec(r.Context(), `
			INSERT INTO debt_payments (tenant_id, debt_id, document_id, funding_source_id, amount, paid_at, created_by)
			VALUES ($1,$2,$3,$4,$5,$6,$7)`,
			id.TenantID, debtID, docID, fundingID, amount, paidAt, id.UserID); err != nil {
			return err
		}

		if _, err := tx.Exec(r.Context(), `
			UPDATE debts SET status = 'paid', paid_at = $3, updated_at = now()
			WHERE tenant_id = $1 AND id = $2`, id.TenantID, debtID, paidAt); err != nil {
			return err
		}

		if recordExpense {
			_, err = tx.Exec(r.Context(), `
				UPDATE expenses SET status = 'void', voided_at = now(), updated_at = now()
				WHERE tenant_id = $1 AND debt_id = $2 AND status = 'posted'`, id.TenantID, debtID)
		}
		return err
	})
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.Data(w, http.StatusOK, map[string]any{
		"id":       debtID,
		"status":   "paid",
		"amount":   amount,
		"balances": a.fundingSnapshots(r.Context(), id.TenantID, []int64{fundingID}),
	})
}

func (a *App) DeleteDebt(w http.ResponseWriter, r *http.Request) {
	debtID, err := pathID(r, "debtID")
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	id := identityOf(r)

	var outletID, documentID int64
	var status string
	err = a.Pool.QueryRow(r.Context(), `
		SELECT outlet_id, document_id, status FROM debts WHERE tenant_id = $1 AND id = $2`,
		id.TenantID, debtID).Scan(&outletID, &documentID, &status)
	if err != nil {
		httpx.Fail(w, notFoundIfNoRows(err, "hutang tidak ditemukan"))
		return
	}
	if status == "paid" {
		httpx.Fail(w, httpx.Unprocessable("hutang yang sudah lunas tidak bisa dihapus"))
		return
	}
	if err := a.authorizeOutlet(r.Context(), id, outletID); err != nil {
		httpx.Fail(w, err)
		return
	}

	err = withTx(r.Context(), a, func(tx pgx.Tx) error {
		if err := ledger.Void(r.Context(), tx, id.TenantID, documentID, &id.UserID); err != nil {
			return err
		}
		if _, err := tx.Exec(r.Context(), `
			DELETE FROM expenses WHERE tenant_id = $1 AND debt_id = $2`, id.TenantID, debtID); err != nil {
			return err
		}
		_, err := tx.Exec(r.Context(), `DELETE FROM debts WHERE tenant_id = $1 AND id = $2`, id.TenantID, debtID)
		return err
	})
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.JSON(w, http.StatusNoContent, nil)
}
