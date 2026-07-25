package app

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/ledgerin/backend/internal/db"
	"github.com/ledgerin/backend/internal/httpx"
)

func withTx(ctx context.Context, a *App, fn func(pgx.Tx) error) error {
	return db.WithTx(ctx, a.Pool, fn)
}

func translateConflict(err error, message string) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return httpx.Conflict(message)
	}
	return err
}

func pathID(r *http.Request, key string) (int64, error) {
	return httpx.ParseID(chi.URLParam(r, key))
}

func (a *App) outletFromPath(r *http.Request) (int64, error) {
	outletID, err := pathID(r, "outletID")
	if err != nil {
		return 0, err
	}
	if err := a.authorizeOutlet(r.Context(), identityOf(r), outletID); err != nil {
		return 0, err
	}
	return outletID, nil
}

func (a *App) parseOccurredAt(raw string) (time.Time, error) {
	if strings.TrimSpace(raw) == "" {
		return time.Now(), nil
	}
	layouts := []string{time.RFC3339, "2006-01-02T15:04:05", "2006-01-02T15:04", "2006-01-02 15:04:05", "2006-01-02"}
	for _, layout := range layouts {
		if t, err := time.ParseInLocation(layout, raw, a.Loc); err == nil {
			return t, nil
		}
	}
	return time.Time{}, httpx.BadRequest("format tanggal tidak valid")
}

func notFoundIfNoRows(err error, message string) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return httpx.NotFound(message)
	}
	return err
}

func ptr[T any](v T) *T { return &v }

func nullableString(v string) *string {
	v = strings.TrimSpace(v)
	if v == "" {
		return nil
	}
	return &v
}

func monthRange(loc *time.Location, year, month int) (time.Time, time.Time) {
	start := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, loc)
	return start, start.AddDate(0, 1, 0)
}

func yearRange(loc *time.Location, year int) (time.Time, time.Time) {
	start := time.Date(year, time.January, 1, 0, 0, 0, 0, loc)
	return start, start.AddDate(1, 0, 0)
}
