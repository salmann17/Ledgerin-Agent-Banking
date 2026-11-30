package app

import (
	"context"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/ledgerin/backend/internal/httpx"
	"github.com/ledgerin/backend/internal/ledger"
)

type ledgerEntryView struct {
	FundingSourceID int64  `json:"funding_source_id"`
	FundingName     string `json:"funding_name"`
	FundingKind     string `json:"funding_kind"`
	OutletID        int64  `json:"outlet_id"`
	Delta           int64  `json:"delta"`
	BalanceBefore   int64  `json:"balance_before"`
	BalanceAfter    int64  `json:"balance_after"`
}

type ledgerRow struct {
	ID              int64             `json:"id"`
	DocNo           string            `json:"doc_no"`
	DocType         string            `json:"doc_type"`
	Kind            string            `json:"kind"`
	Status          string            `json:"status"`
	OccurredAt      time.Time         `json:"occurred_at"`
	OutletID        int64             `json:"outlet_id"`
	CreatedByID     *int64            `json:"created_by_id"`
	CreatedByName   *string           `json:"created_by_name"`
	TransferKind    *string           `json:"transfer_kind"`
	SourceName      *string           `json:"source_name"`
	DestinationName *string           `json:"destination_name"`
	Amount          int64             `json:"amount"`
	AdminIn         int64             `json:"admin_in"`
	AdminOut        int64             `json:"admin_out"`
	AdminCounter    int64             `json:"admin_counter"`
	AdminBank       int64             `json:"admin_bank"`
	AdminAmount     int64             `json:"admin_amount"`
	CostPrice       int64             `json:"cost_price"`
	SellPrice       int64             `json:"sell_price"`
	GrossProfit     int64             `json:"gross_profit"`
	CashDirection   *string           `json:"cash_direction"`
	Note            *string           `json:"note"`
	Entries         []ledgerEntryView `json:"entries"`
}

func txNominal(alias string) string {
	return `CASE ` + alias + `.tx_type
			WHEN 'pulsa' THEN ` + alias + `.sell_price
			WHEN 'digital_payment' THEN ` + alias + `.sell_price
			WHEN 'transfer_service' THEN ` + alias + `.admin_counter
			ELSE ` + alias + `.amount END`
}

func (a *App) ListTransactions(w http.ResponseWriter, r *http.Request) {
	outletID, err := a.outletFromPath(r)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	id := identityOf(r)
	page, perPage := httpx.Pagination(r)

	kind := httpx.QueryString(r, "kind")
	fundingID := httpx.QueryInt64(r, "funding_source_id")
	userID := httpx.QueryInt64(r, "user_id")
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
		d.tenant_id = $1
		AND (d.outlet_id = $2 OR d.counterpart_outlet_id = $2)
		AND d.status = 'posted'
		AND d.doc_type <> 'opening_balance'
		AND ($3::text IS NULL OR COALESCE(tx.tx_type, d.doc_type) = $3)
		AND ($4::bigint IS NULL OR EXISTS (
			SELECT 1 FROM ledger_entries e
			WHERE e.document_id = d.id AND e.funding_source_id = $4))
		AND ($5::bigint IS NULL OR d.created_by = $5)
		AND ($6::timestamptz IS NULL OR d.occurred_at >= $6)
		AND ($7::timestamptz IS NULL OR d.occurred_at <= $7)`

	args := []any{id.TenantID, outletID, kind, fundingID, userID, from, to}

	var total int64
	if err := a.Pool.QueryRow(r.Context(), `
		SELECT count(*) FROM ledger_documents d
		LEFT JOIN transactions tx ON tx.document_id = d.id
		WHERE `+where, args...).Scan(&total); err != nil {
		httpx.Fail(w, err)
		return
	}

	rows, err := a.Pool.Query(r.Context(), `
		WITH page AS (
			SELECT d.id, d.doc_no, d.doc_type, COALESCE(tx.tx_type, d.doc_type) AS kind,
			       d.status, d.occurred_at, d.outlet_id, d.created_by, tx.transfer_kind,
			       tx.source_funding_id, tx.destination_funding_id, ` + txNominal("tx") + ` AS tx_amount,
			       COALESCE(tx.admin_in,0) AS admin_in, COALESCE(tx.admin_out,0) AS admin_out,
			       COALESCE(tx.admin_counter,0) AS admin_counter, COALESCE(tx.admin_bank,0) AS admin_bank,
			       COALESCE(tx.cost_price,0) AS cost_price, COALESCE(tx.sell_price,0) AS sell_price,
			       COALESCE(tx.gross_profit,0) AS gross_profit, d.note
			FROM ledger_documents d
			LEFT JOIN transactions tx ON tx.document_id = d.id
			WHERE `+where+`
			ORDER BY d.occurred_at DESC, d.id DESC
			LIMIT $8 OFFSET $9
		)
		SELECT p.id, p.doc_no, p.doc_type, p.kind, p.status, p.occurred_at,
		       p.outlet_id, p.created_by, u.full_name, p.transfer_kind,
		       COALESCE(src.name, btf.name, exf.name, pyf.name, dbf.name,
		                CASE WHEN ba.kind = 'withdrawal' THEN baf.name END),
		       COALESCE(dst.name, btt.name, dpf.name,
		                CASE WHEN ba.kind = 'deposit' THEN baf.name END),
		       COALESCE(p.tx_amount, bt.amount, ba.amount, ex.amount, py.total_salary, db.amount, dp.amount, 0),
		       p.admin_in, p.admin_out, p.admin_counter, p.admin_bank,
		       COALESCE(bt.admin_amount, ba.admin_amount, 0),
		       p.cost_price, p.sell_price, p.gross_profit, p.note
		FROM page p
		LEFT JOIN balance_transfers bt ON bt.document_id = p.id
		LEFT JOIN balance_adjustments ba ON ba.document_id = p.id
		LEFT JOIN expenses ex ON ex.document_id = p.id
		LEFT JOIN payrolls py ON py.document_id = p.id
		LEFT JOIN debts db ON db.document_id = p.id
		LEFT JOIN debt_payments dp ON dp.document_id = p.id
		LEFT JOIN users u ON u.id = p.created_by
		LEFT JOIN funding_sources src ON src.id = p.source_funding_id
		LEFT JOIN funding_sources dst ON dst.id = p.destination_funding_id
		LEFT JOIN funding_sources btf ON btf.id = bt.from_funding_id
		LEFT JOIN funding_sources btt ON btt.id = bt.to_funding_id
		LEFT JOIN funding_sources baf ON baf.id = ba.funding_source_id
		LEFT JOIN funding_sources exf ON exf.id = ex.funding_source_id
		LEFT JOIN funding_sources pyf ON pyf.id = py.funding_source_id
		LEFT JOIN funding_sources dbf ON dbf.id = db.funding_source_id
		LEFT JOIN funding_sources dpf ON dpf.id = dp.funding_source_id
		ORDER BY p.occurred_at DESC, p.id DESC`,
		append(args, perPage, (page-1)*perPage)...)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	defer rows.Close()

	list := []ledgerRow{}
	ids := []int64{}
	for rows.Next() {
		var row ledgerRow
		if err := rows.Scan(&row.ID, &row.DocNo, &row.DocType, &row.Kind, &row.Status, &row.OccurredAt,
			&row.OutletID, &row.CreatedByID, &row.CreatedByName, &row.TransferKind,
			&row.SourceName, &row.DestinationName,
			&row.Amount, &row.AdminIn, &row.AdminOut, &row.AdminCounter, &row.AdminBank,
			&row.AdminAmount, &row.CostPrice, &row.SellPrice, &row.GrossProfit, &row.Note); err != nil {
			httpx.Fail(w, err)
			return
		}
		row.Entries = []ledgerEntryView{}
		list = append(list, row)
		ids = append(ids, row.ID)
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
	visible, err := a.gateFields(r.Context(), id, transactionGates)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	for i := range list {
		if found, ok := entries[list[i].ID]; ok {
			list[i].Entries = found
			list[i].CashDirection = cashDirection(found, outletID)
		}
		if !visible["profit"] {
			list[i].GrossProfit = 0
		}
	}

	httpx.List(w, list, httpx.BuildMeta(page, perPage, total), nil)
}

func (a *App) entriesByDocument(ctx context.Context, tenantID int64, documentIDs []int64) (map[int64][]ledgerEntryView, error) {
	result := map[int64][]ledgerEntryView{}
	if len(documentIDs) == 0 {
		return result, nil
	}
	rows, err := a.Pool.Query(ctx, `
		SELECT e.document_id, e.funding_source_id, fs.name, fs.kind, e.outlet_id,
		       e.delta, e.balance_before, e.balance_after
		FROM ledger_entries e
		JOIN funding_sources fs ON fs.id = e.funding_source_id
		WHERE e.tenant_id = $1 AND e.document_id = ANY($2)
		ORDER BY e.id`, tenantID, documentIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var docID int64
		var e ledgerEntryView
		if err := rows.Scan(&docID, &e.FundingSourceID, &e.FundingName, &e.FundingKind, &e.OutletID,
			&e.Delta, &e.BalanceBefore, &e.BalanceAfter); err != nil {
			return nil, err
		}
		result[docID] = append(result[docID], e)
	}
	return result, rows.Err()
}

var transactionGates = map[string][]string{
	"profit": {"transaction.view_profit"},
	"asset":  {"transaction.view_total_asset"},
}

type fundingSnapshot struct {
	FundingSourceID int64  `json:"funding_source_id"`
	FundingName     string `json:"funding_name"`
	FundingKind     string `json:"funding_kind"`
	Balance         int64  `json:"balance"`
}

func (a *App) fundingSnapshots(ctx context.Context, tenantID int64, fundingIDs []int64) []fundingSnapshot {
	list := []fundingSnapshot{}
	if len(fundingIDs) == 0 {
		return list
	}
	rows, err := a.Pool.Query(ctx, `
		SELECT fs.id, fs.name, fs.kind, b.balance
		FROM funding_source_balances b
		JOIN funding_sources fs ON fs.id = b.funding_source_id
		WHERE b.tenant_id = $1 AND b.funding_source_id = ANY($2)
		ORDER BY fs.sort_order, fs.id`, tenantID, fundingIDs)
	if err != nil {
		return list
	}
	defer rows.Close()
	for rows.Next() {
		var s fundingSnapshot
		if err := rows.Scan(&s.FundingSourceID, &s.FundingName, &s.FundingKind, &s.Balance); err != nil {
			return list
		}
		list = append(list, s)
	}
	return list
}

func cashDirection(entries []ledgerEntryView, outletID int64) *string {
	var net int64
	touched := false
	for _, e := range entries {
		if e.FundingKind != "cash_drawer" || e.OutletID != outletID {
			continue
		}
		touched = true
		net += e.Delta
	}
	if !touched || net == 0 {
		return nil
	}
	if net < 0 {
		return ptr("out")
	}
	return ptr("in")
}

func (a *App) TransactionSummary(w http.ResponseWriter, r *http.Request) {
	outletID, err := a.outletFromPath(r)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	id := identityOf(r)

	userID := httpx.QueryInt64(r, "user_id")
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

	var s struct {
		Transfer    int64
		CashOut     int64
		Omset       int64
		AdminBank   int64
		Operational int64
		GrossProfit int64
		Count       int64
	}
	err = a.Pool.QueryRow(r.Context(), `
		SELECT
			COALESCE(sum(tx.amount) FILTER (WHERE tx.tx_type = 'transfer'),0),
			COALESCE(sum(tx.amount) FILTER (WHERE tx.tx_type = 'cash_withdrawal'),0),
			COALESCE(sum(` + txNominal("tx") + `) FILTER (WHERE tx.tx_type <> 'operational'),0),
			COALESCE(sum(tx.admin_bank),0),
			COALESCE(sum(tx.amount) FILTER (WHERE tx.tx_type = 'operational'),0),
			COALESCE(sum(tx.gross_profit),0),
			count(*)
		FROM ledger_documents d
		JOIN transactions tx ON tx.document_id = d.id
		WHERE d.tenant_id = $1 AND d.outlet_id = $2 AND d.status = 'posted'
		  AND ($3::bigint IS NULL OR d.created_by = $3)
		  AND ($4::timestamptz IS NULL OR d.occurred_at >= $4)
		  AND ($5::timestamptz IS NULL OR d.occurred_at <= $5)`,
		id.TenantID, outletID, userID, from, to).
		Scan(&s.Transfer, &s.CashOut, &s.Omset, &s.AdminBank, &s.Operational, &s.GrossProfit, &s.Count)
	if err != nil {
		httpx.Fail(w, err)
		return
	}

	var transferFee int64
	if err := a.Pool.QueryRow(r.Context(), `
		SELECT COALESCE(sum(bt.admin_amount),0)
		FROM ledger_documents d
		JOIN balance_transfers bt ON bt.document_id = d.id
		WHERE d.tenant_id = $1 AND d.status = 'posted'
		  AND ((bt.operational_borne_by = 'sender' AND bt.from_outlet_id = $2)
		    OR (bt.operational_borne_by = 'receiver' AND bt.to_outlet_id = $2))
		  AND ($3::timestamptz IS NULL OR d.occurred_at >= $3)
		  AND ($4::timestamptz IS NULL OR d.occurred_at <= $4)`,
		id.TenantID, outletID, from, to).Scan(&transferFee); err != nil {
		httpx.Fail(w, err)
		return
	}

	var assetCash, assetBalance int64
	if err := a.Pool.QueryRow(r.Context(), `
		SELECT
			COALESCE(sum(b.balance) FILTER (WHERE fs.kind = 'cash_drawer'),0),
			COALESCE(sum(b.balance) FILTER (WHERE fs.kind <> 'cash_drawer'),0)
		FROM funding_source_balances b
		JOIN funding_sources fs ON fs.id = b.funding_source_id
		WHERE b.tenant_id = $1 AND b.outlet_id = $2 AND fs.deleted_at IS NULL`,
		id.TenantID, outletID).Scan(&assetCash, &assetBalance); err != nil {
		httpx.Fail(w, err)
		return
	}

	bankOps := s.AdminBank + s.Operational + transferFee
	grossProfit := s.GrossProfit
	profit := s.GrossProfit - bankOps

	visible, err := a.gateFields(r.Context(), id, transactionGates)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	if !visible["profit"] {
		grossProfit = 0
		profit = 0
	}
	if !visible["asset"] {
		assetCash = 0
		assetBalance = 0
	}

	httpx.Data(w, http.StatusOK, map[string]any{
		"transfer":          s.Transfer,
		"cash_withdrawal":   s.CashOut,
		"omset":             s.Omset,
		"admin_bank":        s.AdminBank,
		"operational":       s.Operational + transferFee,
		"bank_ops_fee":      bankOps,
		"gross_profit":      grossProfit,
		"profit":            profit,
		"total_transaction": s.Count,
		"asset_cash":        assetCash,
		"asset_balance":     assetBalance,
		"total_asset":       assetCash + assetBalance,
	})
}

type transactionRequest struct {
	OutletID             int64   `json:"outlet_id"`
	TxType               string  `json:"tx_type"`
	TransferKind         *string `json:"transfer_kind"`
	SourceFundingID      *int64  `json:"source_funding_id"`
	DestinationFundingID *int64  `json:"destination_funding_id"`
	Amount               int64   `json:"amount"`
	AdminIn              int64   `json:"admin_in"`
	AdminOut             int64   `json:"admin_out"`
	AdminCounter         int64   `json:"admin_counter"`
	AdminBank            int64   `json:"admin_bank"`
	CostPrice            int64   `json:"cost_price"`
	SellPrice            int64   `json:"sell_price"`
	Note                 *string `json:"note"`
	OccurredAt           string  `json:"occurred_at"`
}

func (req transactionRequest) validate() error {
	needSource := map[string]bool{"cash_withdrawal": true, "transfer": true, "pulsa": true, "digital_payment": true, "operational": true}
	needDestination := map[string]bool{"cash_withdrawal": true, "transfer": true, "transfer_service": true, "pulsa": true, "agent_fee": true, "digital_payment": true}

	switch req.TxType {
	case "cash_withdrawal", "transfer", "transfer_service", "pulsa", "agent_fee", "digital_payment", "operational":
	default:
		return httpx.BadRequest("jenis transaksi tidak dikenal")
	}
	if needSource[req.TxType] && req.SourceFundingID == nil {
		return httpx.BadRequest("sumber dana wajib diisi")
	}
	if needDestination[req.TxType] && req.DestinationFundingID == nil {
		return httpx.BadRequest("tujuan dana wajib diisi")
	}
	if needSource[req.TxType] && needDestination[req.TxType] &&
		req.SourceFundingID != nil && req.DestinationFundingID != nil &&
		*req.SourceFundingID == *req.DestinationFundingID {
		return httpx.BadRequest("sumber dana dan tujuan dana tidak boleh sama")
	}
	if req.Amount < 0 || req.AdminIn < 0 || req.AdminOut < 0 || req.AdminCounter < 0 ||
		req.AdminBank < 0 || req.CostPrice < 0 || req.SellPrice < 0 {
		return httpx.BadRequest("nominal tidak boleh negatif")
	}

	switch req.TxType {
	case "cash_withdrawal", "transfer", "agent_fee", "operational":
		if req.Amount <= 0 {
			return httpx.BadRequest("nominal wajib lebih dari nol")
		}
	case "transfer_service":
		if req.AdminCounter <= 0 {
			return httpx.BadRequest("admin jasa transfer wajib lebih dari nol")
		}
	case "pulsa", "digital_payment":
		if req.SellPrice <= 0 || req.CostPrice <= 0 {
			return httpx.BadRequest("harga modal dan harga jual wajib diisi")
		}
	}
	if req.TxType == "transfer" && req.TransferKind == nil {
		return httpx.BadRequest("tipe transfer wajib dipilih")
	}
	return nil
}

func (req transactionRequest) entries() []ledger.Entry {
	var entries []ledger.Entry
	add := func(id *int64, delta int64) {
		if id != nil && delta != 0 {
			entries = append(entries, ledger.Entry{FundingSourceID: *id, Delta: delta})
		}
	}
	switch req.TxType {
	case "cash_withdrawal":
		add(req.SourceFundingID, -req.Amount+req.AdminOut)
		add(req.DestinationFundingID, req.Amount+req.AdminIn-req.AdminBank)
	case "transfer":
		add(req.SourceFundingID, -req.Amount-req.AdminBank)
		add(req.DestinationFundingID, req.Amount+req.AdminCounter)
	case "transfer_service":
		add(req.DestinationFundingID, req.AdminCounter)
	case "pulsa", "digital_payment":
		add(req.SourceFundingID, -req.CostPrice)
		add(req.DestinationFundingID, req.SellPrice)
	case "agent_fee":
		add(req.DestinationFundingID, req.Amount)
	case "operational":
		add(req.SourceFundingID, -req.Amount)
	}
	return entries
}

func (a *App) CreateTransaction(w http.ResponseWriter, r *http.Request) {
	var req transactionRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.Fail(w, err)
		return
	}
	if err := req.validate(); err != nil {
		httpx.Fail(w, err)
		return
	}
	id := identityOf(r)
	if err := a.authorizeOutlet(r.Context(), id, req.OutletID); err != nil {
		httpx.Fail(w, err)
		return
	}
	if err := a.assertFundingInOutlet(r.Context(), id.TenantID, req.OutletID, req.SourceFundingID, req.DestinationFundingID); err != nil {
		httpx.Fail(w, err)
		return
	}
	occurredAt, err := a.parseOccurredAt(req.OccurredAt)
	if err != nil {
		httpx.Fail(w, err)
		return
	}

	var documentID int64
	err = withTx(r.Context(), a, func(tx pgx.Tx) error {
		docID, err := ledger.Post(r.Context(), tx, ledger.Document{
			TenantID:   id.TenantID,
			OutletID:   req.OutletID,
			DocType:    ledger.DocTransaction,
			OccurredAt: occurredAt,
			CreatedBy:  &id.UserID,
			Note:       req.Note,
		}, req.entries())
		if err != nil {
			return err
		}
		documentID = docID
		return insertTransactionDetail(r.Context(), tx, id.TenantID, docID, req)
	})
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	a.respondDocument(w, r, documentID)
}

func (a *App) UpdateTransaction(w http.ResponseWriter, r *http.Request) {
	documentID, err := pathID(r, "documentID")
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	var req transactionRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.Fail(w, err)
		return
	}
	if err := req.validate(); err != nil {
		httpx.Fail(w, err)
		return
	}
	id := identityOf(r)
	if err := a.authorizeOutlet(r.Context(), id, req.OutletID); err != nil {
		httpx.Fail(w, err)
		return
	}
	if err := a.assertFundingInOutlet(r.Context(), id.TenantID, req.OutletID, req.SourceFundingID, req.DestinationFundingID); err != nil {
		httpx.Fail(w, err)
		return
	}
	occurredAt, err := a.parseOccurredAt(req.OccurredAt)
	if err != nil {
		httpx.Fail(w, err)
		return
	}

	var newID int64
	err = withTx(r.Context(), a, func(tx pgx.Tx) error {
		if err := ledger.Void(r.Context(), tx, id.TenantID, documentID, &id.UserID); err != nil {
			return err
		}
		docID, err := ledger.Post(r.Context(), tx, ledger.Document{
			TenantID:           id.TenantID,
			OutletID:           req.OutletID,
			DocType:            ledger.DocTransaction,
			OccurredAt:         occurredAt,
			CreatedBy:          &id.UserID,
			Note:               req.Note,
			ReplacesDocumentID: &documentID,
		}, req.entries())
		if err != nil {
			return err
		}
		newID = docID
		return insertTransactionDetail(r.Context(), tx, id.TenantID, docID, req)
	})
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	a.respondDocument(w, r, newID)
}

func (a *App) DeleteTransaction(w http.ResponseWriter, r *http.Request) {
	a.voidDocument(w, r, ledger.DocTransaction)
}

func insertTransactionDetail(ctx context.Context, tx pgx.Tx, tenantID, documentID int64, req transactionRequest) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO transactions (
			document_id, tenant_id, tx_type, transfer_kind,
			source_funding_id, destination_funding_id,
			amount, admin_in, admin_out, admin_counter, admin_bank, cost_price, sell_price
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13)`,
		documentID, tenantID, req.TxType, req.TransferKind,
		req.SourceFundingID, req.DestinationFundingID,
		req.Amount, req.AdminIn, req.AdminOut, req.AdminCounter, req.AdminBank,
		req.CostPrice, req.SellPrice)
	return err
}

func (a *App) assertFundingInOutlet(ctx context.Context, tenantID, outletID int64, ids ...*int64) error {
	for _, fundingID := range ids {
		if fundingID == nil {
			continue
		}
		owner, err := a.fundingOutlet(ctx, tenantID, *fundingID)
		if err != nil {
			return err
		}
		if owner != outletID {
			return httpx.BadRequest("sumber dana bukan milik outlet ini")
		}
	}
	return nil
}

func (a *App) voidDocument(w http.ResponseWriter, r *http.Request, expectedType string) {
	documentID, err := pathID(r, "documentID")
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	id := identityOf(r)

	var docType string
	var outletID int64
	err = a.Pool.QueryRow(r.Context(), `
		SELECT doc_type, outlet_id FROM ledger_documents WHERE tenant_id = $1 AND id = $2`,
		id.TenantID, documentID).Scan(&docType, &outletID)
	if err != nil {
		httpx.Fail(w, notFoundIfNoRows(err, "dokumen tidak ditemukan"))
		return
	}
	if docType != expectedType {
		httpx.Fail(w, httpx.BadRequest("jenis dokumen tidak sesuai"))
		return
	}
	if err := a.authorizeOutlet(r.Context(), id, outletID); err != nil {
		httpx.Fail(w, err)
		return
	}

	err = withTx(r.Context(), a, func(tx pgx.Tx) error {
		return ledger.Void(r.Context(), tx, id.TenantID, documentID, &id.UserID)
	})
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.JSON(w, http.StatusNoContent, nil)
}

func (a *App) respondDocument(w http.ResponseWriter, r *http.Request, documentID int64) {
	id := identityOf(r)

	var row ledgerRow
	err := a.Pool.QueryRow(r.Context(), `
		SELECT d.id, d.doc_no, d.doc_type, COALESCE(tx.tx_type, d.doc_type), d.status, d.occurred_at,
		       d.outlet_id, d.created_by, u.full_name, tx.transfer_kind, src.name, dst.name,
		       COALESCE(` + txNominal("tx") + `,0), COALESCE(tx.admin_in,0), COALESCE(tx.admin_out,0),
		       COALESCE(tx.admin_counter,0), COALESCE(tx.admin_bank,0),
		       COALESCE(tx.cost_price,0), COALESCE(tx.sell_price,0), COALESCE(tx.gross_profit,0), d.note
		FROM ledger_documents d
		LEFT JOIN transactions tx ON tx.document_id = d.id
		LEFT JOIN users u ON u.id = d.created_by
		LEFT JOIN funding_sources src ON src.id = tx.source_funding_id
		LEFT JOIN funding_sources dst ON dst.id = tx.destination_funding_id
		WHERE d.tenant_id = $1 AND d.id = $2`, id.TenantID, documentID).
		Scan(&row.ID, &row.DocNo, &row.DocType, &row.Kind, &row.Status, &row.OccurredAt,
			&row.OutletID, &row.CreatedByID, &row.CreatedByName, &row.TransferKind,
			&row.SourceName, &row.DestinationName,
			&row.Amount, &row.AdminIn, &row.AdminOut, &row.AdminCounter, &row.AdminBank,
			&row.CostPrice, &row.SellPrice, &row.GrossProfit, &row.Note)
	if err != nil {
		httpx.Fail(w, notFoundIfNoRows(err, "dokumen tidak ditemukan"))
		return
	}

	entries, err := a.entriesByDocument(r.Context(), id.TenantID, []int64{documentID})
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	row.Entries = entries[documentID]
	if row.Entries == nil {
		row.Entries = []ledgerEntryView{}
	}
	row.CashDirection = cashDirection(row.Entries, row.OutletID)

	httpx.Data(w, http.StatusOK, row)
}
