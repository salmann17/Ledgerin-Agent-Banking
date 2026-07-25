package app

import (
	"net/http"

	"github.com/ledgerin/backend/internal/httpx"
)

type customerResponse struct {
	ID       int64   `json:"id"`
	Name     string  `json:"name"`
	Whatsapp *string `json:"whatsapp"`
	Address  *string `json:"address"`
}

func (a *App) ListCustomers(w http.ResponseWriter, r *http.Request) {
	id := identityOf(r)
	search := httpx.QueryString(r, "search")

	rows, err := a.Pool.Query(r.Context(), `
		SELECT id, name, whatsapp, address FROM customers
		WHERE tenant_id = $1 AND deleted_at IS NULL
		  AND ($2::text IS NULL OR name ILIKE '%' || $2 || '%' OR whatsapp ILIKE '%' || $2 || '%')
		ORDER BY name`, id.TenantID, search)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	defer rows.Close()

	list := []customerResponse{}
	for rows.Next() {
		var c customerResponse
		if err := rows.Scan(&c.ID, &c.Name, &c.Whatsapp, &c.Address); err != nil {
			httpx.Fail(w, err)
			return
		}
		list = append(list, c)
	}
	if err := rows.Err(); err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.Data(w, http.StatusOK, list)
}

type customerRequest struct {
	Name     string  `json:"name"`
	Whatsapp *string `json:"whatsapp"`
	Address  *string `json:"address"`
}

func (a *App) CreateCustomer(w http.ResponseWriter, r *http.Request) {
	var req customerRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.Fail(w, err)
		return
	}
	if req.Name == "" {
		httpx.Fail(w, httpx.BadRequest("nama pelanggan wajib diisi"))
		return
	}
	id := identityOf(r)

	var c customerResponse
	if err := a.Pool.QueryRow(r.Context(), `
		INSERT INTO customers (tenant_id, name, whatsapp, address)
		VALUES ($1,$2,$3,$4) RETURNING id, name, whatsapp, address`,
		id.TenantID, req.Name, req.Whatsapp, req.Address).
		Scan(&c.ID, &c.Name, &c.Whatsapp, &c.Address); err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.Data(w, http.StatusCreated, c)
}

func (a *App) UpdateCustomer(w http.ResponseWriter, r *http.Request) {
	customerID, err := pathID(r, "customerID")
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	var req customerRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.Fail(w, err)
		return
	}
	id := identityOf(r)

	var c customerResponse
	if err := a.Pool.QueryRow(r.Context(), `
		UPDATE customers SET
			name = COALESCE(NULLIF($3,''), name),
			whatsapp = COALESCE($4, whatsapp),
			address = COALESCE($5, address),
			updated_at = now()
		WHERE tenant_id = $1 AND id = $2 AND deleted_at IS NULL
		RETURNING id, name, whatsapp, address`,
		id.TenantID, customerID, req.Name, req.Whatsapp, req.Address).
		Scan(&c.ID, &c.Name, &c.Whatsapp, &c.Address); err != nil {
		httpx.Fail(w, notFoundIfNoRows(err, "pelanggan tidak ditemukan"))
		return
	}
	httpx.Data(w, http.StatusOK, c)
}

func (a *App) DeleteCustomer(w http.ResponseWriter, r *http.Request) {
	customerID, err := pathID(r, "customerID")
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	id := identityOf(r)

	var openDebts int64
	if err := a.Pool.QueryRow(r.Context(), `
		SELECT count(*) FROM debts
		WHERE tenant_id = $1 AND customer_id = $2 AND status = 'unpaid'`,
		id.TenantID, customerID).Scan(&openDebts); err != nil {
		httpx.Fail(w, err)
		return
	}
	if openDebts > 0 {
		httpx.Fail(w, httpx.Unprocessable("pelanggan masih punya hutang belum lunas"))
		return
	}

	tag, err := a.Pool.Exec(r.Context(), `
		UPDATE customers SET deleted_at = now(), updated_at = now()
		WHERE tenant_id = $1 AND id = $2 AND deleted_at IS NULL`, id.TenantID, customerID)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	if tag.RowsAffected() == 0 {
		httpx.Fail(w, httpx.NotFound("pelanggan tidak ditemukan"))
		return
	}
	httpx.JSON(w, http.StatusNoContent, nil)
}
