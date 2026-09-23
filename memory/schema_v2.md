# Skema Database Ledgerin (v2) — acuan BE & QA

PostgreSQL 16. Semua nominal `BIGINT` rupiah. Semua waktu `TIMESTAMPTZ` (UTC, tampil `Asia/Jakarta`).
File struktur: `db/script/1..23`. File seeder: `db/seed/` (urut 1,2,3,6..10,12..24).
**Sudah diuji jalan penuh di PostgreSQL 16 dari database kosong**, termasuk verifikasi integritas saldo.

---

## 1. Kontrak penting (jangan ditebak ulang oleh BE)

### 1.1 Arah mutasi
`source_funding_id` = platform yang **berkurang**. `destination_funding_id` = platform yang **bertambah**.

| `tx_type` | delta source | delta destination |
|---|---|---|
| `cash_withdrawal` | −amount + admin_out | +amount + admin_in − admin_bank |
| `transfer` | −amount − admin_bank | +amount + admin_counter |
| `transfer_service` | (tidak ada) | +admin_counter |
| `pulsa` | −cost_price | +sell_price |
| `agent_fee` | (tidak ada) | +amount |
| `digital_payment` | −cost_price | +sell_price |
| `operational` | −amount | (tidak ada) |

| Dokumen lain | delta |
|---|---|
| `opening_balance` | +`funding_sources.opening_balance` |
| `balance_transfer` | from: −(amount + admin bila `borne_by='sender'`) · to: +(amount − admin bila `borne_by='receiver'`) |
| `balance_adjustment` | deposit +amount · withdrawal −(amount + admin_amount) |
| `debt` | −amount |
| `debt_payment` | +amount |
| `expense` (source `manual`) | −amount |
| `payroll` | −total_salary |

### 1.2 Aturan operasional
- Satu transaksi DB untuk: dokumen + entries + update `funding_source_balances`; kunci `FOR UPDATE` urut `funding_source_id` menaik.
- Hapus = `status='void'` + dokumen pembalik (`void_of_document_id`), bukan `DELETE`.
- Edit = void dokumen lama + dokumen baru (`replaces_document_id`).
- Agregat selalu mengecualikan `status='void'`.
- **Pengeluaran hanya dari tabel `expenses`.** Jangan pernah menjumlahkan `debts` atau `payrolls` langsung ke total pengeluaran (D16) — keduanya sudah masuk lewat baris `expenses`.
- Backdating: `occurred_at` boleh mundur; `balance_before/after` mengikuti urutan pencatatan (D17). Baris bertanggal mundur bisa tampak tidak berurutan — **bukan bug**.

---

## 2. Tabel

Notasi: `PK` primary key · `FK*` composite FK `(tenant_id, kolom)` → parent `(tenant_id, id)` · `?` nullable.

| # | Tabel | Kolom |
|---|---|---|
| 1 | `tenants` | `id` PK · `name` · `owner_name` · `supervisor_mode` (`central`\|`per_outlet`) · `timezone` · `status` (`active`\|`suspended`) · `created_at` · `updated_at` |
| 2 | `outlets` | `id` PK · `tenant_id` FK · `name` · `address?` · `is_24h` · `auto_admin_enabled` · `deleted_at?` · audit |
| 3 | `users` | `id` PK · `tenant_id` FK · `outlet_id?` FK* · `email` · `username` · `password_hash` · `full_name` · `first_name?` · `last_name?` · `whatsapp?` · `role` (`owner`\|`supervisor`\|`admin`\|`staff`) · `is_active` · `deleted_at?` · audit |
| 4 | `refresh_tokens` | `id` PK · `user_id` FK · `token_hash` UQ · `expires_at` · `revoked_at?` |
| 5 | `password_reset_tokens` | `id` PK · `user_id` FK · `token_hash` UQ · `expires_at` · `used_at?` |
| 6 | `supervisor_assignments` | `id` PK · `tenant_id` FK · `user_id` FK* · `outlet_id?` FK* (NULL = pusat) |
| 7 | `role_permissions` | `id` PK · `tenant_id` FK · `role` (`staff`\|`supervisor`) · `permission_key` · `allowed` |
| 8 | `funding_sources` | `id` PK · `tenant_id` FK · `outlet_id` FK* · `kind` (`cash_drawer`\|`bank`\|`ewallet`\|`pulsa_server`\|`other`) · `name` · `opening_balance` · `opening_balance_at?` · `sort_order` · `note?` · `deleted_at?` · audit |
| 9 | `funding_source_balances` | `funding_source_id` PK · `tenant_id` · `outlet_id` · `balance` · `updated_at` |
| 10 | `ledger_documents` | `id` PK · `tenant_id` FK · `outlet_id` FK* · `counterpart_outlet_id?` FK* · `doc_no` (UQ per tenant) · `doc_type` · `status` (`posted`\|`void`) · `occurred_at` · `created_by?` FK* · `void_of_document_id?` · `replaces_document_id?` · `voided_at?` · `voided_by?` · `note?` |
| 11 | `ledger_entries` | `id` PK · `tenant_id` FK · `document_id` FK* · `outlet_id` FK* · `funding_source_id` FK* · `delta` (signed) · `balance_before` · `balance_after` · `occurred_at` |
| 12 | `transactions` | `document_id` PK/FK* · `tenant_id` · `tx_type` · `transfer_kind?` · `source_funding_id?` FK* · `destination_funding_id?` FK* · `amount` · `admin_in` · `admin_out` · `admin_counter` · `admin_bank` · `cost_price` · `sell_price` · `gross_profit` (GENERATED STORED) |
| 13 | `balance_transfers` | `document_id` PK/FK* · `tenant_id` · `from_outlet_id` · `to_outlet_id` · `from_funding_id` · `to_funding_id` · `moved_by_user_id?` · `amount` · `admin_amount` · `operational_borne_by` (`sender`\|`receiver`\|`none`) · `is_cross_outlet` (GENERATED) |
| 14 | `balance_adjustments` | `document_id` PK/FK* · `tenant_id` · `funding_source_id` · `kind` (`deposit`\|`withdrawal`) · `amount` · `admin_amount` |
| 15 | `customers` | `id` PK · `tenant_id` FK · `name` · `whatsapp?` · `address?` · `deleted_at?` · audit |
| 16 | `debts` | `id` PK · `tenant_id` FK · `outlet_id` FK* · `customer_id` FK* · `document_id` UQ FK* · `funding_source_id` FK* · `borrowed_at` · `amount` · `description?` · `record_as_expense` · `status` (`unpaid`\|`paid`) · `paid_at?` · `created_by?` · audit |
| 17 | `debt_payments` | `id` PK · `tenant_id` FK · `debt_id` FK* · `document_id` UQ FK* · `funding_source_id` FK* · `amount` · `paid_at` · `created_by?` |
| 18 | `payrolls` | `id` PK · `tenant_id` FK · `outlet_id` FK* · `user_id` FK* · `period_year` · `period_month` · `base_salary` · `allowance` · `deduction` · `total_salary` (GENERATED) · `status` (`pending`\|`paid`) · `paid_at?` · `record_as_expense` · `funding_source_id?` · `document_id?` UQ · `note?` · `created_by?` · `deleted_at?` · audit |
| 19 | `expenses` | `id` PK · `tenant_id` FK · `outlet_id` FK* · `source` (`manual`\|`debt`\|`payroll`) · `document_id?` UQ · `funding_source_id?` · `debt_id?` · `payroll_id?` · `expense_date` (DATE) · `amount` · `note?` · `status` (`posted`\|`void`) · `voided_at?` · `created_by?` · audit |
| 20 | `bank_accounts` | `id` PK · `tenant_id` FK · `bank_name` · `account_holder` · `account_number` · audit |
| 21 | `receipt_settings` | `id` PK · `tenant_id` FK · `outlet_id` UQ FK* · `store_name?` · `address?` · `footer_text?` · `logo_path?` · audit |
| 22 | `receipts` | `id` PK · `tenant_id` FK · `outlet_id` FK* · `receipt_no` (UQ per tenant) · `sender_bank_name?` · `sender_account_holder?` · `sender_account_number?` · `receiver_*` (NOT NULL) · `transferred_at` · `amount` · `admin_bank` · `admin_counter` · `total_paid` (GENERATED) · `footer_text?` · `document_id?` · `created_by?` |
| 23 | `auto_admin_rules` | `id` PK · `tenant_id` FK · `outlet_id` FK* · `tx_type` (`cash_withdrawal`\|`transfer`) · `transfer_kind?` · `amount_from` · `amount_to` · `admin_amount` · `admin_type` (`in`\|`out`) · `is_active` · audit |

Nilai enum lain: `doc_type` ∈ `opening_balance, transaction, balance_transfer, balance_adjustment, debt, debt_payment, expense, payroll` · `tx_type` ∈ `cash_withdrawal, transfer, transfer_service, pulsa, agent_fee, digital_payment, operational` · `transfer_kind` ∈ `same_bank, interbank, ewallet, bpjs, pdam, va, internet, other`.

---

## 3. Index penting & alasannya

| Index | Dipakai untuk |
|---|---|
| `ledger_documents (tenant_id, outlet_id, occurred_at DESC, id DESC) WHERE posted` | tabel transaksi per outlet — terbukti Index Scan tanpa Sort saat paging |
| `... (tenant_id, outlet_id, doc_type, occurred_at DESC)` | filter dropdown jenis |
| `... (tenant_id, created_by, occurred_at DESC)` | filter pegawai & dashboard per pegawai |
| `... (tenant_id, counterpart_outlet_id, occurred_at DESC) WHERE NOT NULL` | pindah saldo lintas cabang terlihat dari outlet penerima (`outlet_id=$x OR counterpart_outlet_id=$x`) |
| `ledger_entries (tenant_id, funding_source_id, id DESC)` | ambil saldo terakhir per platform |
| `ledger_entries (document_id) INCLUDE (funding_source_id, delta, balance_before, balance_after)` | batch fetch saldo awal→akhir untuk satu halaman tabel — **kunci anti N+1** |
| `transactions (document_id) INCLUDE (tx_type, amount, gross_profit, admin_bank)` | agregasi dashboard tanpa membaca heap |
| `expenses (tenant_id, outlet_id, expense_date DESC) WHERE posted` | buku kas pengeluaran |
| `payrolls (tenant_id, outlet_id, period_year, period_month)` | ringkasan & filter penggajian |
| `debts (tenant_id, outlet_id, status, borrowed_at DESC)` | daftar hutang + filter status |
| `funding_sources (tenant_id, outlet_id, sort_order)` | urutan platform hasil drag, dipakai semua dropdown |

Partial index `WHERE status='posted'` dipakai luas karena hampir semua query hanya melihat dokumen aktif.

---

## 4. Isolasi tenant ditegakkan database

Setiap FK antar tabel domain memakai pasangan `(tenant_id, kolom)` → parent `(tenant_id, id)`. Menunjuk data milik tenant lain **ditolak PostgreSQL**, bukan hanya oleh WHERE di aplikasi. Sudah diuji: percobaan membuat user tenant B yang menunjuk outlet tenant A gagal dengan `foreign_key_violation`.

BE tetap wajib memfilter `tenant_id` dari klaim JWT di setiap query — composite FK melindungi dari data rusak, bukan dari kebocoran pembacaan.

---

## 5. Ringkas isi seeder

**Struktur tabel tidak berubah dari v1** — revisi ini hanya menyentuh `db/seed/`. Yang berubah: volume & realisme data, perbaikan blocker penggajian, dan dekorelasi pemilihan platform.

| isi | jumlah |
|---|---|
| tenant | 2 (yang kedua khusus menguji isolasi) |
| outlet | 4 |
| user | 12 (4 role + 1 nonaktif) |
| sumber dana | 23 |
| dokumen ledger | ~8.900 |
| mutasi (`ledger_entries`) | ~16.400 |
| transaksi | ~8.600 (tenant 1 ~8.400, tenant 2 240) |
| pindah saldo | 12 manual (4 lintas cabang) + 200 top up otomatis |
| ambil/tambah saldo | 15 |
| hutang | 8 (4 lunas) |
| penggajian | 12 (6 dibayar bulan lalu + 6 pending bulan berjalan) |
| pengeluaran | 30 (20 manual + 4 dari hutang + 6 dari gaji) |
| pelanggan | 13 · rekening bank 7 · struk 9 · aturan admin otomatis 11 |

Angka transaksi bergeser sedikit tiap kali seeding karena baris yang jatuh setelah `now()` tidak dibuat.

**Rentang waktu.** Seluruh tanggal relatif terhadap `now()`. Transaksi tersebar 40 hari ke belakang sampai hari seeding, 210 transaksi/hari untuk 3 outlet (70/outlet/hari) di jam 07:00–21:00. Tidak ada dokumen bertanggal masa depan.

**Aturan anti-korelasi (penting, jangan dilanggar saat mengubah seeder).** Outlet dipilih dengan `n % 3`. Maka setiap pembagian lain yang harus merata **wajib memakai pembagi yang koprima terhadap 3**, atau memakai `n / 3` supaya lepas dari pembagian outlet:
- jenis transaksi: `n % 101` (prima) → ketujuh jenis muncul di ketiga outlet dengan porsi sama
- nominal dasar: `n % 23` (prima)
- pilihan bank / server pulsa / e-wallet: `(n / 3) % total`
- pilihan bank pada ambil/tambah saldo: `(n / 3) % total`

Melanggar aturan ini menghasilkan data yang tampak wajar tapi timpang — misalnya seluruh transaksi satu outlet terkunci ke satu bank, atau satu jenis transaksi tidak pernah muncul di outlet tertentu. Keduanya pernah terjadi dan sudah diperbaiki.

**Komposisi jenis transaksi** (porsi dari 101 residu): tarik tunai 30, transfer 30, mode pulsa 15, pembayaran digital 10, jasa transfer 8, fee agen 7, operasional 1. Operasional sengaja dibuat langka karena ia biaya internal toko, bukan layanan pelanggan.

**Keseimbangan saldo.** Server pulsa dan e-wallet hanya berkurang saat dipakai, jadi tiap platform mendapat 20 dokumen top up (`TOP-xxxx`) dari laci cash setiap 2 hari. Nominal top up **dihitung dari drain sebenarnya** (`SUM(cost_price)` transaksi terkait) plus margin 8%, sehingga otomatis menyesuaikan bila volume transaksi diubah.

**Penggajian.** Tanggal bayar = tanggal 5 bulan berjalan pukul 10:00 WIB; bila tanggal itu belum lewat, mundur ke tanggal 5 bulan sebelumnya. Periode gaji = satu bulan sebelum tanggal bayar. Baris `pending` memakai bulan berjalan. Dengan aturan ini periode `paid` tidak akan pernah sama dengan periode `pending` — sudah diuji pada 455 hari berturut-turut (15 bulan), nol bentrok dan nol tanggal bayar di masa depan.

**Verifikasi wajib setelah seeding — semua harus nol:**
```sql
SELECT count(*) FROM funding_source_balances WHERE balance < 0;
SELECT count(*) FROM ledger_entries WHERE balance_after < 0;
SELECT count(*) FROM ledger_entries WHERE balance_after <> balance_before + delta;
```
Ditambah: saldo cache harus sama dengan `SUM(delta)` per sumber dana.

**Profitabilitas.** Data seeder menghasilkan usaha yang wajar untung — pada bulan berjalan: profit kotor ~28,2 jt, pot bank+ops ~4,1 jt, pengeluaran ~21,4 jt (termasuk gaji 18,6 jt), profit bersih **positif ~2,8 jt**.

`password_hash` seeder sudah berisi bcrypt asli; seluruh user demo memakai password `password123`.
