package app

import (
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/ledgerin/backend/internal/auth"
	"github.com/ledgerin/backend/internal/httpx"
)

type userResponse struct {
	ID        int64   `json:"id"`
	OutletID  *int64  `json:"outlet_id"`
	Email     string  `json:"email"`
	Username  string  `json:"username"`
	FullName  string  `json:"full_name"`
	FirstName *string `json:"first_name"`
	LastName  *string `json:"last_name"`
	Whatsapp  *string `json:"whatsapp"`
	Role      string  `json:"role"`
	IsActive  bool    `json:"is_active"`
}

const userColumns = `id, outlet_id, email, username, full_name, first_name, last_name, whatsapp, role, is_active`

func scanUser(row pgx.Row) (userResponse, error) {
	var u userResponse
	err := row.Scan(&u.ID, &u.OutletID, &u.Email, &u.Username, &u.FullName,
		&u.FirstName, &u.LastName, &u.Whatsapp, &u.Role, &u.IsActive)
	return u, err
}

func (a *App) ListOutletUsers(w http.ResponseWriter, r *http.Request) {
	outletID, err := a.outletFromPath(r)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	id := identityOf(r)

	rows, err := a.Pool.Query(r.Context(), `
		SELECT `+userColumns+` FROM users
		WHERE tenant_id = $1 AND outlet_id = $2 AND deleted_at IS NULL
		ORDER BY role, id`, id.TenantID, outletID)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	defer rows.Close()

	list := []userResponse{}
	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			httpx.Fail(w, err)
			return
		}
		list = append(list, u)
	}
	if err := rows.Err(); err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.Data(w, http.StatusOK, list)
}

func (a *App) ListOutletRecorders(w http.ResponseWriter, r *http.Request) {
	outletID, err := a.outletFromPath(r)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	id := identityOf(r)

	byOutlet, err := a.recordersByOutlet(r.Context(), id.TenantID, []int64{outletID})
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	list := byOutlet[outletID]
	if list == nil {
		list = []userBriefOption{}
	}
	httpx.Data(w, http.StatusOK, list)
}

func (a *App) ListTenantUsers(w http.ResponseWriter, r *http.Request) {
	id := identityOf(r)
	rows, err := a.Pool.Query(r.Context(), `
		SELECT `+userColumns+` FROM users
		WHERE tenant_id = $1 AND deleted_at IS NULL
		ORDER BY outlet_id NULLS FIRST, id`, id.TenantID)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	defer rows.Close()

	list := []userResponse{}
	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			httpx.Fail(w, err)
			return
		}
		list = append(list, u)
	}
	if err := rows.Err(); err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.Data(w, http.StatusOK, list)
}

type createUserRequest struct {
	OutletID  *int64 `json:"outlet_id"`
	Email     string `json:"email"`
	Username  string `json:"username"`
	Password  string `json:"password"`
	FullName  string `json:"full_name"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Whatsapp  string `json:"whatsapp"`
	Role      string `json:"role"`
}

func (a *App) CreateUser(w http.ResponseWriter, r *http.Request) {
	id := identityOf(r)
	var req createUserRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.Fail(w, err)
		return
	}
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	req.Role = strings.TrimSpace(req.Role)

	switch req.Role {
	case "supervisor", "admin", "staff":
	default:
		httpx.Fail(w, httpx.BadRequest("role harus supervisor, admin, atau staff"))
		return
	}
	if req.Email == "" || req.Username == "" || req.FullName == "" {
		httpx.Fail(w, httpx.BadRequest("email, username, dan nama lengkap wajib diisi"))
		return
	}
	if len(req.Password) < 8 {
		httpx.Fail(w, httpx.BadRequest("password minimal 8 karakter"))
		return
	}
	if req.Role != "supervisor" {
		if req.OutletID == nil {
			httpx.Fail(w, httpx.BadRequest("admin dan pegawai wajib punya outlet"))
			return
		}
		if err := a.outletExists(r, id.TenantID, *req.OutletID); err != nil {
			httpx.Fail(w, err)
			return
		}
	}

	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		httpx.Fail(w, err)
		return
	}

	u, err := scanUser(a.Pool.QueryRow(r.Context(), `
		INSERT INTO users (tenant_id, outlet_id, email, username, password_hash,
			full_name, first_name, last_name, whatsapp, role)
		VALUES ($1,$2,$3,$4,$5,$6,NULLIF($7,''),NULLIF($8,''),NULLIF($9,''),$10)
		RETURNING `+userColumns,
		id.TenantID, req.OutletID, req.Email, req.Username, hash,
		req.FullName, req.FirstName, req.LastName, req.Whatsapp, req.Role))
	if err != nil {
		httpx.Fail(w, translateConflict(err, "email atau username sudah dipakai"))
		return
	}
	httpx.Data(w, http.StatusCreated, u)
}

type updateUserRequest struct {
	OutletID  *int64  `json:"outlet_id"`
	Email     *string `json:"email"`
	Username  *string `json:"username"`
	Password  *string `json:"password"`
	FullName  *string `json:"full_name"`
	FirstName *string `json:"first_name"`
	LastName  *string `json:"last_name"`
	Whatsapp  *string `json:"whatsapp"`
	Role      *string `json:"role"`
}

func (a *App) UpdateUser(w http.ResponseWriter, r *http.Request) {
	userID, err := pathID(r, "userID")
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	var req updateUserRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.Fail(w, err)
		return
	}
	id := identityOf(r)

	var passwordHash *string
	if req.Password != nil && *req.Password != "" {
		if len(*req.Password) < 8 {
			httpx.Fail(w, httpx.BadRequest("password minimal 8 karakter"))
			return
		}
		hash, err := auth.HashPassword(*req.Password)
		if err != nil {
			httpx.Fail(w, err)
			return
		}
		passwordHash = &hash
	}
	if req.Role != nil {
		switch *req.Role {
		case "supervisor", "admin", "staff":
		default:
			httpx.Fail(w, httpx.BadRequest("role harus supervisor, admin, atau staff"))
			return
		}
	}
	if req.OutletID != nil {
		if err := a.outletExists(r, id.TenantID, *req.OutletID); err != nil {
			httpx.Fail(w, err)
			return
		}
	}

	u, err := scanUser(a.Pool.QueryRow(r.Context(), `
		UPDATE users SET
			outlet_id = COALESCE($3, outlet_id),
			email = COALESCE($4, email),
			username = COALESCE($5, username),
			password_hash = COALESCE($6, password_hash),
			full_name = COALESCE($7, full_name),
			first_name = COALESCE($8, first_name),
			last_name = COALESCE($9, last_name),
			whatsapp = COALESCE($10, whatsapp),
			role = COALESCE($11, role),
			updated_at = now()
		WHERE tenant_id = $1 AND id = $2 AND deleted_at IS NULL AND role <> 'owner'
		RETURNING `+userColumns,
		id.TenantID, userID, req.OutletID, req.Email, req.Username, passwordHash,
		req.FullName, req.FirstName, req.LastName, req.Whatsapp, req.Role))
	if err != nil {
		httpx.Fail(w, notFoundIfNoRows(translateConflict(err, "email atau username sudah dipakai"), "user tidak ditemukan"))
		return
	}
	httpx.Data(w, http.StatusOK, u)
}

func (a *App) ToggleUserStatus(w http.ResponseWriter, r *http.Request) {
	userID, err := pathID(r, "userID")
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

	u, err := scanUser(a.Pool.QueryRow(r.Context(), `
		UPDATE users SET is_active = $3, updated_at = now()
		WHERE tenant_id = $1 AND id = $2 AND deleted_at IS NULL AND role = 'staff'
		RETURNING `+userColumns, id.TenantID, userID, req.Enabled))
	if err != nil {
		httpx.Fail(w, notFoundIfNoRows(err, "hanya akun pegawai yang bisa diaktifkan/dinonaktifkan"))
		return
	}
	httpx.Data(w, http.StatusOK, u)
}
