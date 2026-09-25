package app

import (
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/ledgerin/backend/internal/httpx"
	"github.com/ledgerin/backend/internal/ledger"
)

type payrollRow struct {
	ID              int64      `json:"id"`
	OutletID        int64      `json:"outlet_id"`
	OutletName      string     `json:"outlet_name"`
	UserID          int64      `json:"user_id"`
	UserName        string     `json:"user_name"`
	PeriodYear      int        `json:"period_year"`
	PeriodMonth     int        `json:"period_month"`
	BaseSalary      int64      `json:"base_salary"`
	Allowance       int64      `json:"allowance"`
	Deduction       int64      `json:"deduction"`
	TotalSalary     int64      `json:"total_salary"`
	Status          string     `json:"status"`
	PaidAt          *time.Time `json:"paid_at"`
	RecordAsExpense bool       `json:"record_as_expense"`
	Note            *string    `json:"note"`
}

func (a *App) PayrollSummary(w http.ResponseWriter, r *http.Request) {
	id := identityOf(r)
	now := time.Now().In(a.Loc)
	year := httpx.QueryInt(r, "year", now.Year())
	month := httpx.QueryInt(r, "month", int(now.Month()))

	outletIDs, err := a.accessibleOutletIDs(r.Context(), id)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	if len(outletIDs) == 0 {
		httpx.Data(w, http.StatusOK, map[string]any{
			"total_month": 0, "total_year": 0, "paid_count": 0, "pending_count": 0,
		})
		return
	}

	var totalMonth, totalYear, paidCount, pendingCount int64
	err = a.Pool.QueryRow(r.Context(), `
		SELECT
			COALESCE(sum(total_salary) FILTER (WHERE period_month = $3),0),
			COALESCE(sum(total_salary),0),
			count(*) FILTER (WHERE period_month = $3 AND status = 'paid'),
			count(*) FILTER (WHERE period_month = $3 AND status = 'pending')
		FROM payrolls
		WHERE tenant_id = $1 AND outlet_id = ANY($2) AND period_year = $4 AND deleted_at IS NULL`,
		id.TenantID, outletIDs, month, year).
		Scan(&totalMonth, &totalYear, &paidCount, &pendingCount)
	if err != nil {
		httpx.Fail(w, err)
		return
	}

	httpx.Data(w, http.StatusOK, map[string]any{
		"period_year":   year,
		"period_month":  month,
		"total_month":   totalMonth,
		"total_year":    totalYear,
		"paid_count":    paidCount,
		"pending_count": pendingCount,
	})
}

func (a *App) ListPayrolls(w http.ResponseWriter, r *http.Request) {
	id := identityOf(r)
	page, perPage := httpx.Pagination(r)
	year := httpx.QueryInt(r, "year", 0)
	month := httpx.QueryInt(r, "month", 0)
	outletFilter := httpx.QueryInt64(r, "outlet_id")

	outletIDs, err := a.accessibleOutletIDs(r.Context(), id)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	if len(outletIDs) == 0 {
		httpx.List(w, []payrollRow{}, httpx.BuildMeta(page, perPage, 0), nil)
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
		p.tenant_id = $1 AND p.outlet_id = ANY($2) AND p.deleted_at IS NULL
		AND ($3 = 0 OR p.period_year = $3)
		AND ($4 = 0 OR p.period_month = $4)`
	args := []any{id.TenantID, outletIDs, year, month}

	var total, totalSalary int64
	if err := a.Pool.QueryRow(r.Context(), `
		SELECT count(*), COALESCE(sum(p.total_salary),0) FROM payrolls p WHERE `+where, args...).
		Scan(&total, &totalSalary); err != nil {
		httpx.Fail(w, err)
		return
	}

	rows, err := a.Pool.Query(r.Context(), `
		SELECT p.id, p.outlet_id, o.name, p.user_id, u.full_name,
		       p.period_year, p.period_month, p.base_salary, p.allowance, p.deduction,
		       p.total_salary, p.status, p.paid_at, p.record_as_expense, p.note
		FROM payrolls p
		JOIN outlets o ON o.id = p.outlet_id
		JOIN users u ON u.id = p.user_id
		WHERE `+where+`
		ORDER BY p.period_year DESC, p.period_month DESC, o.name, u.full_name
		LIMIT $5 OFFSET $6`, append(args, perPage, (page-1)*perPage)...)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	defer rows.Close()

	list := []payrollRow{}
	for rows.Next() {
		var p payrollRow
		if err := rows.Scan(&p.ID, &p.OutletID, &p.OutletName, &p.UserID, &p.UserName,
			&p.PeriodYear, &p.PeriodMonth, &p.BaseSalary, &p.Allowance, &p.Deduction,
			&p.TotalSalary, &p.Status, &p.PaidAt, &p.RecordAsExpense, &p.Note); err != nil {
			httpx.Fail(w, err)
			return
		}
		list = append(list, p)
	}
	if err := rows.Err(); err != nil {
		httpx.Fail(w, err)
		return
	}

	httpx.List(w, list, httpx.BuildMeta(page, perPage, total), map[string]any{"total_salary": totalSalary})
}

type payrollRequest struct {
	OutletID        int64   `json:"outlet_id"`
	UserID          int64   `json:"user_id"`
	PeriodYear      int     `json:"period_year"`
	PeriodMonth     int     `json:"period_month"`
	BaseSalary      int64   `json:"base_salary"`
	Allowance       int64   `json:"allowance"`
	Deduction       int64   `json:"deduction"`
	RecordAsExpense bool    `json:"record_as_expense"`
	Note            *string `json:"note"`
}

func (req payrollRequest) validate() error {
	if req.PeriodMonth < 1 || req.PeriodMonth > 12 {
		return httpx.BadRequest("bulan periode harus 1-12")
	}
	if req.PeriodYear < 2000 || req.PeriodYear > 2200 {
		return httpx.BadRequest("tahun periode tidak valid")
	}
	if req.BaseSalary < 0 || req.Allowance < 0 || req.Deduction < 0 {
		return httpx.BadRequest("komponen gaji tidak boleh negatif")
	}
	if req.BaseSalary+req.Allowance-req.Deduction <= 0 {
		return httpx.BadRequest("total gaji harus lebih dari nol")
	}
	return nil
}

func (a *App) CreatePayroll(w http.ResponseWriter, r *http.Request) {
	var req payrollRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.Fail(w, err)
		return
	}
	if err := req.validate(); err != nil {
		httpx.Fail(w, err)
		return
	}
	id := identityOf(r)
	if err := a.authorizeOutlet(r.Context(), id, req.OutletID); err != nil {
		httpx.Fail(w, err)
		return
	}

	var payrollID int64
	err := a.Pool.QueryRow(r.Context(), `
		INSERT INTO payrolls (tenant_id, outlet_id, user_id, period_year, period_month,
			base_salary, allowance, deduction, record_as_expense, note, created_by)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11) RETURNING id`,
		id.TenantID, req.OutletID, req.UserID, req.PeriodYear, req.PeriodMonth,
		req.BaseSalary, req.Allowance, req.Deduction, req.RecordAsExpense, req.Note, id.UserID).
		Scan(&payrollID)
	if err != nil {
		httpx.Fail(w, translateConflict(err, "penggajian pegawai untuk periode ini sudah ada"))
		return
	}
	httpx.Data(w, http.StatusCreated, map[string]any{
		"id":           payrollID,
		"total_salary": req.BaseSalary + req.Allowance - req.Deduction,
		"status":       "pending",
	})
}

func (a *App) UpdatePayroll(w http.ResponseWriter, r *http.Request) {
	payrollID, err := pathID(r, "payrollID")
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	var req payrollRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.Fail(w, err)
		return
	}
	if err := req.validate(); err != nil {
		httpx.Fail(w, err)
		return
	}
	id := identityOf(r)

	var outletID int64
	var status string
	err = a.Pool.QueryRow(r.Context(), `
		SELECT outlet_id, status FROM payrolls
		WHERE tenant_id = $1 AND id = $2 AND deleted_at IS NULL`, id.TenantID, payrollID).
		Scan(&outletID, &status)
	if err != nil {
		httpx.Fail(w, notFoundIfNoRows(err, "penggajian tidak ditemukan"))
		return
	}
	if status == "paid" {
		httpx.Fail(w, httpx.Unprocessable("penggajian yang sudah dibayar harus dikembalikan ke pending sebelum diubah"))
		return
	}
	if err := a.authorizeOutlet(r.Context(), id, outletID); err != nil {
		httpx.Fail(w, err)
		return
	}

	_, err = a.Pool.Exec(r.Context(), `
		UPDATE payrolls SET
			period_year = $3, period_month = $4, base_salary = $5, allowance = $6,
			deduction = $7, record_as_expense = $8, note = $9, updated_at = now()
		WHERE tenant_id = $1 AND id = $2`,
		id.TenantID, payrollID, req.PeriodYear, req.PeriodMonth, req.BaseSalary,
		req.Allowance, req.Deduction, req.RecordAsExpense, req.Note)
	if err != nil {
		httpx.Fail(w, translateConflict(err, "penggajian pegawai untuk periode ini sudah ada"))
		return
	}
	httpx.Data(w, http.StatusOK, map[string]any{
		"id":           payrollID,
		"total_salary": req.BaseSalary + req.Allowance - req.Deduction,
	})
}

type payrollStatusRequest struct {
	Status          string `json:"status"`
	FundingSourceID *int64 `json:"funding_source_id"`
	PaidAt          string `json:"paid_at"`
}

func (a *App) UpdatePayrollStatus(w http.ResponseWriter, r *http.Request) {
	payrollID, err := pathID(r, "payrollID")
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	var req payrollStatusRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.Fail(w, err)
		return
	}
	if req.Status != "paid" && req.Status != "pending" {
		httpx.Fail(w, httpx.BadRequest("status harus paid atau pending"))
		return
	}
	id := identityOf(r)

	var (
		outletID      int64
		status        string
		totalSalary   int64
		recordExpense bool
		documentID    *int64
		paidFundingID *int64
	)
	err = a.Pool.QueryRow(r.Context(), `
		SELECT outlet_id, status, total_salary, record_as_expense, document_id, funding_source_id
		FROM payrolls WHERE tenant_id = $1 AND id = $2 AND deleted_at IS NULL`,
		id.TenantID, payrollID).Scan(&outletID, &status, &totalSalary, &recordExpense, &documentID, &paidFundingID)
	if err != nil {
		httpx.Fail(w, notFoundIfNoRows(err, "penggajian tidak ditemukan"))
		return
	}
	if err := a.authorizeOutlet(r.Context(), id, outletID); err != nil {
		httpx.Fail(w, err)
		return
	}
	if status == req.Status {
		httpx.Data(w, http.StatusOK, map[string]any{"id": payrollID, "status": status})
		return
	}

	if req.Status == "pending" {
		err = withTx(r.Context(), a, func(tx pgx.Tx) error {
			if documentID != nil {
				if err := ledger.Void(r.Context(), tx, id.TenantID, *documentID, &id.UserID); err != nil {
					return err
				}
			}
			if _, err := tx.Exec(r.Context(), `
				DELETE FROM expenses WHERE tenant_id = $1 AND payroll_id = $2`, id.TenantID, payrollID); err != nil {
				return err
			}
			_, err := tx.Exec(r.Context(), `
				UPDATE payrolls SET status = 'pending', paid_at = NULL,
					funding_source_id = NULL, document_id = NULL, updated_at = now()
				WHERE tenant_id = $1 AND id = $2`, id.TenantID, payrollID)
			return err
		})
		if err != nil {
			httpx.Fail(w, err)
			return
		}
		affected := []int64{}
		if paidFundingID != nil {
			affected = append(affected, *paidFundingID)
		}
		httpx.Data(w, http.StatusOK, map[string]any{
			"id":           payrollID,
			"status":       "pending",
			"total_salary": totalSalary,
			"balances":     a.fundingSnapshots(r.Context(), id.TenantID, affected),
		})
		return
	}

	paidAt, err := a.parseOccurredAt(req.PaidAt)
	if err != nil {
		httpx.Fail(w, err)
		return
	}

	var fundingID *int64
	if recordExpense {
		resolved, err := a.resolveFunding(r.Context(), id.TenantID, outletID, req.FundingSourceID)
		if err != nil {
			httpx.Fail(w, err)
			return
		}
		fundingID = &resolved
	}

	err = withTx(r.Context(), a, func(tx pgx.Tx) error {
		var newDocID *int64
		if recordExpense && fundingID != nil {
			docID, err := ledger.Post(r.Context(), tx, ledger.Document{
				TenantID:   id.TenantID,
				OutletID:   outletID,
				DocType:    ledger.DocPayroll,
				OccurredAt: paidAt,
				CreatedBy:  &id.UserID,
				Note:       ptr("Pembayaran gaji pegawai"),
			}, []ledger.Entry{{FundingSourceID: *fundingID, Delta: -totalSalary}})
			if err != nil {
				return err
			}
			newDocID = &docID

			if _, err := tx.Exec(r.Context(), `
				INSERT INTO expenses (tenant_id, outlet_id, source, payroll_id, expense_date, amount, note, created_by)
				VALUES ($1,$2,'payroll',$3,$4,$5,$6,$7)`,
				id.TenantID, outletID, payrollID, paidAt, totalSalary, "Penggajian pegawai", id.UserID); err != nil {
				return err
			}
		}
		_, err := tx.Exec(r.Context(), `
			UPDATE payrolls SET status = 'paid', paid_at = $3, funding_source_id = $4,
				document_id = $5, updated_at = now()
			WHERE tenant_id = $1 AND id = $2`,
			id.TenantID, payrollID, paidAt, fundingID, newDocID)
		return err
	})
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	affected := []int64{}
	if fundingID != nil {
		affected = append(affected, *fundingID)
	}
	httpx.Data(w, http.StatusOK, map[string]any{
		"id":           payrollID,
		"status":       "paid",
		"total_salary": totalSalary,
		"balances":     a.fundingSnapshots(r.Context(), id.TenantID, affected),
	})
}

func (a *App) DeletePayroll(w http.ResponseWriter, r *http.Request) {
	payrollID, err := pathID(r, "payrollID")
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	id := identityOf(r)

	var outletID int64
	var status string
	var documentID *int64
	err = a.Pool.QueryRow(r.Context(), `
		SELECT outlet_id, status, document_id FROM payrolls
		WHERE tenant_id = $1 AND id = $2 AND deleted_at IS NULL`, id.TenantID, payrollID).
		Scan(&outletID, &status, &documentID)
	if err != nil {
		httpx.Fail(w, notFoundIfNoRows(err, "penggajian tidak ditemukan"))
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
		if _, err := tx.Exec(r.Context(), `
			DELETE FROM expenses WHERE tenant_id = $1 AND payroll_id = $2`, id.TenantID, payrollID); err != nil {
			return err
		}
		_, err := tx.Exec(r.Context(), `
			UPDATE payrolls SET deleted_at = now(), document_id = NULL, updated_at = now()
			WHERE tenant_id = $1 AND id = $2`, id.TenantID, payrollID)
		return err
	})
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.JSON(w, http.StatusNoContent, nil)
}
