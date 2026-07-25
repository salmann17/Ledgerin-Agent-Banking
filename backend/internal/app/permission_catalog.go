package app

type permissionItem struct {
	Key     string `json:"key"`
	Group   string `json:"group"`
	Label   string `json:"label"`
	Default bool   `json:"-"`
}

var staffPermissions = []permissionItem{
	{"dashboard.filter_date", "dashboard", "Filter tanggal", true},
	{"dashboard.filter_total_tx", "dashboard", "Filter total transaksi", true},
	{"dashboard.view_omset", "dashboard", "Lihat omset", true},
	{"dashboard.view_bank_fee", "dashboard", "Lihat potongan bank", false},
	{"dashboard.view_profit", "dashboard", "Lihat profit", false},
	{"dashboard.view_chart_detail", "dashboard", "Lihat detail chart", false},
	{"transaction.view_total_asset", "transaksi", "Lihat total aset", false},
	{"transaction.view_profit", "transaksi", "Lihat profit", false},
	{"transaction.delete", "transaksi", "Hapus transaksi", false},
	{"transaction.edit", "transaksi", "Edit transaksi", true},
	{"transaction.export_excel", "transaksi", "Laporan Excel transaksi", true},
	{"transaction.wa_total_profit", "transaksi", "Total profit laporan WA", false},
	{"balance_transfer.create", "pindah saldo", "Tambah pemindahan", true},
	{"balance_transfer.delete", "pindah saldo", "Hapus pemindahan", false},
	{"balance_adjustment.withdraw_create", "ambil & tambah saldo", "Ambil saldo", true},
	{"balance_adjustment.deposit_create", "ambil & tambah saldo", "Tambah saldo", true},
	{"balance_adjustment.withdraw_delete", "ambil & tambah saldo", "Hapus ambil saldo", false},
	{"funding_source.create", "saldo awal", "Tambah saldo kas", false},
	{"funding_source.edit", "saldo awal", "Edit saldo kas", false},
	{"funding_source.delete", "saldo awal", "Hapus saldo kas", false},
	{"cashier.view_cost", "kasir/produk fisik", "Lihat modal fisik", false},
	{"cashier.edit_tx", "kasir/produk fisik", "Edit transaksi fisik", false},
	{"cashier.delete_tx", "kasir/produk fisik", "Hapus transaksi fisik", false},
	{"product.create", "data produk", "Tambah produk", false},
	{"product.edit", "data produk", "Edit produk", false},
	{"product.stock_out", "data produk", "Kurangi stok", false},
	{"product.stock_in", "data produk", "Tambah stok", false},
}

var supervisorPermissions = []permissionItem{
	{"dashboard.view_asset_cash", "menu utama/dashboard", "Lihat aset cash", true},
	{"dashboard.view_gross_profit", "menu utama/dashboard", "Lihat profit kotor", true},
	{"dashboard.view_net_profit", "menu utama/dashboard", "Lihat profit bersih", true},
	{"dashboard.report_yearly", "menu utama/dashboard", "Laporan tahunan", true},
	{"dashboard.view_balance", "menu utama/dashboard", "Lihat saldo", true},
	{"dashboard.view_bank_ops_fee", "menu utama/dashboard", "Lihat pot bank + operasional", true},
	{"dashboard.view_total_tx", "menu utama/dashboard", "Lihat total transaksi", true},
	{"dashboard.report_monthly", "menu utama/dashboard", "Laporan bulanan", true},
	{"dashboard.view_total_asset", "menu utama/dashboard", "Lihat total aset", true},
	{"dashboard.view_expense", "menu utama/dashboard", "Lihat pengeluaran", true},
	{"dashboard.view_omset", "menu utama/dashboard", "Lihat omset", true},
	{"dashboard.view_all_outlets", "menu utama/dashboard", "Lihat ringkasan seluruh outlet", true},
	{"transaction.create", "menu utama/transaksi", "Tambah transaksi", true},
	{"transaction.export", "menu utama/transaksi", "Cetak Excel/cashflow", true},
	{"transaction.wa_report", "menu utama/transaksi", "Generate laporan WA", true},
	{"transaction.delete", "menu utama/transaksi", "Hapus transaksi", false},
	{"transaction.view_profit", "menu utama/transaksi", "Lihat profit", true},
	{"transaction.edit", "menu utama/transaksi", "Edit transaksi", true},
	{"transaction.view_total_asset", "menu utama/transaksi", "Lihat total aset", true},
	{"cashier.access", "menu utama/kasir", "Kasir", false},
	{"balance_transfer.create", "kelola data/pindah saldo", "Tambah pemindahan", true},
	{"balance_transfer.delete", "kelola data/pindah saldo", "Hapus pemindahan", false},
	{"balance_transfer.cross_outlet", "kelola data/pindah saldo", "Pemindahan lintas cabang", true},
	{"balance_adjustment.withdraw", "kelola data/ambil & tambah saldo", "Ambil saldo", true},
	{"balance_adjustment.deposit", "kelola data/ambil & tambah saldo", "Tambah saldo", true},
	{"balance_adjustment.delete", "kelola data/ambil & tambah saldo", "Hapus data", false},
	{"funding_source.create", "kelola data/saldo awal", "Tambah data", true},
	{"funding_source.edit", "kelola data/saldo awal", "Edit data", true},
	{"expense.create", "operasional data/pengeluaran", "Tambah pengeluaran", true},
	{"expense.edit", "operasional data/pengeluaran", "Edit pengeluaran", true},
	{"expense.delete", "operasional data/pengeluaran", "Hapus pengeluaran", false},
	{"product.create", "produk fisik/data produk", "Tambah produk", false},
	{"product.view_cost", "produk fisik/data produk", "Lihat harga modal", false},
	{"product.edit", "produk fisik/data produk", "Edit produk", false},
	{"product.stock_opname", "produk fisik/data produk", "Kelola stok (opname)", false},
	{"product.delete", "produk fisik/data produk", "Hapus produk", false},
	{"product.export", "produk fisik/data produk", "Cetak Excel", false},
	{"product_category.access", "produk fisik", "Master kategori", false},
	{"product_recap.access", "produk fisik", "Rekap transaksi", false},
	{"product_transaction.access", "produk fisik", "Data transaksi fisik", false},
	{"product_stock_history.access", "produk fisik", "Riwayat stok", false},
	{"customer.create", "utang piutang/pelanggan", "Tambah pelanggan", true},
	{"customer.edit", "utang piutang/pelanggan", "Edit pelanggan", true},
	{"customer.delete", "utang piutang/pelanggan", "Hapus pelanggan", false},
	{"debt.create", "utang piutang/catatan hutang", "Tambah hutang baru", true},
	{"debt.update_status", "utang piutang/catatan hutang", "Update status lunas", true},
	{"debt.wa_reminder", "utang piutang/catatan hutang", "Tagih via WA", true},
}

func permissionsFor(role string) []permissionItem {
	if role == "supervisor" {
		return supervisorPermissions
	}
	return staffPermissions
}
