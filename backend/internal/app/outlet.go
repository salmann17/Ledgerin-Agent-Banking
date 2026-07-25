package app

import (
	"net/http"

	"github.com/jackc/pgx/v5"

	"github.com/ledgerin/backend/internal/httpx"
)

type outletResponse struct {
	ID               int64   `json:"id"`
	Name             string  `json:"name"`
	Address          *string `json:"address"`
	Is24h            bool    `json:"is_24h"`
	AutoAdminEnabled bool    `json:"auto_admin_enabled"`
	TotalStaff       int64   `json:"total_staff"`
}

func (a *App) ListOutlets(w http.ResponseWriter, r *http.Request) {
	id := identityOf(r)
	ids, err := a.accessibleOutletIDs(r.Context(), id)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	if len(ids) == 0 {
		httpx.Data(w, http.StatusOK, []outletResponse{})
		return
	}

	rows, err := a.Pool.Query(r.Context(), `
		SELECT o.id, o.name, o.address, o.is_24h, o.auto_admin_enabled,
		       count(u.id) FILTER (WHERE u.deleted_at IS NULL) AS total_staff
		FROM outlets o
		LEFT JOIN users u ON u.outlet_id = o.id
		WHERE o.tenant_id = $1 AND o.id = ANY($2) AND o.deleted_at IS NULL
		GROUP BY o.id
		ORDER BY o.id`, id.TenantID, ids)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	defer rows.Close()

	list := []outletResponse{}
	for rows.Next() {
		var o outletResponse
		if err := rows.Scan(&o.ID, &o.Name, &o.Address, &o.Is24h, &o.AutoAdminEnabled, &o.TotalStaff); err != nil {
			httpx.Fail(w, err)
			return
		}
		list = append(list, o)
	}
	if err := rows.Err(); err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.Data(w, http.StatusOK, list)
}

type outletRequest struct {
	Name             string  `json:"name"`
	Address          *string `json:"address"`
	Is24h            *bool   `json:"is_24h"`
	AutoAdminEnabled *bool   `json:"auto_admin_enabled"`
}

func (a *App) CreateOutlet(w http.ResponseWriter, r *http.Request) {
	id := identityOf(r)
	var req outletRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.Fail(w, err)
		return
	}
	if req.Name == "" {
		httpx.Fail(w, httpx.BadRequest("nama toko wajib diisi"))
		return
	}

	var out outletResponse
	err := a.Pool.QueryRow(r.Context(), `
		INSERT INTO outlets (tenant_id, name, address, is_24h, auto_admin_enabled)
		VALUES ($1,$2,$3,COALESCE($4,false),COALESCE($5,false))
		RETURNING id, name, address, is_24h, auto_admin_enabled`,
		id.TenantID, req.Name, req.Address, req.Is24h, req.AutoAdminEnabled).
		Scan(&out.ID, &out.Name, &out.Address, &out.Is24h, &out.AutoAdminEnabled)
	if err != nil {
		httpx.Fail(w, translateConflict(err, "nama toko sudah dipakai"))
		return
	}
	httpx.Data(w, http.StatusCreated, out)
}

func (a *App) GetOutlet(w http.ResponseWriter, r *http.Request) {
	outletID, err := a.outletFromPath(r)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	id := identityOf(r)

	var out outletResponse
	err = a.Pool.QueryRow(r.Context(), `
		SELECT o.id, o.name, o.address, o.is_24h, o.auto_admin_enabled,
		       count(u.id) FILTER (WHERE u.deleted_at IS NULL)
		FROM outlets o
		LEFT JOIN users u ON u.outlet_id = o.id
		WHERE o.tenant_id = $1 AND o.id = $2 AND o.deleted_at IS NULL
		GROUP BY o.id`, id.TenantID, outletID).
		Scan(&out.ID, &out.Name, &out.Address, &out.Is24h, &out.AutoAdminEnabled, &out.TotalStaff)
	if err != nil {
		httpx.Fail(w, notFoundIfNoRows(err, "outlet tidak ditemukan"))
		return
	}
	httpx.Data(w, http.StatusOK, out)
}

func (a *App) UpdateOutlet(w http.ResponseWriter, r *http.Request) {
	outletID, err := a.outletFromPath(r)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	var req outletRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.Fail(w, err)
		return
	}
	id := identityOf(r)

	var out outletResponse
	err = a.Pool.QueryRow(r.Context(), `
		UPDATE outlets SET
			name = COALESCE(NULLIF($3,''), name),
			address = COALESCE($4, address),
			is_24h = COALESCE($5, is_24h),
			auto_admin_enabled = COALESCE($6, auto_admin_enabled),
			updated_at = now()
		WHERE tenant_id = $1 AND id = $2 AND deleted_at IS NULL
		RETURNING id, name, address, is_24h, auto_admin_enabled`,
		id.TenantID, outletID, req.Name, req.Address, req.Is24h, req.AutoAdminEnabled).
		Scan(&out.ID, &out.Name, &out.Address, &out.Is24h, &out.AutoAdminEnabled)
	if err != nil {
		httpx.Fail(w, notFoundIfNoRows(translateConflict(err, "nama toko sudah dipakai"), "outlet tidak ditemukan"))
		return
	}
	httpx.Data(w, http.StatusOK, out)
}

func (a *App) DeleteOutlet(w http.ResponseWriter, r *http.Request) {
	outletID, err := a.outletFromPath(r)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	id := identityOf(r)

	tag, err := a.Pool.Exec(r.Context(), `
		UPDATE outlets SET deleted_at = now(), updated_at = now()
		WHERE tenant_id = $1 AND id = $2 AND deleted_at IS NULL`, id.TenantID, outletID)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	if tag.RowsAffected() == 0 {
		httpx.Fail(w, httpx.NotFound("outlet tidak ditemukan"))
		return
	}
	httpx.JSON(w, http.StatusNoContent, nil)
}

type toggleRequest struct {
	Enabled bool `json:"enabled"`
}

func (a *App) ToggleOutlet24h(w http.ResponseWriter, r *http.Request) {
	a.toggleOutletFlag(w, r, "is_24h")
}

func (a *App) ToggleOutletAutoAdmin(w http.ResponseWriter, r *http.Request) {
	a.toggleOutletFlag(w, r, "auto_admin_enabled")
}

func (a *App) toggleOutletFlag(w http.ResponseWriter, r *http.Request, column string) {
	outletID, err := a.outletFromPath(r)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	var req toggleRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.Fail(w, err)
		return
	}
	id := identityOf(r)

	query := `UPDATE outlets SET is_24h = $3, updated_at = now() WHERE tenant_id = $1 AND id = $2 AND deleted_at IS NULL RETURNING is_24h, auto_admin_enabled`
	if column == "auto_admin_enabled" {
		query = `UPDATE outlets SET auto_admin_enabled = $3, updated_at = now() WHERE tenant_id = $1 AND id = $2 AND deleted_at IS NULL RETURNING is_24h, auto_admin_enabled`
	}

	var is24h, autoAdmin bool
	if err := a.Pool.QueryRow(r.Context(), query, id.TenantID, outletID, req.Enabled).Scan(&is24h, &autoAdmin); err != nil {
		httpx.Fail(w, notFoundIfNoRows(err, "outlet tidak ditemukan"))
		return
	}
	httpx.Data(w, http.StatusOK, map[string]any{"is_24h": is24h, "auto_admin_enabled": autoAdmin})
}

func (a *App) outletExists(r *http.Request, tenantID, outletID int64) error {
	var ok bool
	err := a.Pool.QueryRow(r.Context(), `
		SELECT true FROM outlets WHERE tenant_id = $1 AND id = $2 AND deleted_at IS NULL`,
		tenantID, outletID).Scan(&ok)
	if err == pgx.ErrNoRows {
		return httpx.NotFound("outlet tidak ditemukan")
	}
	return err
}
