package app

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"

	"github.com/ledgerin/backend/internal/httpx"
)

type permissionEntry struct {
	Key     string `json:"key"`
	Group   string `json:"group"`
	Label   string `json:"label"`
	Allowed bool   `json:"allowed"`
}

func (a *App) GetPermissions(w http.ResponseWriter, r *http.Request) {
	role := chi.URLParam(r, "role")
	if role != "staff" && role != "supervisor" {
		httpx.Fail(w, httpx.BadRequest("role harus staff atau supervisor"))
		return
	}
	id := identityOf(r)

	rows, err := a.Pool.Query(r.Context(), `
		SELECT permission_key, allowed FROM role_permissions
		WHERE tenant_id = $1 AND role = $2`, id.TenantID, role)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	defer rows.Close()

	stored := map[string]bool{}
	for rows.Next() {
		var key string
		var allowed bool
		if err := rows.Scan(&key, &allowed); err != nil {
			httpx.Fail(w, err)
			return
		}
		stored[key] = allowed
	}
	if err := rows.Err(); err != nil {
		httpx.Fail(w, err)
		return
	}

	catalog := permissionsFor(role)
	list := make([]permissionEntry, 0, len(catalog))
	for _, item := range catalog {
		allowed, ok := stored[item.Key]
		if !ok {
			allowed = item.Default
		}
		list = append(list, permissionEntry{Key: item.Key, Group: item.Group, Label: item.Label, Allowed: allowed})
	}
	httpx.Data(w, http.StatusOK, list)
}

type updatePermissionsRequest struct {
	Permissions map[string]bool `json:"permissions"`
}

func (a *App) UpdatePermissions(w http.ResponseWriter, r *http.Request) {
	role := chi.URLParam(r, "role")
	if role != "staff" && role != "supervisor" {
		httpx.Fail(w, httpx.BadRequest("role harus staff atau supervisor"))
		return
	}
	var req updatePermissionsRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.Fail(w, err)
		return
	}
	id := identityOf(r)

	valid := map[string]struct{}{}
	for _, item := range permissionsFor(role) {
		valid[item.Key] = struct{}{}
	}
	keys := make([]string, 0, len(req.Permissions))
	values := make([]bool, 0, len(req.Permissions))
	for key, allowed := range req.Permissions {
		if _, ok := valid[key]; !ok {
			httpx.Fail(w, httpx.BadRequest("permission tidak dikenal: "+key))
			return
		}
		keys = append(keys, key)
		values = append(values, allowed)
	}

	err := withTx(r.Context(), a, func(tx pgx.Tx) error {
		_, err := tx.Exec(r.Context(), `
			INSERT INTO role_permissions (tenant_id, role, permission_key, allowed)
			SELECT $1, $2, k, v FROM unnest($3::text[], $4::bool[]) AS t(k, v)
			ON CONFLICT (tenant_id, role, permission_key)
			DO UPDATE SET allowed = EXCLUDED.allowed, updated_at = now()`,
			id.TenantID, role, keys, values)
		return err
	})
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	a.GetPermissions(w, r)
}
