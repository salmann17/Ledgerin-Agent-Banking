package app

import (
	"net/http"

	"github.com/jackc/pgx/v5"

	"github.com/ledgerin/backend/internal/httpx"
)

type supervisorAssignment struct {
	ID         int64   `json:"id"`
	UserID     int64   `json:"user_id"`
	UserName   string  `json:"user_name"`
	OutletID   *int64  `json:"outlet_id"`
	OutletName *string `json:"outlet_name"`
}

func (a *App) GetSupervisorSettings(w http.ResponseWriter, r *http.Request) {
	id := identityOf(r)

	var mode string
	if err := a.Pool.QueryRow(r.Context(), `SELECT supervisor_mode FROM tenants WHERE id = $1`, id.TenantID).Scan(&mode); err != nil {
		httpx.Fail(w, err)
		return
	}

	rows, err := a.Pool.Query(r.Context(), `
		SELECT sa.id, sa.user_id, u.full_name, sa.outlet_id, o.name
		FROM supervisor_assignments sa
		JOIN users u ON u.id = sa.user_id
		LEFT JOIN outlets o ON o.id = sa.outlet_id
		WHERE sa.tenant_id = $1
		ORDER BY sa.outlet_id NULLS FIRST`, id.TenantID)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	defer rows.Close()

	list := []supervisorAssignment{}
	for rows.Next() {
		var s supervisorAssignment
		if err := rows.Scan(&s.ID, &s.UserID, &s.UserName, &s.OutletID, &s.OutletName); err != nil {
			httpx.Fail(w, err)
			return
		}
		list = append(list, s)
	}
	if err := rows.Err(); err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.Data(w, http.StatusOK, map[string]any{"supervisor_mode": mode, "assignments": list})
}

type supervisorModeRequest struct {
	SupervisorMode string `json:"supervisor_mode"`
}

func (a *App) UpdateSupervisorMode(w http.ResponseWriter, r *http.Request) {
	id := identityOf(r)
	var req supervisorModeRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.Fail(w, err)
		return
	}
	if req.SupervisorMode != "central" && req.SupervisorMode != "per_outlet" {
		httpx.Fail(w, httpx.BadRequest("mode supervisor harus central atau per_outlet"))
		return
	}

	err := withTx(r.Context(), a, func(tx pgx.Tx) error {
		if _, err := tx.Exec(r.Context(), `
			UPDATE tenants SET supervisor_mode = $2, updated_at = now() WHERE id = $1`,
			id.TenantID, req.SupervisorMode); err != nil {
			return err
		}
		_, err := tx.Exec(r.Context(), `DELETE FROM supervisor_assignments WHERE tenant_id = $1`, id.TenantID)
		return err
	})
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.Data(w, http.StatusOK, map[string]any{"supervisor_mode": req.SupervisorMode})
}

type assignSupervisorRequest struct {
	UserID   int64  `json:"user_id"`
	OutletID *int64 `json:"outlet_id"`
}

func (a *App) AssignSupervisor(w http.ResponseWriter, r *http.Request) {
	id := identityOf(r)
	var req assignSupervisorRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.Fail(w, err)
		return
	}

	var mode string
	if err := a.Pool.QueryRow(r.Context(), `SELECT supervisor_mode FROM tenants WHERE id = $1`, id.TenantID).Scan(&mode); err != nil {
		httpx.Fail(w, err)
		return
	}
	if mode == "central" && req.OutletID != nil {
		httpx.Fail(w, httpx.BadRequest("mode saat ini satu supervisor untuk semua cabang, outlet tidak perlu diisi"))
		return
	}
	if mode == "per_outlet" && req.OutletID == nil {
		httpx.Fail(w, httpx.BadRequest("mode saat ini supervisor per cabang, outlet wajib diisi"))
		return
	}
	if req.OutletID != nil {
		if err := a.outletExists(r, id.TenantID, *req.OutletID); err != nil {
			httpx.Fail(w, err)
			return
		}
	}

	var role string
	err := a.Pool.QueryRow(r.Context(), `
		SELECT role FROM users WHERE tenant_id = $1 AND id = $2 AND deleted_at IS NULL`,
		id.TenantID, req.UserID).Scan(&role)
	if err != nil {
		httpx.Fail(w, notFoundIfNoRows(err, "user tidak ditemukan"))
		return
	}
	if role != "supervisor" {
		httpx.Fail(w, httpx.BadRequest("user yang dipilih bukan supervisor"))
		return
	}

	var assignmentID int64
	err = a.Pool.QueryRow(r.Context(), `
		INSERT INTO supervisor_assignments (tenant_id, user_id, outlet_id)
		VALUES ($1,$2,$3) RETURNING id`, id.TenantID, req.UserID, req.OutletID).Scan(&assignmentID)
	if err != nil {
		httpx.Fail(w, translateConflict(err, "supervisor untuk cakupan ini sudah ada"))
		return
	}
	httpx.Data(w, http.StatusCreated, map[string]any{"id": assignmentID})
}

func (a *App) RemoveSupervisor(w http.ResponseWriter, r *http.Request) {
	assignmentID, err := pathID(r, "assignmentID")
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	id := identityOf(r)

	tag, err := a.Pool.Exec(r.Context(), `
		DELETE FROM supervisor_assignments WHERE tenant_id = $1 AND id = $2`, id.TenantID, assignmentID)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	if tag.RowsAffected() == 0 {
		httpx.Fail(w, httpx.NotFound("penugasan supervisor tidak ditemukan"))
		return
	}
	httpx.JSON(w, http.StatusNoContent, nil)
}
