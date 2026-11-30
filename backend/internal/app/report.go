package app

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/xuri/excelize/v2"

	"github.com/ledgerin/backend/internal/httpx"
)

var (
	dayNames   = [...]string{"Minggu", "Senin", "Selasa", "Rabu", "Kamis", "Jumat", "Sabtu"}
	monthNames = [...]string{"", "Januari", "Februari", "Maret", "April", "Mei", "Juni",
		"Juli", "Agustus", "September", "Oktober", "November", "Desember"}
	kindLabels = map[string]string{
		"cash_withdrawal":    "Tarik Tunai",
		"transfer":           "Transfer",
		"transfer_service":   "Jasa Transfer",
		"pulsa":              "Mode Pulsa",
		"agent_fee":          "Fee Agen",
		"digital_payment":    "Pembayaran Digital",
		"operational":        "Operasional",
		"balance_transfer":   "Pemindahan Saldo",
		"balance_adjustment": "Ambil/Tambah Saldo",
		"debt":               "Hutang Pelanggan",
		"debt_payment":       "Pelunasan Hutang",
		"expense":            "Pengeluaran",
		"payroll":            "Penggajian",
	}
)

func labelOf(kind string) string {
	if v, ok := kindLabels[kind]; ok {
		return v
	}
	return kind
}

func longDate(t time.Time) string {
	return fmt.Sprintf("%s, %d %s %d", dayNames[int(t.Weekday())], t.Day(), monthNames[int(t.Month())], t.Year())
}

func rupiah(v int64) string {
	sign := ""
	if v < 0 {
		sign = "-"
		v = -v
	}
	digits := fmt.Sprintf("%d", v)
	var parts []string
	for len(digits) > 3 {
		parts = append([]string{digits[len(digits)-3:]}, parts...)
		digits = digits[:len(digits)-3]
	}
	parts = append([]string{digits}, parts...)
	return "Rp " + sign + strings.Join(parts, ".")
}

func thousands(v int64) string {
	return strings.ReplaceAll(strings.TrimPrefix(rupiah(v), "Rp "), ".", ",")
}

func shortDate(t time.Time) string {
	return fmt.Sprintf("%s, %s", dayNames[int(t.Weekday())], t.Format("02/01/2006"))
}

func plainDate(t time.Time) string {
	return fmt.Sprintf("%d %s %d", t.Day(), monthNames[int(t.Month())], t.Year())
}

func rangeLabel(from, to time.Time) string {
	return fmt.Sprintf("Periode: %s s.d %s", plainDate(from), plainDate(to.Add(-time.Second)))
}

func periodLabel(from, to time.Time) string {
	last := to.Add(-time.Second)
	if plainDate(from) == plainDate(last) {
		return "Tanggal: " + longDate(from)
	}
	return rangeLabel(from, to)
}

func documentAmount(row ledgerRow) int64 {
	if row.Amount != 0 || row.DocType == "transaction" {
		return row.Amount
	}
	for _, e := range row.Entries {
		if e.Delta < 0 {
			return -e.Delta
		}
	}
	if len(row.Entries) > 0 {
		return row.Entries[0].Delta
	}
	return 0
}

type reportContext struct {
	OutletID   int64
	OutletName string
	From       time.Time
	To         time.Time
	UserID     *int64
	FundingID  *int64
}

func (a *App) reportContext(r *http.Request) (reportContext, error) {
	outletID, err := a.outletFromPath(r)
	if err != nil {
		return reportContext{}, err
	}
	id := identityOf(r)

	var name string
	if err := a.Pool.QueryRow(r.Context(), `SELECT name FROM outlets WHERE tenant_id = $1 AND id = $2`,
		id.TenantID, outletID).Scan(&name); err != nil {
		return reportContext{}, notFoundIfNoRows(err, "outlet tidak ditemukan")
	}

	now := time.Now().In(a.Loc)
	from, err := httpx.QueryDate(r, "date_from", a.Loc, false)
	if err != nil {
		return reportContext{}, err
	}
	to, err := httpx.QueryDate(r, "date_to", a.Loc, true)
	if err != nil {
		return reportContext{}, err
	}
	if from == nil {
		start := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, a.Loc)
		from = &start
	}
	if to == nil {
		end := from.Add(24*time.Hour - time.Nanosecond)
		to = &end
	}

	return reportContext{
		OutletID:   outletID,
		OutletName: name,
		From:       *from,
		To:         *to,
		UserID:     httpx.QueryInt64(r, "user_id"),
		FundingID:  httpx.QueryInt64(r, "funding_source_id"),
	}, nil
}

func (a *App) reportRows(r *http.Request, ctx reportContext) ([]ledgerRow, error) {
	id := identityOf(r)
	rows, err := a.Pool.Query(r.Context(), `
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
		WHERE d.tenant_id = $1 AND (d.outlet_id = $2 OR d.counterpart_outlet_id = $2)
		  AND d.status = 'posted' AND d.doc_type <> 'opening_balance'
		  AND d.occurred_at >= $3 AND d.occurred_at <= $4
		  AND ($5::bigint IS NULL OR d.created_by = $5)
		  AND ($6::bigint IS NULL OR EXISTS (
		      SELECT 1 FROM ledger_entries e WHERE e.document_id = d.id AND e.funding_source_id = $6))
		ORDER BY d.occurred_at DESC, d.id DESC
		LIMIT 5000`, id.TenantID, ctx.OutletID, ctx.From, ctx.To, ctx.UserID, ctx.FundingID)
	if err != nil {
		return nil, err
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
			&row.CostPrice, &row.SellPrice, &row.GrossProfit, &row.Note); err != nil {
			return nil, err
		}
		list = append(list, row)
		ids = append(ids, row.ID)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	entries, err := a.entriesByDocument(r.Context(), id.TenantID, ids)
	if err != nil {
		return nil, err
	}
	for i := range list {
		list[i].Entries = entries[list[i].ID]
		list[i].CashDirection = cashDirection(list[i].Entries, ctx.OutletID)
	}
	return list, nil
}

func writeSheet(w http.ResponseWriter, f *excelize.File, filename string) {
	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	w.Header().Set("Content-Disposition", "attachment; filename=\""+filename+"\"")
	if err := f.Write(w); err != nil {
		httpx.Fail(w, err)
	}
}

func (a *App) TransactionReport(w http.ResponseWriter, r *http.Request) {
	ctx, err := a.reportContext(r)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	rows, err := a.reportRows(r, ctx)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	id := identityOf(r)

	stats := map[string]int64{}
	var totalTx int64
	var digitalProfit int64
	for _, row := range rows {
		if row.DocType != "transaction" {
			continue
		}
		totalTx++
		stats[row.Kind] += row.Amount
		digitalProfit += row.GrossProfit - row.AdminBank
	}

	balances, err := a.fundingBalances(r, id.TenantID, ctx.OutletID)
	if err != nil {
		httpx.Fail(w, err)
		return
	}

	f := excelize.NewFile()
	sheet := "Worksheet"
	f.SetSheetName(f.GetSheetName(0), sheet)

	set := func(cell string, value any) { _ = f.SetCellValue(sheet, cell, value) }

	set("A1", "LAPORAN TRANSAKSI HARIAN")
	set("A2", periodLabel(ctx.From.In(a.Loc), ctx.To.In(a.Loc)))
	set("A3", strings.ToUpper(ctx.OutletName))
	set("A5", "STATISTIK TRANSAKSI")
	set("A6", "Total Transaksi")
	set("B6", totalTx)
	set("H6", "Tarik Tunai")
	set("I6", rupiah(stats["cash_withdrawal"]))
	set("A7", "Transfer")
	set("B7", rupiah(stats["transfer"]))
	set("H7", "Mode Pulsa")
	set("I7", rupiah(stats["pulsa"]))
	set("A8", "Pembayaran Virtual")
	set("B8", rupiah(stats["digital_payment"]))
	set("H8", "Fee Agen")
	set("I8", rupiah(stats["agent_fee"]))
	set("A9", "Jasa Transfer")
	set("B9", rupiah(stats["transfer_service"]))
	set("H9", "Profit Digital")
	set("I9", rupiah(digitalProfit))

	set("A11", "SUMBER DANA")
	line := 12
	for _, b := range balances {
		set(fmt.Sprintf("A%d", line), b.Name)
		set(fmt.Sprintf("B%d", line), rupiah(b.Balance))
		line++
	}

	header := line + 2
	headers := []string{"No", "Tanggal", "No Transaksi", "Sumber Dana", "Jenis", "Tipe Transaksi",
		"Saldo Awal", "Nominal", "Admin Dalam", "Admin Luar", "Adm Bank", "Saldo Akhir", "Keterangan", "Status"}
	for i, h := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, header)
		set(cell, h)
	}

	for i, row := range rows {
		line := header + 1 + i
		before, after := primaryBalance(row)
		name := ""
		if row.CreatedByName != nil {
			name = *row.CreatedByName
		}
		occurred := row.OccurredAt.In(a.Loc)
		note := "-"
		if row.Note != nil && *row.Note != "" {
			note = *row.Note
		}
		direction := "-"
		if row.CashDirection != nil {
			if *row.CashDirection == "out" {
				direction = "Keluar"
			} else {
				direction = "Masuk"
			}
		}

		values := []any{
			i + 1,
			fmt.Sprintf("%s\n%s\n%s", name, shortDate(occurred), occurred.Format("15:04")),
			row.DocNo,
			fundingPair(row),
			labelOf(row.Kind),
			direction,
			thousands(before),
			thousands(documentAmount(row)),
			thousands(row.AdminIn),
			thousands(row.AdminOut + row.AdminCounter),
			thousands(row.AdminBank),
			thousands(after),
			note,
			"AKTIF",
		}
		for c, v := range values {
			cell, _ := excelize.CoordinatesToCellName(c+1, line)
			set(cell, v)
		}
	}

	writeSheet(w, f, fmt.Sprintf("laporan_transaksi_%s_%s.xlsx",
		strings.ReplaceAll(ctx.OutletName, " ", "_"), ctx.From.Format("02-01-2006")))
}

func primaryBalance(row ledgerRow) (int64, int64) {
	if len(row.Entries) == 0 {
		return 0, 0
	}
	for _, e := range row.Entries {
		if e.Delta < 0 {
			return e.BalanceBefore, e.BalanceAfter
		}
	}
	return row.Entries[0].BalanceBefore, row.Entries[0].BalanceAfter
}

func fundingPair(row ledgerRow) string {
	src, dst := "-", "-"
	if row.SourceName != nil {
		src = *row.SourceName
	}
	if row.DestinationName != nil {
		dst = *row.DestinationName
	}
	if row.SourceName == nil && row.DestinationName == nil && len(row.Entries) > 0 {
		src = row.Entries[0].FundingName
		dst = row.Entries[len(row.Entries)-1].FundingName
	}
	return strings.ToUpper(src) + " → " + strings.ToUpper(dst)
}

type fundingBalance struct {
	ID      int64
	Name    string
	Kind    string
	Balance int64
}

func (a *App) fundingBalances(r *http.Request, tenantID, outletID int64) ([]fundingBalance, error) {
	rows, err := a.Pool.Query(r.Context(), `
		SELECT fs.id, fs.name, fs.kind, COALESCE(b.balance,0)
		FROM funding_sources fs
		LEFT JOIN funding_source_balances b ON b.funding_source_id = fs.id
		WHERE fs.tenant_id = $1 AND fs.outlet_id = $2 AND fs.deleted_at IS NULL
		ORDER BY fs.sort_order, fs.id`, tenantID, outletID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []fundingBalance{}
	for rows.Next() {
		var b fundingBalance
		if err := rows.Scan(&b.ID, &b.Name, &b.Kind, &b.Balance); err != nil {
			return nil, err
		}
		list = append(list, b)
	}
	return list, rows.Err()
}

func (a *App) DigitalReport(w http.ResponseWriter, r *http.Request) {
	ctx, err := a.reportContext(r)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	rows, err := a.reportRows(r, ctx)
	if err != nil {
		httpx.Fail(w, err)
		return
	}

	f := excelize.NewFile()
	sheet := "Worksheet"
	f.SetSheetName(f.GetSheetName(0), sheet)
	set := func(cell string, value any) { _ = f.SetCellValue(sheet, cell, value) }

	set("A1", "LAPORAN TRANSAKSI DIGITAL")
	set("A2", rangeLabel(ctx.From.In(a.Loc), ctx.To.In(a.Loc)))
	set("A3", strings.ToUpper(ctx.OutletName))

	headers := []string{"No", "Transaksi Details", "Jenis Transaksi", "Sumber Dana", "Sumber Dana Tujuan",
		"Nominal", "Admin Dalam", "Admin Cash", "Potongan Bank", "Total Admin"}
	for i, h := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 5)
		set(cell, h)
	}

	for i, row := range rows {
		line := 6 + i
		src, dst := "-", "-"
		if row.SourceName != nil {
			src = strings.ToUpper(*row.SourceName)
		}
		if row.DestinationName != nil {
			dst = strings.ToUpper(*row.DestinationName)
		}
		if row.SourceName == nil && row.DestinationName == nil && len(row.Entries) > 0 {
			src = strings.ToUpper(row.Entries[0].FundingName)
			dst = strings.ToUpper(row.Entries[len(row.Entries)-1].FundingName)
		}
		adminCash := row.AdminOut + row.AdminCounter
		values := []any{
			i + 1,
			row.DocNo,
			fmt.Sprintf("%s\n%s", labelOf(row.Kind), row.OccurredAt.In(a.Loc).Format("02/01/2006 15:04")),
			src,
			dst,
			thousands(documentAmount(row)),
			thousands(row.AdminIn),
			thousands(adminCash),
			thousands(row.AdminBank),
			thousands(row.AdminIn + adminCash - row.AdminBank),
		}
		for c, v := range values {
			cell, _ := excelize.CoordinatesToCellName(c+1, line)
			set(cell, v)
		}
	}

	writeSheet(w, f, fmt.Sprintf("laporan_digital_%s_%s.xlsx",
		strings.ReplaceAll(ctx.OutletName, " ", "_"), ctx.From.Format("02-01-2006")))
}

func (a *App) CashflowReport(w http.ResponseWriter, r *http.Request) {
	ctx, err := a.reportContext(r)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	id := identityOf(r)

	rows, err := a.Pool.Query(r.Context(), `
		SELECT fs.id, fs.name,
		       COALESCE(sum(e.delta) FILTER (WHERE e.occurred_at < $3),0) AS opening,
		       COALESCE(sum(e.delta) FILTER (WHERE e.occurred_at >= $3 AND e.occurred_at <= $4 AND e.delta > 0),0) AS debit,
		       COALESCE(-sum(e.delta) FILTER (WHERE e.occurred_at >= $3 AND e.occurred_at <= $4 AND e.delta < 0),0) AS credit,
		       COALESCE(sum(e.delta) FILTER (WHERE e.occurred_at <= $4),0) AS closing
		FROM funding_sources fs
		LEFT JOIN ledger_entries e ON e.funding_source_id = fs.id
		WHERE fs.tenant_id = $1 AND fs.outlet_id = $2 AND fs.deleted_at IS NULL
		GROUP BY fs.id, fs.name, fs.sort_order
		ORDER BY fs.sort_order, fs.id`, id.TenantID, ctx.OutletID, ctx.From, ctx.To)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	defer rows.Close()

	type cashflowLine struct {
		ID                              int64
		Name                            string
		Opening, Debit, Credit, Closing int64
	}
	lines := []cashflowLine{}
	var totalOpening, totalDebit, totalCredit, totalClosing int64
	for rows.Next() {
		var c cashflowLine
		if err := rows.Scan(&c.ID, &c.Name, &c.Opening, &c.Debit, &c.Credit, &c.Closing); err != nil {
			httpx.Fail(w, err)
			return
		}
		totalOpening += c.Opening
		totalDebit += c.Debit
		totalCredit += c.Credit
		totalClosing += c.Closing
		lines = append(lines, c)
	}
	if err := rows.Err(); err != nil {
		httpx.Fail(w, err)
		return
	}

	f := excelize.NewFile()
	sheet := "Cashflow"
	f.SetSheetName(f.GetSheetName(0), sheet)
	set := func(cell string, value any) { _ = f.SetCellValue(sheet, cell, value) }

	set("A1", "LAPORAN CASHFLOW")
	set("A2", periodLabel(ctx.From.In(a.Loc), ctx.To.In(a.Loc)))
	set("A3", strings.ToUpper(ctx.OutletName))
	set("A5", "RINGKASAN SALDO PER BANK")

	for i, h := range []string{"BANK", "Saldo Awal", "Debit", "Kredit", "Saldo Akhir"} {
		cell, _ := excelize.CoordinatesToCellName(i+1, 6)
		set(cell, h)
	}
	line := 7
	for _, c := range lines {
		set(fmt.Sprintf("A%d", line), strings.ToUpper(c.Name))
		set(fmt.Sprintf("B%d", line), thousands(c.Opening))
		set(fmt.Sprintf("C%d", line), thousands(c.Debit))
		set(fmt.Sprintf("D%d", line), thousands(c.Credit))
		set(fmt.Sprintf("E%d", line), thousands(c.Closing))
		line++
	}
	set(fmt.Sprintf("A%d", line), "TOTAL")
	set(fmt.Sprintf("B%d", line), thousands(totalOpening))
	set(fmt.Sprintf("C%d", line), thousands(totalDebit))
	set(fmt.Sprintf("D%d", line), thousands(totalCredit))
	set(fmt.Sprintf("E%d", line), thousands(totalClosing))

	detailStart := line + 3
	set(fmt.Sprintf("A%d", detailStart), "DETAIL TRANSAKSI PER BANK")
	for i, c := range lines {
		nameCell, _ := excelize.CoordinatesToCellName(i*3+1, detailStart+1)
		set(nameCell, strings.ToUpper(c.Name))
		for j, h := range []string{"Debit", "Kredit", "Jasa"} {
			cell, _ := excelize.CoordinatesToCellName(i*3+1+j, detailStart+2)
			set(cell, h)
		}
	}

	detailRows, err := a.reportRows(r, ctx)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	column := map[int64]int{}
	for i, c := range lines {
		column[c.ID] = i*3 + 1
	}
	for i, row := range detailRows {
		line := detailStart + 3 + i
		for _, e := range row.Entries {
			base, ok := column[e.FundingSourceID]
			if !ok {
				continue
			}
			offset := 0
			value := e.Delta
			if value < 0 {
				offset = 1
				value = -value
			}
			cell, _ := excelize.CoordinatesToCellName(base+offset, line)
			set(cell, thousands(value))
			if row.AdminOut+row.AdminCounter > 0 && e.Delta > 0 {
				jasaCell, _ := excelize.CoordinatesToCellName(base+2, line)
				set(jasaCell, thousands(row.AdminOut+row.AdminCounter))
			}
		}
	}

	writeSheet(w, f, fmt.Sprintf("cashflow_%s_%s.xlsx",
		strings.ReplaceAll(ctx.OutletName, " ", "_"), ctx.From.Format("02-01-2006")))
}

func (a *App) WhatsAppPreview(w http.ResponseWriter, r *http.Request) {
	ctx, err := a.reportContext(r)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	rows, err := a.reportRows(r, ctx)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	id := identityOf(r)

	var totalTx, omset, grossProfit, adminBank int64
	for _, row := range rows {
		if row.DocType != "transaction" {
			continue
		}
		totalTx++
		if row.Kind != "operational" {
			omset += row.Amount
		}
		grossProfit += row.GrossProfit
		adminBank += row.AdminBank
	}
	balances, err := a.fundingBalances(r, id.TenantID, ctx.OutletID)
	if err != nil {
		httpx.Fail(w, err)
		return
	}

	var b strings.Builder
	fmt.Fprintf(&b, "*LAPORAN TRANSAKSI*\n%s\n%s\n\n", strings.ToUpper(ctx.OutletName),
		strings.TrimPrefix(strings.TrimPrefix(periodLabel(ctx.From.In(a.Loc), ctx.To.In(a.Loc)), "Tanggal: "), "Periode: "))
	fmt.Fprintf(&b, "Total transaksi : %d\n", totalTx)
	fmt.Fprintf(&b, "Omset           : %s\n", rupiah(omset))
	fmt.Fprintf(&b, "Profit kotor    : %s\n", rupiah(grossProfit))
	fmt.Fprintf(&b, "Potongan bank   : %s\n", rupiah(adminBank))
	fmt.Fprintf(&b, "Profit          : %s\n\n", rupiah(grossProfit-adminBank))
	b.WriteString("*SALDO SUMBER DANA*\n")
	var totalAsset int64
	for _, bal := range balances {
		fmt.Fprintf(&b, "%-14s: %s\n", bal.Name, rupiah(bal.Balance))
		totalAsset += bal.Balance
	}
	fmt.Fprintf(&b, "\nTotal aset      : %s", rupiah(totalAsset))

	httpx.Data(w, http.StatusOK, map[string]any{
		"message":     b.String(),
		"outlet_name": ctx.OutletName,
		"period_from": ctx.From,
		"period_to":   ctx.To,
	})
}
