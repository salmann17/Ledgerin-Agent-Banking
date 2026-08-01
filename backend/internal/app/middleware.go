package app

import (
	"net/http"
	"strings"

	"github.com/ledgerin/backend/internal/auth"
	"github.com/ledgerin/backend/internal/httpx"
)

func (a *App) requireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		header := r.Header.Get("Authorization")
		if !strings.HasPrefix(strings.ToLower(header), "bearer ") {
			httpx.Fail(w, httpx.Unauthorized("token tidak ditemukan"))
			return
		}
		identity, err := a.Tokens.Parse(strings.TrimSpace(header[7:]))
		if err != nil {
			httpx.Fail(w, httpx.Unauthorized("token tidak valid atau kedaluwarsa"))
			return
		}

		var active bool
		err = a.Pool.QueryRow(r.Context(), `
			SELECT is_active FROM users
			WHERE id = $1 AND tenant_id = $2 AND deleted_at IS NULL`,
			identity.UserID, identity.TenantID).Scan(&active)
		if err != nil || !active {
			httpx.Fail(w, httpx.Unauthorized("akun tidak aktif"))
			return
		}

		next.ServeHTTP(w, r.WithContext(auth.WithIdentity(r.Context(), identity)))
	})
}

func (a *App) requireRole(roles ...string) func(http.Handler) http.Handler {
	allowed := make(map[string]struct{}, len(roles))
	for _, r := range roles {
		allowed[r] = struct{}{}
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			id := identityOf(r)
			if _, ok := allowed[id.Role]; !ok {
				httpx.Fail(w, httpx.Forbidden("role kamu tidak berhak mengakses fitur ini"))
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
		w.Header().Set("Access-Control-Max-Age", "600")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
