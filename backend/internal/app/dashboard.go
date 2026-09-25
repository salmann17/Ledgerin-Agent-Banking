package app

import (
	"context"
	"net/http"
	"time"

	"github.com/ledgerin/backend/internal/auth"
	"github.com/ledgerin/backend/internal/httpx"
)

type outletMetrics struct {
	OutletID     int64  `json:"outlet_id"`
	OutletName   string `json:"outlet_name"`
	TotalTx      int64  `json:"total_transaction"`
	Omset        int64  `json:"omset"`
	GrossProfit  int64  `json:"gross_profit"`
	BankOpsFee   int64  `json:"bank_ops_fee"`
	Profit       int64  `json:"profit"`
	Expense      int64  `json:"expense"`
	NetProfit    int64  `json:"net_profit"`
	AssetCash    int64  `json:"asset_cash"`
	AssetBalance int64  `json:"asset_balance"`
	TotalAsset   int64  `json:"total_asset"`
}

var dashboardGates = map[string][]string{
	"omset":        {"dashboard.view_omset"},
	"gross_profit": {"dashboard.view_profit", "dashboard.view_gross_profit"},
	"bank_ops_fee": {"dashboard.view_bank_fee", "dashboard.view_bank_ops_fee"},
	"expense":      {"dashboard.view_expense"},
	"net_profit":   {"dashboard.view_net_profit", "dashboard.view_profit"},
	"asset":        {"dashboard.view_total_asset", "dashboard.view_asset_cash", "dashboard.view_balance"},
}

func (m *outletMetrics) hideRestricted(visible map[string]bool) {
	if !visible["omset"] {
		m.Omset = 0
	}
	if !visible["gross_profit"] {
		m.GrossProfit = 0
	}
	if !visible["bank_ops_fee"] {
		m.BankOpsFee = 0
	}
	if !visible["gross_profit"] || !visible["bank_ops_fee"] {
		m.Profit = 0
	}
	if !visible["expense"] {
		m.Expense = 0
	}
	if !visible["net_profit"] || !visible["expense"] {
		m.NetProfit = 0
	}
	if !visible["asset"] {
		m.AssetCash = 0
		m.AssetBalance = 0
		m.TotalAsset = 0
	}
}

func (a *App) periodFromRequest(r *http.Request) (time.Time, time.Time, error) {
	now := time.Now().In(a.Loc)
	year := httpx.QueryInt(r, "year", now.Year())
	month := httpx.QueryInt(r, "month", 0)

	if raw := r.URL.Query().Get("date"); raw != "" {
		day, err := time.ParseInLocation("2006-01-02", raw, a.Loc)
		if err != nil {
			return time.Time{}, time.Time{}, httpx.BadRequest("format tanggal harus YYYY-MM-DD")
		}
		return day, day.AddDate(0, 0, 1), nil
	}
	if month >= 1 && month <= 12 {
		start, end := monthRange(a.Loc, year, month)
		return start, end, nil
	}
	start, end := yearRange(a.Loc, year)
	return start, end, nil
}

func (a *App) outletMetrics(ctx context.Context, id auth.Identity, outletIDs []int64, from, to time.Time, userID *int64) ([]outletMetrics, error) {
	rows, err := a.Pool.Query(ctx, `
		WITH tx AS (
			SELECT d.outlet_id,
			       count(*) AS total_tx,
			       COALESCE(sum(t.amount) FILTER (WHERE t.tx_type <> 'operational'),0) AS omset,
			       COALESCE(sum(t.gross_profit),0) AS gross_profit,
			       COALESCE(sum(t.admin_bank),0) AS admin_bank,
			       COALESCE(sum(t.amount) FILTER (WHERE t.tx_type = 'operational'),0) AS operational
			FROM ledger_documents d
			JOIN transactions t ON t.document_id = d.id
			WHERE d.tenant_id = $1 AND d.outlet_id = ANY($2) AND d.status = 'posted'
			  AND d.occurred_at >= $3 AND d.occurred_at < $4
			  AND ($5::bigint IS NULL OR d.created_by = $5)
			GROUP BY d.outlet_id
		), transfer_fee AS (
			SELECT outlet_id, COALESCE(sum(admin_amount),0) AS fee FROM (
				SELECT bt.from_outlet_id AS outlet_id, bt.admin_amount
				FROM ledger_documents d JOIN balance_transfers bt ON bt.document_id = d.id
				WHERE d.tenant_id = $1 AND d.status = 'posted'
				  AND d.occurred_at >= $3 AND d.occurred_at < $4
				  AND bt.operational_borne_by = 'sender'
				UNION ALL
				SELECT bt.to_outlet_id, bt.admin_amount
				FROM ledger_documents d JOIN balance_transfers bt ON bt.document_id = d.id
				WHERE d.tenant_id = $1 AND d.status = 'posted'
				  AND d.occurred_at >= $3 AND d.occurred_at < $4
				  AND bt.operational_borne_by = 'receiver'
			) f WHERE outlet_id = ANY($2) GROUP BY outlet_id
		), exp AS (
			SELECT e.outlet_id, COALESCE(sum(e.amount),0) AS expense
			FROM expenses e
			WHERE e.tenant_id = $1 AND e.outlet_id = ANY($2) AND e.status = 'posted'
			  AND e.expense_date >= $3::date AND e.expense_date < $4::date
			  AND ($5::bigint IS NULL OR e.created_by = $5)
			GROUP BY e.outlet_id
		), bal AS (
			SELECT b.outlet_id,
			       COALESCE(sum(b.balance) FILTER (WHERE fs.kind = 'cash_drawer'),0) AS asset_cash,
			       COALESCE(sum(b.balance) FILTER (WHERE fs.kind <> 'cash_drawer'),0) AS asset_balance
			FROM funding_source_balances b
			JOIN funding_sources fs ON fs.id = b.funding_source_id AND fs.deleted_at IS NULL
			WHERE b.tenant_id = $1 AND b.outlet_id = ANY($2)
			GROUP BY b.outlet_id
		)
		SELECT o.id, o.name,
		       COALESCE(tx.total_tx,0), COALESCE(tx.omset,0), COALESCE(tx.gross_profit,0),
		       COALESCE(tx.admin_bank,0) + COALESCE(tx.operational,0) + COALESCE(transfer_fee.fee,0),
		       COALESCE(exp.expense,0), COALESCE(bal.asset_cash,0), COALESCE(bal.asset_balance,0)
		FROM outlets o
		LEFT JOIN tx ON tx.outlet_id = o.id
		LEFT JOIN transfer_fee ON transfer_fee.outlet_id = o.id
		LEFT JOIN exp ON exp.outlet_id = o.id
		LEFT JOIN bal ON bal.outlet_id = o.id
		WHERE o.tenant_id = $1 AND o.id = ANY($2) AND o.deleted_at IS NULL
		ORDER BY o.id`, id.TenantID, outletIDs, from, to, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []outletMetrics{}
	for rows.Next() {
		var m outletMetrics
		if err := rows.Scan(&m.OutletID, &m.OutletName, &m.TotalTx, &m.Omset,
			&m.GrossProfit, &m.BankOpsFee, &m.Expense, &m.AssetCash, &m.AssetBalance); err != nil {
			return nil, err
		}
		m.Profit = m.GrossProfit - m.BankOpsFee
		m.NetProfit = m.Profit - m.Expense
		m.TotalAsset = m.AssetCash + m.AssetBalance
		list = append(list, m)
	}
	return list, rows.Err()
}

func (a *App) DashboardSummary(w http.ResponseWriter, r *http.Request) {
	id := identityOf(r)
	from, to, err := a.periodFromRequest(r)
	if err != nil {
		httpx.Fail(w, err)
		return
	}

	outletIDs, err := a.accessibleOutletIDs(r.Context(), id)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	if len(outletIDs) == 0 {
		httpx.Data(w, http.StatusOK, map[string]any{
			"period_from":  from,
			"period_to":    to,
			"outlet_count": 0,
			"summary":      outletMetrics{},
		})
		return
	}

	metrics, err := a.outletMetrics(r.Context(), id, outletIDs, from, to, nil)
	if err != nil {
		httpx.Fail(w, err)
		return
	}

	var total outletMetrics
	for _, m := range metrics {
		total.TotalTx += m.TotalTx
		total.Omset += m.Omset
		total.GrossProfit += m.GrossProfit
		total.BankOpsFee += m.BankOpsFee
		total.Expense += m.Expense
		total.AssetCash += m.AssetCash
		total.AssetBalance += m.AssetBalance
	}
	total.Profit = total.GrossProfit - total.BankOpsFee
	total.NetProfit = total.Profit - total.Expense
	total.TotalAsset = total.AssetCash + total.AssetBalance

	visible, err := a.gateFields(r.Context(), id, dashboardGates)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	total.hideRestricted(visible)

	httpx.Data(w, http.StatusOK, map[string]any{
		"period_from":  from,
		"period_to":    to,
		"outlet_count": len(metrics),
		"summary":      total,
	})
}

func (a *App) DashboardOutlets(w http.ResponseWriter, r *http.Request) {
	id := identityOf(r)
	from, to, err := a.periodFromRequest(r)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	userID := httpx.QueryInt64(r, "user_id")

	outletIDs, err := a.accessibleOutletIDs(r.Context(), id)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	if len(outletIDs) == 0 {
		httpx.Data(w, http.StatusOK, map[string]any{
			"period_from": from,
			"period_to":   to,
			"outlets":     []map[string]any{},
		})
		return
	}

	metrics, err := a.outletMetrics(r.Context(), id, outletIDs, from, to, userID)
	if err != nil {
		httpx.Fail(w, err)
		return
	}

	staff, err := a.recordersByOutlet(r.Context(), id.TenantID, outletIDs)
	if err != nil {
		httpx.Fail(w, err)
		return
	}

	visible, err := a.gateFields(r.Context(), id, dashboardGates)
	if err != nil {
		httpx.Fail(w, err)
		return
	}

	cards := make([]map[string]any, 0, len(metrics))
	for _, m := range metrics {
		list := staff[m.OutletID]
		if list == nil {
			list = []userBriefOption{}
		}
		m.hideRestricted(visible)
		cards = append(cards, map[string]any{"metrics": m, "staff": list})
	}

	httpx.Data(w, http.StatusOK, map[string]any{
		"period_from": from,
		"period_to":   to,
		"outlets":     cards,
	})
}

type userBriefOption struct {
	ID       int64  `json:"id"`
	FullName string `json:"full_name"`
	Role     string `json:"role"`
}

func (a *App) recordersByOutlet(ctx context.Context, tenantID int64, outletIDs []int64) (map[int64][]userBriefOption, error) {
	rows, err := a.Pool.Query(ctx, `
		SELECT o.id, u.id, u.full_name, u.role
		FROM outlets o
		JOIN users u ON u.tenant_id = o.tenant_id AND u.deleted_at IS NULL
		WHERE o.tenant_id = $1 AND o.id = ANY($2) AND o.deleted_at IS NULL
		  AND (
		    u.outlet_id = o.id
		    OR u.role = 'owner'
		    OR (u.role = 'supervisor' AND EXISTS (
		        SELECT 1 FROM supervisor_assignments sa
		        WHERE sa.tenant_id = u.tenant_id AND sa.user_id = u.id
		          AND (sa.outlet_id IS NULL OR sa.outlet_id = o.id)))
		  )
		ORDER BY u.outlet_id NULLS LAST, u.full_name`, tenantID, outletIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := map[int64][]userBriefOption{}
	for rows.Next() {
		var outletID int64
		var opt userBriefOption
		if err := rows.Scan(&outletID, &opt.ID, &opt.FullName, &opt.Role); err != nil {
			return nil, err
		}
		result[outletID] = append(result[outletID], opt)
	}
	return result, rows.Err()
}
