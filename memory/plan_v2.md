# Plan SDLC — Ledgerin (v2)

Menggantikan `plan_v1.md`. Perubahan v1 → v2 menyusul keputusan user (A2/A3/A4 diserahkan ke PM): **pengeluaran, pelunasan hutang, dan penggajian yang dibayar kini memotong/menambah saldo platform**. Rinciannya di `memory/decisions_v2.md` (D7, D8, D9, D15, D16, D17).

Sumber: `docs/ledgerin.md` + `docs/BRILINK _PROJECT.txt` + contoh export `docs/*.xlsx`.
Stack: Go (chi/Fiber + pgx + sqlc) · Next.js App Router TS · PostgreSQL · SaaS multi-tenant.

---

## 1. Ringkasan Produk

Ledgerin adalah platform SaaS multi-tenant untuk agen keuangan / laku pandai multi-outlet. Tiap tenant (pemilik usaha) mengelola banyak outlet, pegawai, dan sumber dana (laci cash, bank, e-wallet, server pulsa). Sistem mencatat seluruh peristiwa keuangan — transaksi layanan, pindah saldo, ambil & tambah saldo, hutang pelanggan, pengeluaran, penggajian — di atas **ledger mutasi** sebagai sumber kebenaran saldo, lalu menyajikan dashboard aset & profit per outlet/pegawai, cetak struk thermal, dan export Excel yang formatnya mengikuti contoh nyata di `/docs`. Sukses = tidak ada selisih kas, saldo awal→akhir tiap baris selalu bisa direkonstruksi, dan tiap tenant terisolasi penuh.

**Aturan induk seluruh sistem:** setiap rupiah yang bergerak secara fisik wajib punya baris mutasi. Tidak ada uang keluar-masuk tanpa jejak di ledger.

---

## 2. Aktor, Role & Akses

| Role (enum `users.role`) | Cakupan | Akses |
|---|---|---|
| `owner` (ADMIN akun utama) | seluruh tenant | penuh, tidak dibatasi permission; default "user pemindah" saldo |
| `supervisor` | semua cabang (mode pusat) atau 1 cabang (mode per-cabang) | mengikuti checklist Hak Akses Supervisor |
| `admin` (admin outlet) | 1 outlet | kelola transaksi & data outletnya; di manajemen user hanya bisa di-edit |
| `staff` (pegawai/kasir) | 1 outlet | mengikuti checklist Hak Akses Pegawai; bisa diaktif/nonaktifkan |

- Isolasi: **setiap** query wajib difilter `tenant_id` dari klaim JWT — tidak pernah dari body/query param.
- Mode supervisor (`tenants.supervisor_mode`): `central` (1 assignment, `outlet_id NULL`) atau `per_outlet` (1 per outlet). Eksklusif.
- Platform Super-Admin & billing: **out of scope fase ini**, `tenant_id` sudah disiapkan.

---

## 3. Daftar Fitur & Prioritas

| # | Fitur | Prioritas | Pola |
|---|---|---|---|
| F1 | Auth: login, registrasi tenant + owner, sesi | **must** | halaman publik |
| F2 | Dashboard ringkasan + card per cabang | **must** | tenant-wide |
| F3 | Transaksi (pilih outlet → kelola kasir outlet) | **must** | pilih outlet → detail |
| F4 | Pindah saldo (internal & lintas cabang) | **must** | pilih outlet → detail |
| F5 | Ambil & tambah saldo + balancing | **must** | pilih outlet → detail |
| F6 | Sumber dana / saldo awal (master platform + urutan) | **must** | pilih outlet → detail |
| F7 | Pengeluaran toko | **must** | pilih outlet → detail |
| F8 | Manajemen toko & user + metode supervisor | **must** | tenant-wide |
| F9 | Penggajian karyawan | should | tenant-wide |
| F10 | Utang piutang: catat hutang + pelunasan | should | tenant-wide (filter cabang) |
| F11 | Utang piutang: pelanggan | should | tenant-wide |
| F12 | Cetak struk transfer (thermal 80mm) + riwayat | should | tenant-wide |
| F13 | Master bank (rekening struk) | should | tenant-wide |
| F14 | Admin otomatis (aturan range nominal) | should | per outlet |
| F15 | Hak akses pegawai | should | tenant-wide |
| F16 | Hak akses supervisor | should | tenant-wide |
| F17 | Laporan digital + export Excel (3 format) | should | pilih outlet → detail |
| F18 | Kirim ke WA (UI + preview pesan, tanpa integrasi) | should | menempel di F3/F10 |
| F19 | Pengaturan struk (header/footer/logo) | could | per outlet |

**Ditunda (tidak dibangun):** Produk Fisik/Kasir/Stok, Produk Digital. Checklist permission-nya tetap tampil di F15/F16.

---

## 4. User Journey Inti

1. **Onboarding tenant** — daftar (nama usaha, nama owner, username, password) → tenant + owner dibuat → wizard singkat: buat outlet pertama + sumber dana awal (minimal laci cash) → masuk dashboard.
2. **Input transaksi harian** — pilih outlet → lihat ringkasan & saldo platform → tambah transaksi → pilih jenis (form berubah) → admin terisi otomatis bila aturan aktif & nominal masuk range → simpan → ledger mencatat mutasi, saldo akhir & ringkasan ter-update.
3. **Pindah saldo lintas cabang** — pilih outlet → pemindahan lintas cabang → outlet & platform asal/tujuan, nominal, penanggung operasional, admin → satu dokumen, dua sisi mutasi, konsisten di kedua outlet.
4. **Setor/ambil saldo** — tambah/ambil saldo pada satu platform → balancing = total tambah − total ambil pada rentang filter.
5. **Catat pengeluaran** — isi tanggal, nominal, keterangan (sumber dana sudah terisi laci cash) → saldo laci berkurang, baris muncul di buku kas **dan** di tabel transaksi outlet.
6. **Hutang pelanggan** — catat hutang (uang keluar dari laci) → nanti pelanggan bayar → tandai lunas (uang masuk kembali).
7. **Cetak struk** — isi form (auto-fill dari master bank) → preview thermal 80mm → cetak → tersimpan sebagai riwayat, bisa cetak ulang.
8. **Penggajian** — tambah penggajian per pegawai/periode → total = pokok + tunjangan − potongan → set status `paid` (+ centang catat sebagai pengeluaran) → saldo berkurang, ringkasan dibayar vs pending ter-update.
9. **Atur hak akses** — centang permission pegawai/supervisor → simpan → menu & aksi di UI ikut terkunci (dan divalidasi ulang di BE).
10. **Monitoring** — dashboard: filter periode, card per cabang, pilih pegawai / "semua pegawai", toggle tahunan/bulanan, tombol mode transaksi → lompat ke F3 outlet tsb.

---

## 5. Kebutuhan DB (untuk `/db`)

### 5.1 Pola inti: Document → Ledger Entry

```
ledger_documents (induk semua peristiwa saldo)
  ├── ledger_entries (1..n baris mutasi, satu per funding_source terdampak)
  └── detail: transactions | balance_transfers | balance_adjustments
              | debts | debt_payments | expenses | payrolls
```

`doc_type ∈ { transaction, balance_transfer, balance_adjustment, debt, debt_payment, expense, payroll }`
`status ∈ { posted, void }`

### 5.2 Entitas

| Tabel | Isi utama | Catatan |
|---|---|---|
| `tenants` | name, owner_name, supervisor_mode, timezone, status | akar isolasi |
| `users` | tenant_id, outlet_id (nullable), username, password_hash, full_name, first_name, last_name, whatsapp, role, is_active | unique (tenant_id, username); `outlet_id NULL` = lintas outlet |
| `supervisor_assignments` | tenant_id, user_id, outlet_id (nullable) | `outlet_id NULL` = supervisor pusat |
| `outlets` | tenant_id, name, address, is_24h, auto_admin_enabled | |
| `funding_sources` | tenant_id, outlet_id, kind (cash_drawer/bank/ewallet/pulsa_server/other), name, opening_balance, opening_balance_at, sort_order, note | urutan drag → `sort_order`; dipakai semua dropdown platform |
| `funding_source_balances` | funding_source_id (PK), balance, updated_at | cache saldo O(1), di-update dalam transaksi DB yang sama + row lock |
| `ledger_documents` | tenant_id, outlet_id, doc_no, doc_type, occurred_at, created_by, status, void_of_document_id (nullable), note | paging & filter tabel transaksi bertumpu di sini |
| `ledger_entries` | tenant_id, document_id, outlet_id, funding_source_id, delta (BIGINT signed), balance_before, balance_after, occurred_at | index (tenant_id, funding_source_id, occurred_at, id) |
| `transactions` | document_id, tx_type, transfer_kind, source_funding_id, destination_funding_id, amount, admin_in, admin_out, admin_counter, admin_bank, cost_price, sell_price, gross_profit (stored), user_id | `gross_profit` per jenis (§6) |
| `balance_transfers` | document_id, from_outlet_id, to_outlet_id, from_funding_id, to_funding_id, moved_by_user_id, amount, admin_amount, operational_borne_by (sender/receiver/none) | `none` ⇒ `admin_amount = 0` (constraint) |
| `balance_adjustments` | document_id, funding_source_id, kind (deposit/withdrawal), amount, admin_amount | balancing = Σ deposit − Σ withdrawal |
| `expenses` | tenant_id, outlet_id, **document_id (nullable)**, **funding_source_id (nullable)**, **source (manual/debt/payroll)**, expense_date, amount, note, created_by, debt_id, payroll_id | **muara tunggal semua "pengeluaran"** (D16); `source = debt` tidak punya dokumen sendiri |
| `payrolls` | tenant_id, outlet_id, user_id, period_year, period_month, base_salary, allowance, deduction, total_salary (generated), paid_at, status (paid/pending), **record_as_expense**, **funding_source_id (nullable)**, **expense_id (nullable)**, note | |
| `customers` | tenant_id, name, whatsapp, address | |
| `debts` | document_id, tenant_id, outlet_id, customer_id, **funding_source_id**, borrowed_at, amount, description, record_as_expense, expense_id, status (unpaid/paid), paid_at | mutasi keluar saat dicatat |
| `debt_payments` | document_id, debt_id, funding_source_id, amount, paid_at, created_by | mutasi masuk saat lunas (D9) |
| `bank_accounts` | tenant_id, bank_name, account_holder, account_number | master rekening struk (tenant-wide) |
| `receipt_settings` | tenant_id, outlet_id (unique), store_name, address, footer_text, logo_path | logo maks 2 MB |
| `receipts` | tenant_id, outlet_id, sender_*, receiver_*, receipt_date, receipt_time, amount, admin_bank, admin_counter, total, footer_text, created_by | riwayat cetak, bisa cetak ulang |
| `auto_admin_rules` | tenant_id, outlet_id, tx_type (cash_withdrawal/transfer), transfer_kind, amount_from, amount_to, admin_amount, admin_type (in/out), is_active | dikirim sekali ke browser, dievaluasi di klien |
| `role_permissions` | tenant_id, role (staff/supervisor), permission_key, allowed | unique (tenant_id, role, permission_key); katalog key = konstanta aplikasi (§9) |
| `refresh_tokens` | user_id, token_hash, expires_at, revoked_at | |

### 5.3 Aturan wajib DB
- **Semua tabel domain punya `tenant_id`.** Setiap index gabungan **diawali `tenant_id`**.
- Uang = **BIGINT rupiah** (tanpa desimal). Dilarang float/numeric-desimal untuk uang.
- Waktu = `timestamptz`, disimpan UTC, ditampilkan `Asia/Jakarta`.
- **Default sumber dana:** untuk pengeluaran, hutang, dan penggajian, BE memilih `funding_sources` ber-`kind = cash_drawer` dengan `sort_order` terkecil di outlet tsb sebagai default. Bila outlet belum punya laci cash, field wajib diisi manual.
- **Backdating (D17):** `occurred_at` boleh mundur; `balance_before`/`balance_after` mengikuti urutan pencatatan, bukan urutan tanggal. Saldo historis tidak pernah ditulis ulang.
- Index minimal: `ledger_documents (tenant_id, outlet_id, occurred_at DESC, id)`, `(tenant_id, outlet_id, doc_type, occurred_at)`, `(tenant_id, created_by, occurred_at)`, `(tenant_id, outlet_id, status)`; `ledger_entries (tenant_id, funding_source_id, occurred_at, id)`, `(document_id)`; `transactions (document_id)`, `(tenant_id, tx_type)`; `expenses (tenant_id, outlet_id, expense_date)`, `(tenant_id, source)`; `payrolls (tenant_id, outlet_id, period_year, period_month)`; `debts (tenant_id, outlet_id, status)`. Semua FK ber-index.
- FK `ON DELETE RESTRICT` untuk data keuangan (jangan cascade menghapus jejak).
- Unik: `outlets (tenant_id, name)`, `funding_sources (tenant_id, outlet_id, name)`, `ledger_documents (tenant_id, doc_no)`, `payrolls (tenant_id, user_id, period_year, period_month)`.
- Constraint: `amount >= 0`; `balance_after = balance_before + delta`; `operational_borne_by = 'none' ⇒ admin_amount = 0`; `auto_admin_rules.amount_to >= amount_from`; `expenses.source = 'debt' ⇒ document_id IS NULL`.
- **Seeder** (`db/seed/`) wajib menyiapkan 1 tenant demo + 2 outlet + owner/supervisor/admin/staff + sumber dana lengkap (laci cash, BRI, Mandiri, BCA, QRIS, radar pulsa, Digipos) + transaksi lintas jenis & lintas bulan + pengeluaran, hutang (lunas & belum), penggajian (paid & pending), pindah saldo internal & lintas cabang — agar QA bisa menguji dashboard, filter, paging, balancing, dan export tanpa input manual.

---

## 6. Rumus Terhitung (acuan BE — jangan dihitung ulang beda-beda di FE)

Per transaksi layanan:
| Jenis (`tx_type`) | `gross_profit` | Arah kas |
|---|---|---|
| `cash_withdrawal` (tarik tunai) | admin_in + admin_out | laci − nominal, bank + nominal |
| `transfer` | admin_counter | sumber − nominal, tujuan + nominal |
| `transfer_service` (jasa transfer) | admin_amount | terima dana + admin |
| `pulsa` (mode pulsa) | sell_price − cost_price | sesuai sumber/tujuan |
| `agent_fee` (fee agen) | amount | terima dana + nominal |
| `digital_payment` | sell_price − cost_price | sesuai sumber/tujuan |
| `operational` | 0 | rekening operasional − nominal |

Agregat periode (per outlet / per pegawai / gabungan):
- **Omset** = Σ `amount` transaksi layanan (throughput).
- **Profit kotor** = Σ `gross_profit`.
- **Pot bank + ops** = Σ `admin_bank` + Σ `admin_amount` pindah saldo yang dibebankan ke outlet ybs.
- **Profit** = profit kotor − pot bank+ops.
- **Pengeluaran** = Σ `expenses.amount` — **hanya dari tabel `expenses`** (D16). Hutang & penggajian masuk lewat baris `expenses`, tidak pernah dijumlahkan terpisah.
- **Profit bersih** = profit − pengeluaran.
- **Aset cash** = Σ saldo funding_sources `kind = cash_drawer`. **Aset saldo** = Σ saldo kind lainnya. **Total aset** = keduanya.
- **Balancing** = Σ deposit − Σ withdrawal pada rentang filter.
- **Total Admin (kolom export digital)** = admin_in + admin_out − admin_bank.
- **Total gaji** = base_salary + allowance − deduction.
- **Profit kantor** (ringkasan gabungan dashboard) = Σ profit seluruh outlet pada periode terpilih.
- **Total transaksi** = COUNT dokumen bertipe `transaction` berstatus `posted` pada periode & cakupan terpilih.

Catatan: pengeluaran mengurangi **aset cash** (neraca) sekaligus **profit bersih** (laba rugi). Dua dimensi berbeda — bukan penghitungan ganda.

Semua agregat dihitung lewat **satu query agregasi ber-`GROUP BY`**, bukan loop per outlet/pegawai. Dokumen `void` selalu dikecualikan dari agregat.

---

## 7. Kebutuhan BE (untuk `/be`)

Prefix `/api/v1`. Semua endpoint kecuali auth wajib JWT + middleware tenant + pengecekan permission.

| Domain | Endpoint |
|---|---|
| Auth | `POST /auth/register` (tenant+owner), `POST /auth/login`, `POST /auth/refresh`, `POST /auth/logout`, `GET /me` |
| Outlets | `GET/POST /outlets`, `GET/PUT/DELETE /outlets/{id}`, `PATCH /outlets/{id}/24h`, `PATCH /outlets/{id}/auto-admin` |
| Users | `GET /outlets/{id}/users`, `POST /users`, `PUT /users/{id}`, `PATCH /users/{id}/status` |
| Supervisor | `GET/PUT /settings/supervisor-mode`, `POST/DELETE /supervisors` |
| Funding sources | `GET/POST /outlets/{id}/funding-sources`, `PUT/DELETE /funding-sources/{id}`, `PATCH /outlets/{id}/funding-sources/reorder`, `GET /outlets/{id}/balances` |
| Transaksi | `GET /outlets/{id}/transactions` (filter jenis/platform/pegawai/tanggal + paging), `GET /outlets/{id}/transactions/summary`, `POST /transactions`, `PUT /transactions/{id}`, `DELETE /transactions/{id}` (void + reversal) |
| Pindah saldo | `GET /outlets/{id}/balance-transfers` (+ total), `POST /balance-transfers` (internal & lintas cabang), `DELETE /balance-transfers/{id}` |
| Ambil/tambah saldo | `GET /outlets/{id}/balance-adjustments` (+ total tambah/ambil/balancing), `POST /balance-adjustments`, `DELETE /balance-adjustments/{id}` |
| Pengeluaran | `GET /outlets/{id}/expenses` (+ total, filter bulan/tahun), `POST /expenses` (**butuh `funding_source_id`**, default laci cash), `PUT/DELETE /expenses/{id}` |
| Penggajian | `GET /payrolls/summary`, `GET /payrolls`, `POST/PUT/DELETE /payrolls/{id}`, `PATCH /payrolls/{id}/status` (**paid + `record_as_expense` ⇒ buat expense + mutasi**) |
| Pelanggan | `GET/POST /customers`, `PUT/DELETE /customers/{id}` |
| Hutang | `GET /debts` (filter outlet+status, + total), `POST /debts` (**butuh `funding_source_id`**), `POST /debts/{id}/payment` (**lunas ⇒ mutasi masuk + void expense turunan**), `DELETE /debts/{id}` |
| Master bank | `GET/POST /bank-accounts`, `PUT/DELETE /bank-accounts/{id}` |
| Struk | `GET/PUT /outlets/{id}/receipt-settings`, `POST /outlets/{id}/receipt-settings/logo`, `POST /receipts`, `GET /receipts`, `GET /receipts/{id}` |
| Admin otomatis | `GET /outlets/{id}/auto-admin-rules`, `POST/PUT/DELETE /auto-admin-rules/{id}` |
| Hak akses | `GET/PUT /permissions/{role}` (`staff` \| `supervisor`) |
| Dashboard | `GET /dashboard/summary`, `GET /dashboard/outlets` (param `user_id`/`all`, `granularity=yearly\|monthly`) |
| Laporan/Export | `GET /outlets/{id}/reports/transactions.xlsx`, `.../digital.xlsx`, `.../cashflow.xlsx`, `GET /outlets/{id}/reports/whatsapp` |

Aturan BE:
- Semua penulisan saldo dalam **satu transaksi DB**, dengan `SELECT ... FOR UPDATE` pada `funding_source_balances`, kunci diambil urut `funding_source_id` menaik (mencegah deadlock pada pindah saldo lintas cabang).
- **Hapus = void + mutasi pembalik**, bukan DELETE fisik.
- Validasi permission di server, tidak cukup di UI.
- Export pakai `excelize`; **baca file `.xlsx` contoh di `/docs`** sebelum implementasi agar kolom & layout persis.
- Nomor dokumen (`doc_no`) di-generate server, unik per tenant.
- Endpoint yang membuat pengeluaran/hutang/gaji wajib mengembalikan saldo terbaru platform terdampak agar FE tidak perlu refetch.

---

## 8. Kebutuhan FE (untuk `/fe`)

Next.js App Router + TS. Tema: blend **modern-gradient (fondasi) + glassmorphism (card/panel) + neumorphism (kontrol, selektif) + fintech-style (angka/KPI)**. Dark mode default, responsif desktop + mobile. Teks UI Bahasa Indonesia.

**Halaman**
- Publik: `/login`, `/register` (+ wizard outlet & sumber dana pertama).
- Shell aplikasi (sidebar + outlet switcher + profil):
  - `/app/dashboard` — filter periode, KPI gabungan, card per cabang (dropdown pegawai + "semua pegawai", toggle tahunan/bulanan, tombol mode transaksi).
  - `/app/transaksi` → `/app/transaksi/{outletId}` — ringkasan, saldo per platform, toolbar (page size, export Excel, kirim WA, export struk, export cashflow), filter (jenis, platform, pegawai, tanggal), tabel + paging, popup tambah/edit transaksi dinamis. **Dropdown jenis kini mencakup pengeluaran & gaji** (D8/D15) agar setiap penurunan saldo punya baris penjelas.
  - `/app/pindah-saldo` → `/app/pindah-saldo/{outletId}` — filter tanggal, total akumulasi, tabel, popup internal & lintas cabang (field operasional = penanggung biaya; pilih "tidak ada" ⇒ field admin terkunci 0).
  - `/app/ambil-saldo` → `/app/ambil-saldo/{outletId}` — total tambah/ambil/balancing, tabel, popup ambil & tambah.
  - `/app/sumber-dana` → `/app/sumber-dana/{outletId}` — card per platform, popup tambah master, atur urutan (drag), filter cari.
  - `/app/pengeluaran` → `/app/pengeluaran/{outletId}` — filter bulan/tahun, total, tabel, popup tambah (**sumber dana pra-terisi laci cash**, tetap bisa diganti).
  - `/app/penggajian` — 4 KPI ringkasan, filter bulan/tahun/outlet, tabel per outlet, popup tambah/edit (**checkbox catat sebagai pengeluaran + sumber dana**).
  - `/app/piutang` — filter cabang + status, total hutang, popup +hutang baru (**sumber dana pra-terisi laci cash**), tabel (kolom saldo bank bersarang: rekening / saldo awal / saldo akhir), aksi **tandai lunas** (pilih sumber dana penerimaan) & tagih via WA.
  - `/app/pelanggan` — tabel + popup tambah/edit.
  - `/app/struk/cetak` — form + preview struk thermal 80mm + riwayat cetak (cetak ulang).
  - `/app/struk/master-bank` — tabel + popup + filter cari.
  - `/app/struk/pengaturan` — form nama toko, alamat, footer, upload logo (maks 2 MB).
  - `/app/pengaturan/user` → `/app/pengaturan/user/{outletId}` — metode supervisor, tabel outlet (switch 24 jam), detail user per outlet.
  - `/app/pengaturan/admin-otomatis` — pilih outlet, switch aktif, form aturan, 2 tabel (tarik tunai & transfer).
  - `/app/pengaturan/akses` & `/app/pengaturan/akses-supervisor` — checklist permission per grup/section + simpan.
  - `/app/laporan` → `/app/laporan/{outletId}` — filter pegawai/bank/tanggal+jam awal-akhir, export Excel.

**Komponen bersama**
`OutletPickerGrid`, `OutletSwitcher`, `KpiTile`, `DataTable` (page size 10/15/25/50, paging, scroll horizontal di mobile), `FilterBar`, `Modal`, `DynamicTransactionForm` (field berubah per jenis + auto-admin di klien), `FundingSourceSelect` (dengan default laci cash), `MoneyInput`/`MoneyText` (Rupiah, tabular numerals), `StatusPill`, `ProfitDelta` (hijau/merah), `PermissionGate`, `DateRangeFilter`, `ExportMenu`, `WhatsAppPreviewModal`, `ThermalReceiptPreview` (80mm), `SortableList` (drag urutan sumber dana), `EmptyState`.

Aturan FE:
- Satu file design token (palette, radius, blur, shadow) dipakai lintas halaman; jaga kontras teks di atas gradient.
- Aturan admin otomatis di-fetch sekali per outlet lalu dievaluasi di browser (instan, tanpa request per ketikan).
- Angka & rumus ambil dari respons BE — jangan hitung ulang di FE (kecuali auto-admin & total gaji di form).
- Tabel padat: scroll horizontal / kartu adaptif di mobile.
- Setiap form yang memotong saldo menampilkan saldo platform terpilih saat ini, agar pegawai sadar dampaknya sebelum menyimpan.

---

## 9. Katalog Permission (key konstan, dipakai BE & FE)

**Pegawai (`staff`)** — dashboard: `filter_date`, `filter_total_tx`, `view_omset`, `view_bank_fee`, `view_profit`, `view_chart_detail` · transaksi: `view_total_asset`, `view_profit`, `delete`, `edit`, `export_excel`, `wa_total_profit` · pindah saldo: `create`, `delete` · ambil & tambah saldo: `withdraw_create`, `deposit_create`, `withdraw_delete` · saldo awal: `create`, `edit`, `delete` · kasir/produk fisik *(ditunda)*: `view_cost`, `edit_tx`, `delete_tx` · data produk *(ditunda)*: `create`, `edit`, `stock_out`, `stock_in`.

**Supervisor (`supervisor`)** — Menu Utama: dashboard (`view_asset_cash`, `view_gross_profit`, `view_net_profit`, `report_yearly`, `view_balance`, `view_bank_ops_fee`, `view_total_tx`, `report_monthly`, `view_total_asset`, `view_expense`, `view_omset`, `view_all_outlets`), transaksi (`create`, `export`, `wa_report`, `delete`, `view_profit`, `edit`, `view_total_asset`), kasir (`access`) · Kelola Data: pindah saldo (`create`, `delete`, `cross_outlet`), ambil & tambah saldo (`withdraw`, `deposit`, `delete`), saldo awal (`create`, `edit`) · Operasional: pengeluaran (`create`, `edit`, `delete`) · Produk Fisik *(ditunda, tetap tampil)*: data produk (`create`, `view_cost`, `edit`, `stock_opname`, `delete`, `export`), master kategori, rekap transaksi, data transaksi fisik, riwayat stok · Utang Piutang: pelanggan (`create`, `edit`, `delete`), catatan hutang (`create`, `update_status`, `wa_reminder`).

Permission `staff` juga berlaku untuk `admin` outlet. Role `owner` melewati semua pengecekan.

---

## 10. Risiko Teknis & Mitigasi

| Risiko | Dampak | Mitigasi |
|---|---|---|
| Race condition saldo (2 kasir bersamaan) | saldo & saldo_awal/akhir salah | 1 transaksi DB + `FOR UPDATE`, urut id menaik |
| Hard delete merusak rantai saldo | selisih kas, audit gagal | void + mutasi pembalik |
| **Potongan ganda** (hutang/gaji lewat 2 jalur) | pengeluaran & saldo dihitung 2× | `expenses` sebagai muara tunggal (D16); `source = debt` tanpa dokumen sendiri |
| **Hutang lunas tanpa mutasi masuk** | saldo kurang permanen | dokumen `debt_payment` wajib saat pelunasan (D9) |
| N+1 pada dashboard (outlet × pegawai) | dashboard lambat | agregasi tunggal `GROUP BY` + index diawali `tenant_id` |
| N+1 pada tabel transaksi | list lambat | JOIN eksplisit + batch fetch mutasi untuk satu halaman |
| Kebocoran data lintas tenant | fatal | `tenant_id` dari JWT saja, wajib di setiap WHERE, uji QA khusus lintas tenant |
| Uang pakai float | selisih pembulatan | BIGINT rupiah |
| Format export meleset dari contoh | laporan ditolak user | BE/FE **wajib** membuka `docs/*.xlsx` sebelum implementasi |
| Backdating terlihat seperti bug | QA salah lapor | perilaku D17 didokumentasikan; QA menguji total saldo, bukan urutan kolom |
| Tabel padat di mobile | tidak terbaca | scroll horizontal / kartu adaptif |
| Kontras rendah akibat blend glass+neumorphism | aksesibilitas turun | token kontras terkunci, neumorphism hanya untuk kontrol |

---

## 11. Urutan Kerja (milestone)

| M | Isi | Fitur |
|---|---|---|
| M1 | Fondasi: tenant, auth, outlet, user, supervisor, permission, sumber dana, inti ledger | F1, F6, F8, F15, F16 |
| M2 | Uang bergerak: transaksi, pindah saldo, ambil/tambah saldo, dashboard | F3, F4, F5, F2 |
| M3 | Operasional: pengeluaran, penggajian, pelanggan, hutang + pelunasan | F7, F9, F10, F11 |
| M4 | Keluaran: export 3 format, laporan digital, struk + master bank + pengaturan struk, WA preview | F17, F12, F13, F19, F18 |
| M5 | Penghalus: admin otomatis, polish tema & responsif | F14 |

DB mengeluarkan **seluruh** skema sekaligus (satu fase, target nol revisi). BE & FE mengikuti urutan M1→M5.

---

## 12. Asumsi — Status

Seluruh pertanyaan terbuka v1 sudah tertutup.

| Kode | Isi | Status |
|---|---|---|
| A1 | Login + registrasi tenant mandiri masuk fase ini; billing & panel super-admin tidak | diputuskan (D3) |
| A2 | "Operasional" pindah saldo = penanggung biaya; `none` ⇒ admin 0 | **diputuskan PM atas mandat user** (D7) |
| A3 | Pengeluaran **memotong saldo** platform, default laci cash | **dibalik dari v1 atas mandat user** (D8) |
| A4 | Hutang: mutasi keluar saat dicatat, **mutasi masuk saat lunas** | **diputuskan PM atas mandat user** (D9) |
| A5 | "Jasa transfer" masuk dropdown jenis | diputuskan (D10) |
| A6 | Kolom "status" = `posted` / `void` | diputuskan (D5) |
| A7 | Prefix URL `/app/...` | diputuskan (D11) |
| A8 | Hak akses & master bank per tenant; admin otomatis & pengaturan struk per outlet | diputuskan (D12) |
| A9 | Timezone tampilan `Asia/Jakarta` | diputuskan (D13) |
| A10 | Riwayat struk di halaman `/app/struk/cetak` | diputuskan |
| A11 | Penggajian `paid` + checkbox ⇒ pengeluaran + mutasi keluar | **baru** (D15) |
| A12 | Backdating boleh; rantai saldo ikut urutan pencatatan | **baru** (D17) |
