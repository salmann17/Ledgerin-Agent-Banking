package app

import (
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/ledgerin/backend/internal/httpx"
	"github.com/ledgerin/backend/internal/ledger"
)

type fundingSourceResponse struct {
	ID               int64      `json:"id"`
	OutletID         int64      `json:"outlet_id"`
	Kind             string     `json:"kind"`
	Name             string     `json:"name"`
	Balance          int64      `json:"balance"`
	OpeningBalance   int64      `json:"opening_balance"`
	OpeningBalanceAt *time.Time `json:"opening_balance_at"`
	SortOrder        int        `json:"sort_order"`
	Note             *string    `json:"note"`
	UpdatedAt        time.Time  `json:"updated_at"`
}

func (a *App) ListFundingSources(w http.ResponseWriter, r *http.Request) {
	outletID, err := a.outletFromPath(r)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	id := identityOf(r)
	search := httpx.QueryString(r, "search")

	rows, err := a.Pool.Query(r.Context(), `
		SELECT fs.id, fs.outlet_id, fs.kind, fs.name, COALESCE(b.balance,0),
		       fs.opening_balance, fs.opening_balance_at, fs.sort_order, fs.note,
		       COALESCE(b.updated_at, fs.updated_at)
		FROM funding_sources fs
		LEFT JOIN funding_source_balances b ON b.funding_source_id = fs.id
		WHERE fs.tenant_id = $1 AND fs.outlet_id = $2 AND fs.deleted_at IS NULL
		  AND ($3::text IS NULL OR fs.name ILIKE '%' || $3 || '%' OR fs.kind ILIKE '%' || $3 || '%')
		ORDER BY fs.sort_order, fs.id`, id.TenantID, outletID, search)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	defer rows.Close()

	list := []fundingSourceResponse{}
	for rows.Next() {
		var f fundingSourceResponse
		if err := rows.Scan(&f.ID, &f.OutletID, &f.Kind, &f.Name, &f.Balance,
			&f.OpeningBalance, &f.OpeningBalanceAt, &f.SortOrder, &f.Note, &f.UpdatedAt); err != nil {
			httpx.Fail(w, err)
			return
		}
		list = append(list, f)
	}
	if err := rows.Err(); err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.Data(w, http.StatusOK, list)
}

func (a *App) OutletBalances(w http.ResponseWriter, r *http.Request) {
	outletID, err := a.outletFromPath(r)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	id := identityOf(r)

	rows, err := a.Pool.Query(r.Context(), `
		SELECT fs.id, fs.outlet_id, fs.kind, fs.name, COALESCE(b.balance,0),
		       fs.opening_balance, fs.opening_balance_at, fs.sort_order, fs.note,
		       COALESCE(b.updated_at, fs.updated_at)
		FROM funding_sources fs
		LEFT JOIN funding_source_balances b ON b.funding_source_id = fs.id
		WHERE fs.tenant_id = $1 AND fs.outlet_id = $2 AND fs.deleted_at IS NULL
		ORDER BY fs.sort_order, fs.id`, id.TenantID, outletID)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	defer rows.Close()

	list := []fundingSourceResponse{}
	var assetCash, assetBalance int64
	for rows.Next() {
		var f fundingSourceResponse
		if err := rows.Scan(&f.ID, &f.OutletID, &f.Kind, &f.Name, &f.Balance,
			&f.OpeningBalance, &f.OpeningBalanceAt, &f.SortOrder, &f.Note, &f.UpdatedAt); err != nil {
			httpx.Fail(w, err)
			return
		}
		if f.Kind == "cash_drawer" {
			assetCash += f.Balance
		} else {
			assetBalance += f.Balance
		}
		list = append(list, f)
	}
	if err := rows.Err(); err != nil {
		httpx.Fail(w, err)
		return
	}

	httpx.Data(w, http.StatusOK, map[string]any{
		"funding_sources": list,
		"asset_cash":      assetCash,
		"asset_balance":   assetBalance,
		"total_asset":     assetCash + assetBalance,
	})
}

type fundingSourceRequest struct {
	Kind             string  `json:"kind"`
	Name             string  `json:"name"`
	Balance          int64   `json:"balance"`
	SetAsOpening     bool    `json:"set_as_opening"`
	Note             *string `json:"note"`
	OpeningBalanceAt string  `json:"opening_balance_at"`
}

func (a *App) CreateFundingSource(w http.ResponseWriter, r *http.Request) {
	outletID, err := a.outletFromPath(r)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	var req fundingSourceRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.Fail(w, err)
		return
	}
	switch req.Kind {
	case "cash_drawer", "bank", "ewallet", "pulsa_server", "other":
	default:
		httpx.Fail(w, httpx.BadRequest("jenis saldo tidak dikenal"))
		return
	}
	if req.Name == "" {
		httpx.Fail(w, httpx.BadRequest("nama platform wajib diisi"))
		return
	}
	if req.Balance < 0 {
		httpx.Fail(w, httpx.BadRequest("saldo tidak boleh negatif"))
		return
	}
	occurredAt, err := a.parseOccurredAt(req.OpeningBalanceAt)
	if err != nil {
		httpx.Fail(w, err)
		return
	}

	id := identityOf(r)
	var created fundingSourceResponse

	err = withTx(r.Context(), a, func(tx pgx.Tx) error {
		opening := int64(0)
		if req.SetAsOpening {
			opening = req.Balance
		}

		err := tx.QueryRow(r.Context(), `
			INSERT INTO funding_sources (tenant_id, outlet_id, kind, name, opening_balance, opening_balance_at, sort_order, note)
			VALUES ($1,$2,$3,$4,$5,$6,
				COALESCE((SELECT max(sort_order)+1 FROM funding_sources WHERE tenant_id=$1 AND outlet_id=$2), 1), $7)
			RETURNING id, outlet_id, kind, name, opening_balance, opening_balance_at, sort_order, note, updated_at`,
			id.TenantID, outletID, req.Kind, req.Name, opening, occurredAt, req.Note).
			Scan(&created.ID, &created.OutletID, &created.Kind, &created.Name,
				&created.OpeningBalance, &created.OpeningBalanceAt, &created.SortOrder, &created.Note, &created.UpdatedAt)
		if err != nil {
			return translateConflict(err, "nama platform sudah dipakai di outlet ini")
		}

		if _, err := tx.Exec(r.Context(), `
			INSERT INTO funding_source_balances (funding_source_id, tenant_id, outlet_id, balance)
			VALUES ($1,$2,$3,0)`, created.ID, id.TenantID, outletID); err != nil {
			return err
		}

		if req.Balance > 0 {
			note := "Saldo awal " + req.Name
			if _, err := ledger.Post(r.Context(), tx, ledger.Document{
				TenantID:   id.TenantID,
				OutletID:   outletID,
				DocType:    ledger.DocOpeningBalance,
				OccurredAt: occurredAt,
				CreatedBy:  &id.UserID,
				Note:       &note,
			}, []ledger.Entry{{FundingSourceID: created.ID, Delta: req.Balance}}); err != nil {
				return err
			}
			created.Balance = req.Balance
		}
		return nil
	})
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.Data(w, http.StatusCreated, created)
}

type updateFundingSourceRequest struct {
	Name *string `json:"name"`
	Kind *string `json:"kind"`
	Note *string `json:"note"`
}

func (a *App) UpdateFundingSource(w http.ResponseWriter, r *http.Request) {
	fundingID, err := pathID(r, "fundingID")
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	var req updateFundingSourceRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.Fail(w, err)
		return
	}
	id := identityOf(r)

	outletID, err := a.fundingOutlet(r.Context(), id.TenantID, fundingID)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	if err := a.authorizeOutlet(r.Context(), id, outletID); err != nil {
		httpx.Fail(w, err)
		return
	}

	var f fundingSourceResponse
	err = a.Pool.QueryRow(r.Context(), `
		UPDATE funding_sources SET
			name = COALESCE($3, name),
			kind = COALESCE($4, kind),
			note = COALESCE($5, note),
			updated_at = now()
		WHERE tenant_id = $1 AND id = $2 AND deleted_at IS NULL
		RETURNING id, outlet_id, kind, name,
			(SELECT COALESCE(balance,0) FROM funding_source_balances WHERE funding_source_id = funding_sources.id),
			opening_balance, opening_balance_at, sort_order, note, updated_at`,
		id.TenantID, fundingID, req.Name, req.Kind, req.Note).
		Scan(&f.ID, &f.OutletID, &f.Kind, &f.Name, &f.Balance,
			&f.OpeningBalance, &f.OpeningBalanceAt, &f.SortOrder, &f.Note, &f.UpdatedAt)
	if err != nil {
		httpx.Fail(w, notFoundIfNoRows(translateConflict(err, "nama platform sudah dipakai"), "sumber dana tidak ditemukan"))
		return
	}
	httpx.Data(w, http.StatusOK, f)
}

func (a *App) DeleteFundingSource(w http.ResponseWriter, r *http.Request) {
	fundingID, err := pathID(r, "fundingID")
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	id := identityOf(r)

	outletID, err := a.fundingOutlet(r.Context(), id.TenantID, fundingID)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	if err := a.authorizeOutlet(r.Context(), id, outletID); err != nil {
		httpx.Fail(w, err)
		return
	}

	var balance int64
	if err := a.Pool.QueryRow(r.Context(), `
		SELECT COALESCE(balance,0) FROM funding_source_balances WHERE funding_source_id = $1`, fundingID).Scan(&balance); err != nil {
		httpx.Fail(w, err)
		return
	}
	if balance != 0 {
		httpx.Fail(w, httpx.Unprocessable("sumber dana masih punya saldo, pindahkan dulu sebelum dihapus"))
		return
	}

	tag, err := a.Pool.Exec(r.Context(), `
		UPDATE funding_sources SET deleted_at = now(), updated_at = now()
		WHERE tenant_id = $1 AND id = $2 AND deleted_at IS NULL`, id.TenantID, fundingID)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	if tag.RowsAffected() == 0 {
		httpx.Fail(w, httpx.NotFound("sumber dana tidak ditemukan"))
		return
	}
	httpx.JSON(w, http.StatusNoContent, nil)
}

type reorderRequest struct {
	OrderedIDs []int64 `json:"ordered_ids"`
}

func (a *App) ReorderFundingSources(w http.ResponseWriter, r *http.Request) {
	outletID, err := a.outletFromPath(r)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	var req reorderRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.Fail(w, err)
		return
	}
	if len(req.OrderedIDs) == 0 {
		httpx.Fail(w, httpx.BadRequest("urutan sumber dana kosong"))
		return
	}
	id := identityOf(r)

	err = withTx(r.Context(), a, func(tx pgx.Tx) error {
		_, err := tx.Exec(r.Context(), `
			UPDATE funding_sources fs SET sort_order = t.ord, updated_at = now()
			FROM (SELECT unnest($3::bigint[]) AS id, generate_subscripts($3::bigint[], 1) AS ord) t
			WHERE fs.id = t.id AND fs.tenant_id = $1 AND fs.outlet_id = $2`,
			id.TenantID, outletID, req.OrderedIDs)
		return err
	})
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	a.ListFundingSources(w, r)
}
