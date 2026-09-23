package app

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ledgerin/backend/internal/auth"
	"github.com/ledgerin/backend/internal/config"
	"github.com/ledgerin/backend/internal/httpx"
)

type App struct {
	Pool   *pgxpool.Pool
	Cfg    config.Config
	Tokens *auth.Manager
	Loc    *time.Location
}

func New(pool *pgxpool.Pool, cfg config.Config) *App {
	loc, err := time.LoadLocation(cfg.Timezone)
	if err != nil {
		loc = time.FixedZone("WIB", 7*3600)
	}
	return &App{
		Pool:   pool,
		Cfg:    cfg,
		Tokens: auth.NewManager(cfg.JWTSecret, cfg.AccessTokenTTL),
		Loc:    loc,
	}
}

func identityOf(r *http.Request) auth.Identity {
	id, _ := auth.FromContext(r.Context())
	return id
}

func (a *App) can(ctx context.Context, id auth.Identity, key string) error {
	if id.Role == "owner" {
		return nil
	}
	role := "staff"
	if id.Role == "supervisor" {
		role = "supervisor"
	}
	var allowed bool
	err := a.Pool.QueryRow(ctx, `
		SELECT allowed FROM role_permissions
		WHERE tenant_id = $1 AND role = $2 AND permission_key = $3`,
		id.TenantID, role, key).Scan(&allowed)
	if errors.Is(err, pgx.ErrNoRows) {
		return httpx.Forbidden("akses ditolak")
	}
	if err != nil {
		return err
	}
	if !allowed {
		return httpx.Forbidden("akses ditolak")
	}
	return nil
}

func roleOf(id auth.Identity) string {
	if id.Role == "supervisor" {
		return "supervisor"
	}
	return "staff"
}

func (a *App) storedPermissions(ctx context.Context, tenantID int64, role string) (map[string]bool, error) {
	rows, err := a.Pool.Query(ctx, `
		SELECT permission_key, allowed FROM role_permissions
		WHERE tenant_id = $1 AND role = $2`, tenantID, role)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	stored := map[string]bool{}
	for rows.Next() {
		var key string
		var allowed bool
		if err := rows.Scan(&key, &allowed); err != nil {
			return nil, err
		}
		stored[key] = allowed
	}
	return stored, rows.Err()
}

func (a *App) gateFields(ctx context.Context, id auth.Identity, gates map[string][]string) (map[string]bool, error) {
	visible := make(map[string]bool, len(gates))
	if id.Role == "owner" {
		for field := range gates {
			visible[field] = true
		}
		return visible, nil
	}

	role := roleOf(id)
	catalog := map[string]bool{}
	for _, item := range permissionsFor(role) {
		catalog[item.Key] = item.Default
	}
	stored, err := a.storedPermissions(ctx, id.TenantID, role)
	if err != nil {
		return nil, err
	}

	for field, keys := range gates {
		known, allowed := false, false
		for _, key := range keys {
			def, exists := catalog[key]
			if !exists {
				continue
			}
			known = true
			if value, ok := stored[key]; ok {
				allowed = allowed || value
			} else {
				allowed = allowed || def
			}
		}
		visible[field] = !known || allowed
	}
	return visible, nil
}

func (a *App) authorizeOutlet(ctx context.Context, id auth.Identity, outletID int64) error {
	var exists bool
	err := a.Pool.QueryRow(ctx, `
		SELECT true FROM outlets
		WHERE tenant_id = $1 AND id = $2 AND deleted_at IS NULL`,
		id.TenantID, outletID).Scan(&exists)
	if errors.Is(err, pgx.ErrNoRows) {
		return httpx.NotFound("outlet tidak ditemukan")
	}
	if err != nil {
		return err
	}

	switch id.Role {
	case "owner":
		return nil
	case "supervisor":
		var mode string
		if err := a.Pool.QueryRow(ctx, `SELECT supervisor_mode FROM tenants WHERE id = $1`, id.TenantID).Scan(&mode); err != nil {
			return err
		}
		if mode == "central" {
			return nil
		}
		var assigned bool
		err := a.Pool.QueryRow(ctx, `
			SELECT true FROM supervisor_assignments
			WHERE tenant_id = $1 AND user_id = $2 AND (outlet_id IS NULL OR outlet_id = $3)`,
			id.TenantID, id.UserID, outletID).Scan(&assigned)
		if errors.Is(err, pgx.ErrNoRows) {
			return httpx.Forbidden("outlet ini di luar cakupan supervisor")
		}
		return err
	default:
		if id.OutletID == nil || *id.OutletID != outletID {
			return httpx.Forbidden("kamu tidak ditugaskan di outlet ini")
		}
		return nil
	}
}

func (a *App) accessibleOutletIDs(ctx context.Context, id auth.Identity) ([]int64, error) {
	switch id.Role {
	case "owner":
		return a.allOutletIDs(ctx, id.TenantID)
	case "supervisor":
		var mode string
		if err := a.Pool.QueryRow(ctx, `SELECT supervisor_mode FROM tenants WHERE id = $1`, id.TenantID).Scan(&mode); err != nil {
			return nil, err
		}
		if mode == "central" {
			return a.allOutletIDs(ctx, id.TenantID)
		}
		rows, err := a.Pool.Query(ctx, `
			SELECT o.id FROM outlets o
			JOIN supervisor_assignments sa ON sa.tenant_id = o.tenant_id
				AND (sa.outlet_id IS NULL OR sa.outlet_id = o.id)
			WHERE o.tenant_id = $1 AND sa.user_id = $2 AND o.deleted_at IS NULL
			ORDER BY o.id`, id.TenantID, id.UserID)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		return collectIDs(rows)
	default:
		if id.OutletID == nil {
			return nil, nil
		}
		return []int64{*id.OutletID}, nil
	}
}

func (a *App) allOutletIDs(ctx context.Context, tenantID int64) ([]int64, error) {
	rows, err := a.Pool.Query(ctx, `
		SELECT id FROM outlets WHERE tenant_id = $1 AND deleted_at IS NULL ORDER BY id`, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return collectIDs(rows)
}

func collectIDs(rows pgx.Rows) ([]int64, error) {
	var out []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}

func (a *App) defaultCashDrawer(ctx context.Context, tenantID, outletID int64) (*int64, error) {
	var id int64
	err := a.Pool.QueryRow(ctx, `
		SELECT id FROM funding_sources
		WHERE tenant_id = $1 AND outlet_id = $2 AND kind = 'cash_drawer' AND deleted_at IS NULL
		ORDER BY sort_order, id LIMIT 1`, tenantID, outletID).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &id, nil
}

func (a *App) fundingOutlet(ctx context.Context, tenantID, fundingID int64) (int64, error) {
	var outletID int64
	err := a.Pool.QueryRow(ctx, `
		SELECT outlet_id FROM funding_sources
		WHERE tenant_id = $1 AND id = $2 AND deleted_at IS NULL`, tenantID, fundingID).Scan(&outletID)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, httpx.NotFound("sumber dana tidak ditemukan")
	}
	return outletID, err
}
