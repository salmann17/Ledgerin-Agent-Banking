package app

import (
	"net/http"

	"github.com/ledgerin/backend/internal/httpx"
)

type bankAccountResponse struct {
	ID            int64  `json:"id"`
	BankName      string `json:"bank_name"`
	AccountHolder string `json:"account_holder"`
	AccountNumber string `json:"account_number"`
}

func (a *App) ListBankAccounts(w http.ResponseWriter, r *http.Request) {
	id := identityOf(r)
	search := httpx.QueryString(r, "search")

	rows, err := a.Pool.Query(r.Context(), `
		SELECT id, bank_name, account_holder, account_number FROM bank_accounts
		WHERE tenant_id = $1
		  AND ($2::text IS NULL OR bank_name ILIKE '%' || $2 || '%'
		       OR account_number ILIKE '%' || $2 || '%'
		       OR account_holder ILIKE '%' || $2 || '%')
		ORDER BY bank_name, account_number`, id.TenantID, search)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	defer rows.Close()

	list := []bankAccountResponse{}
	for rows.Next() {
		var b bankAccountResponse
		if err := rows.Scan(&b.ID, &b.BankName, &b.AccountHolder, &b.AccountNumber); err != nil {
			httpx.Fail(w, err)
			return
		}
		list = append(list, b)
	}
	if err := rows.Err(); err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.Data(w, http.StatusOK, list)
}

type bankAccountRequest struct {
	BankName      string `json:"bank_name"`
	AccountHolder string `json:"account_holder"`
	AccountNumber string `json:"account_number"`
}

func (a *App) CreateBankAccount(w http.ResponseWriter, r *http.Request) {
	var req bankAccountRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.Fail(w, err)
		return
	}
	if req.BankName == "" || req.AccountHolder == "" || req.AccountNumber == "" {
		httpx.Fail(w, httpx.BadRequest("nama bank, pemilik rekening, dan nomor rekening wajib diisi"))
		return
	}
	id := identityOf(r)

	var b bankAccountResponse
	if err := a.Pool.QueryRow(r.Context(), `
		INSERT INTO bank_accounts (tenant_id, bank_name, account_holder, account_number)
		VALUES ($1,$2,$3,$4) RETURNING id, bank_name, account_holder, account_number`,
		id.TenantID, req.BankName, req.AccountHolder, req.AccountNumber).
		Scan(&b.ID, &b.BankName, &b.AccountHolder, &b.AccountNumber); err != nil {
		httpx.Fail(w, translateConflict(err, "rekening ini sudah terdaftar"))
		return
	}
	httpx.Data(w, http.StatusCreated, b)
}

func (a *App) UpdateBankAccount(w http.ResponseWriter, r *http.Request) {
	accountID, err := pathID(r, "accountID")
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	var req bankAccountRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.Fail(w, err)
		return
	}
	id := identityOf(r)

	var b bankAccountResponse
	if err := a.Pool.QueryRow(r.Context(), `
		UPDATE bank_accounts SET
			bank_name = COALESCE(NULLIF($3,''), bank_name),
			account_holder = COALESCE(NULLIF($4,''), account_holder),
			account_number = COALESCE(NULLIF($5,''), account_number),
			updated_at = now()
		WHERE tenant_id = $1 AND id = $2
		RETURNING id, bank_name, account_holder, account_number`,
		id.TenantID, accountID, req.BankName, req.AccountHolder, req.AccountNumber).
		Scan(&b.ID, &b.BankName, &b.AccountHolder, &b.AccountNumber); err != nil {
		httpx.Fail(w, notFoundIfNoRows(translateConflict(err, "rekening ini sudah terdaftar"), "rekening tidak ditemukan"))
		return
	}
	httpx.Data(w, http.StatusOK, b)
}

func (a *App) DeleteBankAccount(w http.ResponseWriter, r *http.Request) {
	accountID, err := pathID(r, "accountID")
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	id := identityOf(r)

	tag, err := a.Pool.Exec(r.Context(), `DELETE FROM bank_accounts WHERE tenant_id = $1 AND id = $2`,
		id.TenantID, accountID)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	if tag.RowsAffected() == 0 {
		httpx.Fail(w, httpx.NotFound("rekening tidak ditemukan"))
		return
	}
	httpx.JSON(w, http.StatusNoContent, nil)
}
