package app

import (
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/ledgerin/backend/internal/httpx"
	"github.com/ledgerin/backend/internal/ledger"
)

type transferRow struct {
	DocumentID      int64             `json:"document_id"`
	DocNo           string            `json:"doc_no"`
	OccurredAt      time.Time         `json:"occurred_at"`
	MovedByName     *string           `json:"moved_by_name"`
	FromOutletName  string            `json:"from_outlet_name"`
	ToOutletName    string            `json:"to_outlet_name"`
	FromFundingName string            `json:"from_funding_name"`
	ToFundingName   string            `json:"to_funding_name"`
	Amount          int64             `json:"amount"`
	AdminAmount     int64             `json:"admin_amount"`
	BorneBy         string            `json:"operational_borne_by"`
	IsCrossOutlet   bool              `json:"is_cross_outlet"`
	Note            *string           `json:"note"`
	Entries         []ledgerEntryView `json:"entries"`
}

func (a *App) ListTransfers(w http.ResponseWriter, r *http.Request) {
	outletID, err := a.outletFromPath(r)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	id := identityOf(r)
	page, perPage := httpx.Pagination(r)

	from, err := httpx.QueryDate(r, "date_from", a.Loc, false)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	to, err := httpx.QueryDate(r, "date_to", a.Loc, true)
	if err != nil {
		httpx.Fail(w, err)
		return
	}

	where := `
		d.tenant_id = $1 AND d.status = 'posted'
		AND (bt.from_outlet_id = $2 OR bt.to_outlet_id = $2)
		AND ($3::timestamptz IS NULL OR d.occurred_at >= $3)
		AND ($4::timestamptz IS NULL OR d.occurred_at <= $4)`
	args := []any{id.TenantID, outletID, from, to}

	var total int64
	var totalAmount int64
	if err := a.Pool.QueryRow(r.Context(), `
		SELECT count(*), COALESCE(sum(bt.amount),0)
		FROM ledger_documents d JOIN balance_transfers bt ON bt.document_id = d.id
		WHERE `+where, args...).Scan(&total, &totalAmount); err != nil {
		httpx.Fail(w, err)
		return
	}

	rows, err := a.Pool.Query(r.Context(), `
		SELECT d.id, d.doc_no, d.occurred_at, u.full_name,
		       fo.name, too.name, ff.name, tf.name,
		       bt.amount, bt.admin_amount, bt.operational_borne_by, bt.is_cross_outlet, d.note
		FROM ledger_documents d
		JOIN balance_transfers bt ON bt.document_id = d.id
		LEFT JOIN users u ON u.id = bt.moved_by_user_id
		JOIN outlets fo ON fo.id = bt.from_outlet_id
		JOIN outlets too ON too.id = bt.to_outlet_id
		JOIN funding_sources ff ON ff.id = bt.from_funding_id
		JOIN funding_sources tf ON tf.id = bt.to_funding_id
		WHERE `+where+`
		ORDER BY d.occurred_at DESC, d.id DESC
		LIMIT $5 OFFSET $6`, append(args, perPage, (page-1)*perPage)...)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	defer rows.Close()

	list := []transferRow{}
	ids := []int64{}
	for rows.Next() {
		var t transferRow
		if err := rows.Scan(&t.DocumentID, &t.DocNo, &t.OccurredAt, &t.MovedByName,
			&t.FromOutletName, &t.ToOutletName, &t.FromFundingName, &t.ToFundingName,
			&t.Amount, &t.AdminAmount, &t.BorneBy, &t.IsCrossOutlet, &t.Note); err != nil {
			httpx.Fail(w, err)
			return
		}
		t.Entries = []ledgerEntryView{}
		list = append(list, t)
		ids = append(ids, t.DocumentID)
	}
	if err := rows.Err(); err != nil {
		httpx.Fail(w, err)
		return
	}

	entries, err := a.entriesByDocument(r.Context(), id.TenantID, ids)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	for i := range list {
		if found, ok := entries[list[i].DocumentID]; ok {
			list[i].Entries = found
		}
	}

	httpx.List(w, list, httpx.BuildMeta(page, perPage, total), map[string]any{"total_amount": totalAmount})
}

type transferRequest struct {
	FromOutletID  int64   `json:"from_outlet_id"`
	ToOutletID    int64   `json:"to_outlet_id"`
	FromFundingID int64   `json:"from_funding_id"`
	ToFundingID   int64   `json:"to_funding_id"`
	MovedByUserID *int64  `json:"moved_by_user_id"`
	Amount        int64   `json:"amount"`
	AdminAmount   int64   `json:"admin_amount"`
	BorneBy       string  `json:"operational_borne_by"`
	Note          *string `json:"note"`
	OccurredAt    string  `json:"occurred_at"`
}

func (a *App) CreateTransfer(w http.ResponseWriter, r *http.Request) {
	var req transferRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.Fail(w, err)
		return
	}
	if req.Amount <= 0 {
		httpx.Fail(w, httpx.BadRequest("nominal wajib lebih dari nol"))
		return
	}
	if req.AdminAmount < 0 {
		httpx.Fail(w, httpx.BadRequest("admin tidak boleh negatif"))
		return
	}
	switch req.BorneBy {
	case "sender", "receiver":
	case "none", "":
		req.BorneBy = "none"
		if req.AdminAmount != 0 {
			httpx.Fail(w, httpx.BadRequest("pilih penanggung operasional bila ada biaya admin"))
			return
		}
	default:
		httpx.Fail(w, httpx.BadRequest("penanggung operasional harus sender, receiver, atau none"))
		return
	}
	if req.FromFundingID == req.ToFundingID {
		httpx.Fail(w, httpx.BadRequest("platform asal dan tujuan tidak boleh sama"))
		return
	}

	id := identityOf(r)
	if err := a.authorizeOutlet(r.Context(), id, req.FromOutletID); err != nil {
		httpx.Fail(w, err)
		return
	}
	if req.ToOutletID != req.FromOutletID {
		if err := a.can(r.Context(), id, "balance_transfer.cross_outlet"); err != nil {
			httpx.Fail(w, err)
			return
		}
		if err := a.outletExists(r, id.TenantID, req.ToOutletID); err != nil {
			httpx.Fail(w, err)
			return
		}
	}
	if err := a.assertFundingInOutlet(r.Context(), id.TenantID, req.FromOutletID, &req.FromFundingID); err != nil {
		httpx.Fail(w, err)
		return
	}
	if err := a.assertFundingInOutlet(r.Context(), id.TenantID, req.ToOutletID, &req.ToFundingID); err != nil {
		httpx.Fail(w, err)
		return
	}

	occurredAt, err := a.parseOccurredAt(req.OccurredAt)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	movedBy := req.MovedByUserID
	if movedBy == nil {
		movedBy = &id.UserID
	}

	fromDelta := -req.Amount
	toDelta := req.Amount
	switch req.BorneBy {
	case "sender":
		fromDelta -= req.AdminAmount
	case "receiver":
		toDelta -= req.AdminAmount
	}

	var counterpart *int64
	if req.ToOutletID != req.FromOutletID {
		counterpart = &req.ToOutletID
	}

	var documentID int64
	err = withTx(r.Context(), a, func(tx pgx.Tx) error {
		docID, err := ledger.Post(r.Context(), tx, ledger.Document{
			TenantID:            id.TenantID,
			OutletID:            req.FromOutletID,
			CounterpartOutletID: counterpart,
			DocType:             ledger.DocBalanceTransfer,
			OccurredAt:          occurredAt,
			CreatedBy:           &id.UserID,
			Note:                req.Note,
		}, []ledger.Entry{
			{FundingSourceID: req.FromFundingID, Delta: fromDelta},
			{FundingSourceID: req.ToFundingID, Delta: toDelta},
		})
		if err != nil {
			return err
		}
		documentID = docID
		_, err = tx.Exec(r.Context(), `
			INSERT INTO balance_transfers (
				document_id, tenant_id, from_outlet_id, to_outlet_id,
				from_funding_id, to_funding_id, moved_by_user_id,
				amount, admin_amount, operational_borne_by
			) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)`,
			docID, id.TenantID, req.FromOutletID, req.ToOutletID,
			req.FromFundingID, req.ToFundingID, movedBy,
			req.Amount, req.AdminAmount, req.BorneBy)
		return err
	})
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	a.respondDocument(w, r, documentID)
}

func (a *App) DeleteTransfer(w http.ResponseWriter, r *http.Request) {
	a.voidDocument(w, r, ledger.DocBalanceTransfer)
}
