package app

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/ledgerin/backend/internal/auth"
	"github.com/ledgerin/backend/internal/httpx"
)

type registerRequest struct {
	BusinessName string `json:"business_name"`
	OwnerName    string `json:"owner_name"`
	Email        string `json:"email"`
	Username     string `json:"username"`
	Password     string `json:"password"`
	Whatsapp     string `json:"whatsapp"`
}

type sessionResponse struct {
	AccessToken  string    `json:"access_token"`
	RefreshToken string    `json:"refresh_token"`
	ExpiresAt    time.Time `json:"expires_at"`
	User         userBrief `json:"user"`
}

type userBrief struct {
	ID       int64  `json:"id"`
	TenantID int64  `json:"tenant_id"`
	OutletID *int64 `json:"outlet_id"`
	Email    string `json:"email"`
	Username string `json:"username"`
	FullName string `json:"full_name"`
	Role     string `json:"role"`
}

func (a *App) Register(w http.ResponseWriter, r *http.Request) {
	var req registerRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.Fail(w, err)
		return
	}
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	req.Username = strings.TrimSpace(req.Username)
	if req.BusinessName == "" || req.OwnerName == "" || req.Email == "" || req.Username == "" {
		httpx.Fail(w, httpx.BadRequest("nama usaha, nama pemilik, email, dan username wajib diisi"))
		return
	}
	if len(req.Password) < 8 {
		httpx.Fail(w, httpx.BadRequest("password minimal 8 karakter"))
		return
	}

	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		httpx.Fail(w, err)
		return
	}

	var identity auth.Identity
	var user userBrief
	err = withTx(r.Context(), a, func(tx pgx.Tx) error {
		var tenantID int64
		if err := tx.QueryRow(r.Context(), `
			INSERT INTO tenants (name, owner_name, supervisor_mode, timezone)
			VALUES ($1,$2,'central',$3) RETURNING id`,
			req.BusinessName, req.OwnerName, a.Cfg.Timezone).Scan(&tenantID); err != nil {
			return err
		}

		var userID int64
		if err := tx.QueryRow(r.Context(), `
			INSERT INTO users (tenant_id, email, username, password_hash, full_name, whatsapp, role)
			VALUES ($1,$2,$3,$4,$5,NULLIF($6,''),'owner') RETURNING id`,
			tenantID, req.Email, req.Username, hash, req.OwnerName, req.Whatsapp).Scan(&userID); err != nil {
			return translateConflict(err, "email atau username sudah dipakai")
		}

		if err := seedPermissions(r.Context(), tx, tenantID); err != nil {
			return err
		}

		identity = auth.Identity{UserID: userID, TenantID: tenantID, Role: "owner"}
		user = userBrief{ID: userID, TenantID: tenantID, Email: req.Email, Username: req.Username, FullName: req.OwnerName, Role: "owner"}
		return nil
	})
	if err != nil {
		httpx.Fail(w, err)
		return
	}

	session, err := a.issueSession(r.Context(), identity, user)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.Data(w, http.StatusCreated, session)
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (a *App) Login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.Fail(w, err)
		return
	}

	var (
		user     userBrief
		hash     string
		isActive bool
	)
	err := a.Pool.QueryRow(r.Context(), `
		SELECT id, tenant_id, outlet_id, email, username, full_name, role, password_hash, is_active
		FROM users
		WHERE lower(email) = lower($1) AND deleted_at IS NULL`,
		strings.TrimSpace(req.Email)).
		Scan(&user.ID, &user.TenantID, &user.OutletID, &user.Email, &user.Username,
			&user.FullName, &user.Role, &hash, &isActive)
	if errors.Is(err, pgx.ErrNoRows) {
		httpx.Fail(w, httpx.Unauthorized("email atau password salah"))
		return
	}
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	if !auth.VerifyPassword(hash, req.Password) {
		httpx.Fail(w, httpx.Unauthorized("email atau password salah"))
		return
	}
	if !isActive {
		httpx.Fail(w, httpx.Forbidden("akun kamu sedang dinonaktifkan"))
		return
	}

	identity := auth.Identity{UserID: user.ID, TenantID: user.TenantID, Role: user.Role, OutletID: user.OutletID}
	session, err := a.issueSession(r.Context(), identity, user)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.Data(w, http.StatusOK, session)
}

type refreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}

func (a *App) Refresh(w http.ResponseWriter, r *http.Request) {
	var req refreshRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.Fail(w, err)
		return
	}

	var (
		user userBrief
		id   int64
	)
	err := a.Pool.QueryRow(r.Context(), `
		SELECT rt.id, u.id, u.tenant_id, u.outlet_id, u.email, u.username, u.full_name, u.role
		FROM refresh_tokens rt
		JOIN users u ON u.id = rt.user_id
		WHERE rt.token_hash = $1 AND rt.revoked_at IS NULL AND rt.expires_at > now()
		  AND u.is_active AND u.deleted_at IS NULL`,
		auth.HashToken(req.RefreshToken)).
		Scan(&id, &user.ID, &user.TenantID, &user.OutletID, &user.Email, &user.Username, &user.FullName, &user.Role)
	if errors.Is(err, pgx.ErrNoRows) {
		httpx.Fail(w, httpx.Unauthorized("refresh token tidak valid"))
		return
	}
	if err != nil {
		httpx.Fail(w, err)
		return
	}

	if _, err := a.Pool.Exec(r.Context(), `UPDATE refresh_tokens SET revoked_at = now() WHERE id = $1`, id); err != nil {
		httpx.Fail(w, err)
		return
	}

	identity := auth.Identity{UserID: user.ID, TenantID: user.TenantID, Role: user.Role, OutletID: user.OutletID}
	session, err := a.issueSession(r.Context(), identity, user)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.Data(w, http.StatusOK, session)
}

func (a *App) Logout(w http.ResponseWriter, r *http.Request) {
	var req refreshRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.Fail(w, err)
		return
	}
	if _, err := a.Pool.Exec(r.Context(), `
		UPDATE refresh_tokens SET revoked_at = now()
		WHERE token_hash = $1 AND revoked_at IS NULL`, auth.HashToken(req.RefreshToken)); err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.JSON(w, http.StatusNoContent, nil)
}

func (a *App) Me(w http.ResponseWriter, r *http.Request) {
	id := identityOf(r)

	var user userBrief
	var outletName *string
	var supervisorMode string
	err := a.Pool.QueryRow(r.Context(), `
		SELECT u.id, u.tenant_id, u.outlet_id, u.email, u.username, u.full_name, u.role, o.name, t.supervisor_mode
		FROM users u
		JOIN tenants t ON t.id = u.tenant_id
		LEFT JOIN outlets o ON o.id = u.outlet_id
		WHERE u.id = $1 AND u.tenant_id = $2`, id.UserID, id.TenantID).
		Scan(&user.ID, &user.TenantID, &user.OutletID, &user.Email, &user.Username,
			&user.FullName, &user.Role, &outletName, &supervisorMode)
	if err != nil {
		httpx.Fail(w, err)
		return
	}

	permissions := map[string]bool{}
	if user.Role == "owner" {
		for _, p := range staffPermissions {
			permissions[p.Key] = true
		}
		for _, p := range supervisorPermissions {
			permissions[p.Key] = true
		}
	} else {
		role := "staff"
		if user.Role == "supervisor" {
			role = "supervisor"
		}
		rows, err := a.Pool.Query(r.Context(), `
			SELECT permission_key, allowed FROM role_permissions
			WHERE tenant_id = $1 AND role = $2`, id.TenantID, role)
		if err != nil {
			httpx.Fail(w, err)
			return
		}
		defer rows.Close()
		for rows.Next() {
			var key string
			var allowed bool
			if err := rows.Scan(&key, &allowed); err != nil {
				httpx.Fail(w, err)
				return
			}
			permissions[key] = allowed
		}
	}

	outletIDs, err := a.accessibleOutletIDs(r.Context(), id)
	if err != nil {
		httpx.Fail(w, err)
		return
	}

	httpx.Data(w, http.StatusOK, map[string]any{
		"user":              user,
		"outlet_name":       outletName,
		"supervisor_mode":   supervisorMode,
		"permissions":       permissions,
		"accessible_outlet": outletIDs,
	})
}

func (a *App) issueSession(ctx context.Context, identity auth.Identity, user userBrief) (sessionResponse, error) {
	token, expires, err := a.Tokens.Issue(identity)
	if err != nil {
		return sessionResponse{}, err
	}
	raw, hashed, err := auth.NewOpaqueToken()
	if err != nil {
		return sessionResponse{}, err
	}
	if _, err := a.Pool.Exec(ctx, `
		INSERT INTO refresh_tokens (user_id, token_hash, expires_at)
		VALUES ($1,$2,$3)`, identity.UserID, hashed, time.Now().Add(a.Cfg.RefreshTokenTTL)); err != nil {
		return sessionResponse{}, err
	}
	return sessionResponse{AccessToken: token, RefreshToken: raw, ExpiresAt: expires, User: user}, nil
}

func seedPermissions(ctx context.Context, tx pgx.Tx, tenantID int64) error {
	batch := func(role string, items []permissionItem) error {
		for _, item := range items {
			if _, err := tx.Exec(ctx, `
				INSERT INTO role_permissions (tenant_id, role, permission_key, allowed)
				VALUES ($1,$2,$3,$4)
				ON CONFLICT (tenant_id, role, permission_key) DO NOTHING`,
				tenantID, role, item.Key, item.Default); err != nil {
				return err
			}
		}
		return nil
	}
	if err := batch("staff", staffPermissions); err != nil {
		return err
	}
	return batch("supervisor", supervisorPermissions)
}
