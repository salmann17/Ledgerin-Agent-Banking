package app

import (
	"context"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/ledgerin/backend/internal/httpx"
	"github.com/ledgerin/backend/internal/ledger"
)

type expenseRow struct {
	ID            int64     `json:"id"`
	OutletID      int64     `json:"outlet_id"`
	DocumentID    *int64    `json:"document_id"`
	Source        string    `json:"source"`
	FundingName   *string   `json:"funding_name"`
	ExpenseDate   time.Time `json:"expense_date"`
	Amount        int64     `json:"amount"`
	Note          *string   `json:"note"`
	CreatedByName *string   `json:"created_by_name"`
}

func (a *App) ListExpenses(w http.ResponseWriter, r *http.Request) {
	outletID, err := a.outletFromPath(r)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	id := identityOf(r)
	page, perPage := httpx.Pagination(r)
	month := httpx.QueryInt(r, "month", 0)
	year := httpx.QueryInt(r, "year", 0)

	where := `
		e.tenant_id = $1 AND e.outlet_id = $2 AND e.status = 'posted'
		AND ($3 = 0 OR EXTRACT(MONTH FROM e.expense_date) = $3)
		AND ($4 = 0 OR EXTRACT(YEAR FROM e.expense_date) = $4)`
	args := []any{id.TenantID, outletID, month, year}

	var total, totalAmount int64
	if err := a.Pool.QueryRow(r.Context(), `
		SELECT count(*), COALESCE(sum(e.amount),0) FROM expenses e WHERE `+where, args...).
		Scan(&total, &totalAmount); err != nil {
		httpx.Fail(w, err)
		return
	}

	rows, err := a.Pool.Query(r.Context(), `
		SELECT e.id, e.outlet_id, e.document_id, e.source, fs.name, e.expense_date, e.amount, e.note, u.full_name
		FROM expenses e
		LEFT JOIN funding_sources fs ON fs.id = e.funding_source_id
		LEFT JOIN users u ON u.id = e.created_by
		WHERE `+where+`
		ORDER BY e.expense_date DESC, e.id DESC
		LIMIT $5 OFFSET $6`, append(args, perPage, (page-1)*perPage)...)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	defer rows.Close()

	list := []expenseRow{}
	for rows.Next() {
		var e expenseRow
		if err := rows.Scan(&e.ID, &e.OutletID, &e.DocumentID, &e.Source, &e.FundingName,
			&e.ExpenseDate, &e.Amount, &e.Note, &e.CreatedByName); err != nil {
			httpx.Fail(w, err)
			return
		}
		list = append(list, e)
	}
	if err := rows.Err(); err != nil {
		httpx.Fail(w, err)
		return
	}

	httpx.List(w, list, httpx.BuildMeta(page, perPage, total), map[string]any{"total_amount": totalAmount})
}

type expenseRequest struct {
	OutletID        int64   `json:"outlet_id"`
	FundingSourceID *int64  `json:"funding_source_id"`
	ExpenseDate     string  `json:"expense_date"`
	Amount          int64   `json:"amount"`
	Note            *string `json:"note"`
}

func (a *App) CreateExpense(w http.ResponseWriter, r *http.Request) {
	var req expenseRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.Fail(w, err)
		return
	}
	if req.Amount <= 0 {
		httpx.Fail(w, httpx.BadRequest("nominal wajib lebih dari nol"))
		return
	}
	id := identityOf(r)
	if err := a.authorizeOutlet(r.Context(), id, req.OutletID); err != nil {
		httpx.Fail(w, err)
		return
	}

	fundingID, err := a.resolveFunding(r.Context(), id.TenantID, req.OutletID, req.FundingSourceID)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	occurredAt, err := a.parseOccurredAt(req.ExpenseDate)
	if err != nil {
		httpx.Fail(w, err)
		return
	}

	var expenseID int64
	err = withTx(r.Context(), a, func(tx pgx.Tx) error {
		docID, err := ledger.Post(r.Context(), tx, ledger.Document{
			TenantID:   id.TenantID,
			OutletID:   req.OutletID,
			DocType:    ledger.DocExpense,
			OccurredAt: occurredAt,
			CreatedBy:  &id.UserID,
			Note:       req.Note,
		}, []ledger.Entry{{FundingSourceID: fundingID, Delta: -req.Amount}})
		if err != nil {
			return err
		}
		return tx.QueryRow(r.Context(), `
			INSERT INTO expenses (tenant_id, outlet_id, source, document_id, funding_source_id,
				expense_date, amount, note, created_by)
			VALUES ($1,$2,'manual',$3,$4,$5,$6,$7,$8) RETURNING id`,
			id.TenantID, req.OutletID, docID, fundingID, occurredAt, req.Amount, req.Note, id.UserID).
			Scan(&expenseID)
	})
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.Data(w, http.StatusCreated, map[string]any{
		"id":       expenseID,
		"amount":   req.Amount,
		"balances": a.fundingSnapshots(r.Context(), id.TenantID, []int64{fundingID}),
	})
}

func (a *App) UpdateExpense(w http.ResponseWriter, r *http.Request) {
	expenseID, err := pathID(r, "expenseID")
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	var req expenseRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.Fail(w, err)
		return
	}
	if req.Amount <= 0 {
		httpx.Fail(w, httpx.BadRequest("nominal wajib lebih dari nol"))
		return
	}
	id := identityOf(r)

	var outletID int64
	var source string
	var documentID *int64
	err = a.Pool.QueryRow(r.Context(), `
		SELECT outlet_id, source, document_id FROM expenses
		WHERE tenant_id = $1 AND id = $2 AND status = 'posted'`, id.TenantID, expenseID).
		Scan(&outletID, &source, &documentID)
	if err != nil {
		httpx.Fail(w, notFoundIfNoRows(err, "pengeluaran tidak ditemukan"))
		return
	}
	if source != "manual" {
		httpx.Fail(w, httpx.Unprocessable("pengeluaran dari hutang atau penggajian diubah lewat fitur asalnya"))
		return
	}
	if err := a.authorizeOutlet(r.Context(), id, outletID); err != nil {
		httpx.Fail(w, err)
		return
	}
	if req.OutletID == 0 {
		req.OutletID = outletID
	}

	fundingID, err := a.resolveFunding(r.Context(), id.TenantID, req.OutletID, req.FundingSourceID)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	occurredAt, err := a.parseOccurredAt(req.ExpenseDate)
	if err != nil {
		httpx.Fail(w, err)
		return
	}

	var newID int64
	err = withTx(r.Context(), a, func(tx pgx.Tx) error {
		if documentID != nil {
			if err := ledger.Void(r.Context(), tx, id.TenantID, *documentID, &id.UserID); err != nil {
				return err
			}
		}
		if _, err := tx.Exec(r.Context(), `
			UPDATE expenses SET status = 'void', voided_at = now(), updated_at = now()
			WHERE tenant_id = $1 AND id = $2`, id.TenantID, expenseID); err != nil {
			return err
		}

		docID, err := ledger.Post(r.Context(), tx, ledger.Document{
			TenantID:           id.TenantID,
			OutletID:           req.OutletID,
			DocType:            ledger.DocExpense,
			OccurredAt:         occurredAt,
			CreatedBy:          &id.UserID,
			Note:               req.Note,
			ReplacesDocumentID: documentID,
		}, []ledger.Entry{{FundingSourceID: fundingID, Delta: -req.Amount}})
		if err != nil {
			return err
		}
		return tx.QueryRow(r.Context(), `
			INSERT INTO expenses (tenant_id, outlet_id, source, document_id, funding_source_id,
				expense_date, amount, note, created_by)
			VALUES ($1,$2,'manual',$3,$4,$5,$6,$7,$8) RETURNING id`,
			id.TenantID, req.OutletID, docID, fundingID, occurredAt, req.Amount, req.Note, id.UserID).
			Scan(&newID)
	})
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.Data(w, http.StatusOK, map[string]any{
		"id":       newID,
		"amount":   req.Amount,
		"balances": a.fundingSnapshots(r.Context(), id.TenantID, []int64{fundingID}),
	})
}

func (a *App) DeleteExpense(w http.ResponseWriter, r *http.Request) {
	expenseID, err := pathID(r, "expenseID")
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	id := identityOf(r)

	var outletID int64
	var source string
	var documentID *int64
	err = a.Pool.QueryRow(r.Context(), `
		SELECT outlet_id, source, document_id FROM expenses
		WHERE tenant_id = $1 AND id = $2 AND status = 'posted'`, id.TenantID, expenseID).
		Scan(&outletID, &source, &documentID)
	if err != nil {
		httpx.Fail(w, notFoundIfNoRows(err, "pengeluaran tidak ditemukan"))
		return
	}
	if source != "manual" {
		httpx.Fail(w, httpx.Unprocessable("pengeluaran dari hutang atau penggajian dibatalkan lewat fitur asalnya"))
		return
	}
	if err := a.authorizeOutlet(r.Context(), id, outletID); err != nil {
		httpx.Fail(w, err)
		return
	}

	err = withTx(r.Context(), a, func(tx pgx.Tx) error {
		if documentID != nil {
			if err := ledger.Void(r.Context(), tx, id.TenantID, *documentID, &id.UserID); err != nil {
				return err
			}
		}
		_, err := tx.Exec(r.Context(), `
			UPDATE expenses SET status = 'void', voided_at = now(), updated_at = now()
			WHERE tenant_id = $1 AND id = $2`, id.TenantID, expenseID)
		return err
	})
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.JSON(w, http.StatusNoContent, nil)
}

func (a *App) resolveFunding(ctx context.Context, tenantID, outletID int64, requested *int64) (int64, error) {
	if requested != nil {
		owner, err := a.fundingOutlet(ctx, tenantID, *requested)
		if err != nil {
			return 0, err
		}
		if owner != outletID {
			return 0, httpx.BadRequest("sumber dana bukan milik outlet ini")
		}
		return *requested, nil
	}
	fallback, err := a.defaultCashDrawer(ctx, tenantID, outletID)
	if err != nil {
		return 0, err
	}
	if fallback == nil {
		return 0, httpx.BadRequest("outlet belum punya laci cash, pilih sumber dana secara manual")
	}
	return *fallback, nil
}
