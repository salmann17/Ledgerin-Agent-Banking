package app

import (
	"context"
	"errors"
	"net/http"

	"github.com/jackc/pgx/v5"

	"github.com/ledgerin/backend/internal/httpx"
)

type autoAdminRule struct {
	ID           int64   `json:"id"`
	OutletID     int64   `json:"outlet_id"`
	TxType       string  `json:"tx_type"`
	TransferKind *string `json:"transfer_kind"`
	AmountFrom   int64   `json:"amount_from"`
	AmountTo     int64   `json:"amount_to"`
	AdminAmount  int64   `json:"admin_amount"`
	AdminType    string  `json:"admin_type"`
	IsActive     bool    `json:"is_active"`
}

func (a *App) ListAutoAdminRules(w http.ResponseWriter, r *http.Request) {
	outletID, err := a.outletFromPath(r)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	id := identityOf(r)

	var enabled bool
	if err := a.Pool.QueryRow(r.Context(), `
		SELECT auto_admin_enabled FROM outlets WHERE tenant_id = $1 AND id = $2`,
		id.TenantID, outletID).Scan(&enabled); err != nil {
		httpx.Fail(w, err)
		return
	}

	rows, err := a.Pool.Query(r.Context(), `
		SELECT id, outlet_id, tx_type, transfer_kind, amount_from, amount_to,
		       admin_amount, admin_type, is_active
		FROM auto_admin_rules
		WHERE tenant_id = $1 AND outlet_id = $2
		ORDER BY tx_type, amount_from`, id.TenantID, outletID)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	defer rows.Close()

	list := []autoAdminRule{}
	for rows.Next() {
		var rule autoAdminRule
		if err := rows.Scan(&rule.ID, &rule.OutletID, &rule.TxType, &rule.TransferKind,
			&rule.AmountFrom, &rule.AmountTo, &rule.AdminAmount, &rule.AdminType, &rule.IsActive); err != nil {
			httpx.Fail(w, err)
			return
		}
		list = append(list, rule)
	}
	if err := rows.Err(); err != nil {
		httpx.Fail(w, err)
		return
	}

	httpx.Data(w, http.StatusOK, map[string]any{"auto_admin_enabled": enabled, "rules": list})
}

type autoAdminRequest struct {
	OutletID     int64   `json:"outlet_id"`
	TxType       string  `json:"tx_type"`
	TransferKind *string `json:"transfer_kind"`
	AmountFrom   int64   `json:"amount_from"`
	AmountTo     int64   `json:"amount_to"`
	AdminAmount  int64   `json:"admin_amount"`
	AdminType    string  `json:"admin_type"`
	IsActive     *bool   `json:"is_active"`
}

func (req autoAdminRequest) validate() error {
	switch req.TxType {
	case "cash_withdrawal":
		if req.TransferKind != nil {
			return httpx.BadRequest("tarik tunai tidak memakai tipe transfer")
		}
	case "transfer":
		if req.TransferKind == nil {
			return httpx.BadRequest("tipe transfer wajib dipilih")
		}
		switch *req.TransferKind {
		case "same_bank", "interbank", "ewallet":
		default:
			return httpx.BadRequest("tipe transfer harus same_bank, interbank, atau ewallet")
		}
	default:
		return httpx.BadRequest("jenis transaksi harus cash_withdrawal atau transfer")
	}
	if req.AmountFrom < 0 || req.AmountTo < req.AmountFrom {
		return httpx.BadRequest("rentang nominal tidak valid")
	}
	if req.AdminAmount < 0 {
		return httpx.BadRequest("nominal admin tidak boleh negatif")
	}
	if req.AdminType != "in" && req.AdminType != "out" {
		return httpx.BadRequest("tipe admin harus in atau out")
	}
	return nil
}

func (a *App) assertNoOverlappingRule(ctx context.Context, tenantID int64, req autoAdminRequest, excludeID int64) error {
	if req.IsActive != nil && !*req.IsActive {
		return nil
	}
	var conflict int64
	err := a.Pool.QueryRow(ctx, `
		SELECT id FROM auto_admin_rules
		WHERE tenant_id = $1 AND outlet_id = $2 AND tx_type = $3
		  AND transfer_kind IS NOT DISTINCT FROM $4
		  AND is_active
		  AND id <> $5
		  AND amount_from <= $7 AND amount_to >= $6
		LIMIT 1`,
		tenantID, req.OutletID, req.TxType, req.TransferKind, excludeID, req.AmountFrom, req.AmountTo).Scan(&conflict)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	return httpx.Unprocessable("rentang nominal beririsan dengan aturan aktif lain untuk jenis transaksi yang sama")
}

func (a *App) CreateAutoAdminRule(w http.ResponseWriter, r *http.Request) {
	var req autoAdminRequest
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
	if err := a.assertNoOverlappingRule(r.Context(), id.TenantID, req, 0); err != nil {
		httpx.Fail(w, err)
		return
	}

	var rule autoAdminRule
	if err := a.Pool.QueryRow(r.Context(), `
		INSERT INTO auto_admin_rules (tenant_id, outlet_id, tx_type, transfer_kind,
			amount_from, amount_to, admin_amount, admin_type, is_active)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,COALESCE($9,true))
		RETURNING id, outlet_id, tx_type, transfer_kind, amount_from, amount_to, admin_amount, admin_type, is_active`,
		id.TenantID, req.OutletID, req.TxType, req.TransferKind,
		req.AmountFrom, req.AmountTo, req.AdminAmount, req.AdminType, req.IsActive).
		Scan(&rule.ID, &rule.OutletID, &rule.TxType, &rule.TransferKind,
			&rule.AmountFrom, &rule.AmountTo, &rule.AdminAmount, &rule.AdminType, &rule.IsActive); err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.Data(w, http.StatusCreated, rule)
}

func (a *App) UpdateAutoAdminRule(w http.ResponseWriter, r *http.Request) {
	ruleID, err := pathID(r, "ruleID")
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	var req autoAdminRequest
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
	if err := a.Pool.QueryRow(r.Context(), `
		SELECT outlet_id FROM auto_admin_rules WHERE tenant_id = $1 AND id = $2`,
		id.TenantID, ruleID).Scan(&outletID); err != nil {
		httpx.Fail(w, notFoundIfNoRows(err, "aturan tidak ditemukan"))
		return
	}
	if err := a.authorizeOutlet(r.Context(), id, outletID); err != nil {
		httpx.Fail(w, err)
		return
	}
	req.OutletID = outletID
	if err := a.assertNoOverlappingRule(r.Context(), id.TenantID, req, ruleID); err != nil {
		httpx.Fail(w, err)
		return
	}

	var rule autoAdminRule
	if err := a.Pool.QueryRow(r.Context(), `
		UPDATE auto_admin_rules SET tx_type = $3, transfer_kind = $4, amount_from = $5,
			amount_to = $6, admin_amount = $7, admin_type = $8,
			is_active = COALESCE($9, is_active), updated_at = now()
		WHERE tenant_id = $1 AND id = $2
		RETURNING id, outlet_id, tx_type, transfer_kind, amount_from, amount_to, admin_amount, admin_type, is_active`,
		id.TenantID, ruleID, req.TxType, req.TransferKind, req.AmountFrom,
		req.AmountTo, req.AdminAmount, req.AdminType, req.IsActive).
		Scan(&rule.ID, &rule.OutletID, &rule.TxType, &rule.TransferKind,
			&rule.AmountFrom, &rule.AmountTo, &rule.AdminAmount, &rule.AdminType, &rule.IsActive); err != nil {
		httpx.Fail(w, notFoundIfNoRows(err, "aturan tidak ditemukan"))
		return
	}
	httpx.Data(w, http.StatusOK, rule)
}

func (a *App) DeleteAutoAdminRule(w http.ResponseWriter, r *http.Request) {
	ruleID, err := pathID(r, "ruleID")
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	id := identityOf(r)

	var outletID int64
	if err := a.Pool.QueryRow(r.Context(), `
		SELECT outlet_id FROM auto_admin_rules WHERE tenant_id = $1 AND id = $2`,
		id.TenantID, ruleID).Scan(&outletID); err != nil {
		httpx.Fail(w, notFoundIfNoRows(err, "aturan tidak ditemukan"))
		return
	}
	if err := a.authorizeOutlet(r.Context(), id, outletID); err != nil {
		httpx.Fail(w, err)
		return
	}

	if _, err := a.Pool.Exec(r.Context(), `
		DELETE FROM auto_admin_rules WHERE tenant_id = $1 AND id = $2`, id.TenantID, ruleID); err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.JSON(w, http.StatusNoContent, nil)
}
