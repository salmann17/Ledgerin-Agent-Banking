# Kontrak API Ledgerin (v7) — acuan FE

Base URL: `http://localhost:8080/api` · Go + chi + pgx · PostgreSQL.
Semua endpoint kecuali `/auth/*` butuh header `Authorization: Bearer <access_token>`.
**Perubahan dari v1:** base path `/api/v1` → **`/api`** (permintaan user). Tidak ada perubahan path relatif, bentuk request, atau bentuk response selain yang dicatat di bagian "Perubahan v2" di bawah.

**Sudah diuji jalan** terhadap database ber-seeder: login, transaksi, void, hutang, pengeluaran, pindah saldo lintas cabang, 3 export, isolasi tenant, dan permission.

---

## 1. Bentuk response

Sukses tunggal: `{"data": {...}}` · Sukses list: `{"data": [...], "meta": {...}, ...total tambahan}`
Error: `{"error": {"code": "...", "message": "pesan Bahasa Indonesia"}}`

`meta` = `{page, per_page, total, total_page}`. Query paging: `?page=1&per_page=15` (per_page hanya menerima 10/15/25/50, selain itu jatuh ke 15).

Kode error: `bad_request` 400 · `unauthorized` 401 · `forbidden` 403 · `not_found` 404 · `conflict` 409 · `unprocessable` 422 · `internal_error` 500.

**Uang selalu integer rupiah** (tanpa desimal). Waktu ISO-8601 dengan offset `+07:00`.

---

## 2. Auth

| Method | Path | Body | Catatan |
|---|---|---|---|
| POST | `/auth/register` | `business_name, owner_name, email, username, password, whatsapp?` | Membuat tenant + owner + katalog permission default. Password min 8 karakter |
| POST | `/auth/login` | `email, password` | **Login pakai email**, bukan username |
| POST | `/auth/refresh` | `refresh_token` | Token lama langsung dicabut (rotasi) |
| POST | `/auth/logout` | `refresh_token` | 204 |
| GET | `/me` | — | Profil + `permissions` (map key→bool) + `accessible_outlet` (array id) + `supervisor_mode` |

Response login/register/refresh: `{access_token, refresh_token, expires_at, user{id, tenant_id, outlet_id, email, username, full_name, role}}`.

`role` ∈ `owner` · `supervisor` · `admin` · `staff`.

**FE:** kunci menu & tombol pakai `permissions` dari `/me`. Owner mendapat semua permission bernilai `true`.

---

## 3. Outlet & pengguna

| Method | Path | Catatan |
|---|---|---|
| GET | `/outlets` | Hanya outlet yang boleh diakses user. Termasuk `total_staff` |
| POST | `/outlets` | owner. `name, address?, is_24h?, auto_admin_enabled?` |
| GET/PUT/DELETE | `/outlets/{outletID}` | DELETE = soft delete |
| PATCH | `/outlets/{outletID}/24h` | `{enabled: bool}` |
| PATCH | `/outlets/{outletID}/auto-admin` | `{enabled: bool}` |
| GET | `/outlets/{outletID}/users` | Untuk tabel detail user & dropdown pegawai |
| GET | `/users` | owner. Semua user tenant |
| POST | `/users` | owner. `outlet_id?, email, username, password, full_name, first_name?, last_name?, whatsapp?, role` |
| PUT | `/users/{userID}` | owner. Semua field opsional. Akun owner tidak bisa diubah lewat sini |
| PATCH | `/users/{userID}/status` | owner. `{enabled: bool}` — **hanya berlaku untuk role `staff`** |

**Supervisor** (semua owner-only): `GET /settings/supervisor` → `{supervisor_mode, assignments[]}` · `PUT /settings/supervisor-mode` `{supervisor_mode}` (mengganti mode **menghapus semua assignment**) · `POST /supervisors` `{user_id, outlet_id?}` · `DELETE /supervisors/{assignmentID}`.

Mode `central` → `outlet_id` harus kosong. Mode `per_outlet` → `outlet_id` wajib.

---

## 4. Sumber dana

| Method | Path | Catatan |
|---|---|---|
| GET | `/outlets/{outletID}/funding-sources?search=` | Urut `sort_order`. Termasuk `balance` berjalan |
| POST | `/outlets/{outletID}/funding-sources` | `kind, name, balance, set_as_opening, note?, opening_balance_at?` — saldo awal > 0 otomatis membuat dokumen ledger `opening_balance` |
| PUT | `/funding-sources/{fundingID}` | `name?, kind?, note?` |
| DELETE | `/funding-sources/{fundingID}` | Ditolak 422 bila saldo ≠ 0 |
| PATCH | `/outlets/{outletID}/funding-sources/reorder` | `{ordered_ids: [id,...]}` — hasil drag |
| GET | `/outlets/{outletID}/balances` | `{funding_sources[], asset_cash, asset_balance, total_asset}` |

`kind` ∈ `cash_drawer` · `bank` · `ewallet` · `pulsa_server` · `other`.

---

## 5. Transaksi

**`GET /outlets/{outletID}/transactions`** — filter: `kind`, `funding_source_id`, `user_id`, `date_from`, `date_to`, `page`, `per_page`.

`kind` menerima jenis transaksi (`cash_withdrawal`, `transfer`, `transfer_service`, `pulsa`, `agent_fee`, `digital_payment`, `operational`) **maupun** jenis dokumen lain yang ikut muncul di tabel: `balance_transfer`, `balance_adjustment`, `debt`, `debt_payment`, `expense`, `payroll`.

Tiap baris: `id, doc_no, doc_type, kind, status, occurred_at, outlet_id, created_by_name, transfer_kind, source_name, destination_name, amount, admin_in, admin_out, admin_counter, admin_bank, cost_price, sell_price, gross_profit, cash_direction, note, entries[]`.

`entries[]` = `{funding_source_id, funding_name, delta, balance_before, balance_after}` → inilah kolom **saldo awal → saldo akhir** per platform terdampak. `cash_direction` = `out`/`in` untuk kolom "Tipe" (Keluar/Masuk).

Pindah saldo lintas cabang muncul di **kedua** outlet.

**`GET /outlets/{outletID}/transactions/summary`** — filter `user_id, date_from, date_to`. Mengembalikan `transfer, cash_withdrawal, omset, admin_bank, operational, bank_ops_fee, gross_profit, profit, total_transaction, asset_cash, asset_balance, total_asset` untuk ringkasan atas halaman.

**`POST /transactions`** — `outlet_id, tx_type, transfer_kind?, source_funding_id?, destination_funding_id?, amount, admin_in, admin_out, admin_counter, admin_bank, cost_price, sell_price, note?, occurred_at?`

Field wajib per jenis:
| `tx_type` | Wajib |
|---|---|
| `cash_withdrawal` | source (laci), destination (bank), `amount` |
| `transfer` | source, destination, `amount`, `transfer_kind` |
| `transfer_service` | destination, `admin_counter` |
| `pulsa` / `digital_payment` | source, destination, `cost_price`, `sell_price` |
| `agent_fee` | destination, `amount` |
| `operational` | source, `amount` |

`transfer_kind` ∈ `same_bank, interbank, ewallet, bpjs, pdam, va, internet, other`.

**`PUT /transactions/{documentID}`** — edit = dokumen lama di-void + dokumen baru dibuat. Response berisi dokumen **baru** (id berubah).
**`DELETE /transactions/{documentID}`** — 204. Void + mutasi pembalik; saldo kembali persis.

---

## 6. Pindah saldo, ambil & tambah saldo

| Method | Path | Catatan |
|---|---|---|
| GET | `/outlets/{outletID}/balance-transfers` | filter `date_from,date_to`. Extra: `total_amount` |
| POST | `/balance-transfers` | `from_outlet_id, to_outlet_id, from_funding_id, to_funding_id, moved_by_user_id?, amount, admin_amount, operational_borne_by, note?, occurred_at?` |
| DELETE | `/balance-transfers/{documentID}` | 204 |
| GET | `/outlets/{outletID}/balance-adjustments` | Extra: `total_deposit, total_withdrawal, balancing` |
| POST | `/balance-adjustments` | `outlet_id, funding_source_id, kind, amount, admin_amount, note?, occurred_at?` |
| DELETE | `/balance-adjustments/{documentID}` | 204 |

`operational_borne_by` ∈ `sender` (pengirim) · `receiver` (penerima) · `none` (tidak ada).
**Aturan:** memilih `none` mewajibkan `admin_amount = 0` — FE harus mengunci field admin ke 0 saat "tidak ada" dipilih.
Lintas cabang (`to_outlet_id ≠ from_outlet_id`) butuh permission `balance_transfer.cross_outlet`.

`kind` adjustment ∈ `deposit` (tambah saldo, admin wajib 0) · `withdrawal` (ambil saldo, boleh ber-admin).

---

## 7. Pengeluaran, penggajian, pelanggan, hutang

| Method | Path | Catatan |
|---|---|---|
| GET | `/outlets/{outletID}/expenses?month=&year=` | Extra: `total_amount` |
| POST | `/expenses` | `outlet_id, funding_source_id?, expense_date, amount, note?` — **`funding_source_id` boleh dikosongkan, server memakai laci cash outlet** |
| PUT/DELETE | `/expenses/{expenseID}` | Hanya `source = manual`. Yang berasal dari hutang/gaji ditolak 422 |
| GET | `/payrolls/summary?year=&month=` | `total_month, total_year, paid_count, pending_count` |
| GET | `/payrolls?year=&month=&outlet_id=` | Extra: `total_salary` |
| POST/PUT | `/payrolls`, `/payrolls/{payrollID}` | `outlet_id, user_id, period_year, period_month, base_salary, allowance, deduction, record_as_expense, note?`. Sudah `paid` harus dikembalikan ke pending dulu sebelum diubah |
| PATCH | `/payrolls/{payrollID}/status` | `{status, funding_source_id?, paid_at?}` — `paid` + `record_as_expense` ⇒ **memotong saldo** & membuat baris pengeluaran; `pending` membatalkannya |
| DELETE | `/payrolls/{payrollID}` | 204 |
| GET/POST | `/customers` | `?search=`. Body: `name, whatsapp?, address?` |
| PUT/DELETE | `/customers/{customerID}` | Hapus ditolak bila masih ada hutang belum lunas |
| GET | `/debts?status=&outlet_id=` | Extra: `total_unpaid`. Tiap baris punya `entries[]` → kolom rekening/saldo awal/saldo akhir |
| POST | `/debts` | `outlet_id, customer_id, funding_source_id?, borrowed_at, amount, description?, record_as_expense` — **uang keluar dari sumber dana saat dicatat** |
| POST | `/debts/{debtID}/payment` | `{funding_source_id?, paid_at?}` — **uang masuk kembali**; pengeluaran turunannya otomatis dibatalkan |
| DELETE | `/debts/{debtID}` | Hutang lunas tidak bisa dihapus |

`total_salary` dihitung server = `base_salary + allowance − deduction`; FE boleh menghitung di form untuk pratinjau.

---

## 8. Struk & master bank

| Method | Path | Catatan |
|---|---|---|
| GET/PUT | `/outlets/{outletID}/receipt-settings` | `store_name, address, footer_text` (fallback ke nama & alamat outlet) |
| POST | `/outlets/{outletID}/receipt-settings/logo` | multipart, field `logo`, maks **2 MB**, png/jpg/webp. Response `{logo_path}` |
| GET | `/uploads/{logo_path}` | Menyajikan berkas logo |
| GET/POST | `/receipts` | Body: `outlet_id, sender_*?, receiver_bank_name, receiver_account_holder, receiver_account_number, transferred_at, amount, admin_bank, admin_counter, footer_text?` |
| GET | `/receipts/{receiptID}` | `{receipt, settings}` — untuk pratinjau & cetak ulang thermal 80mm |
| GET/POST | `/bank-accounts?search=` | `bank_name, account_holder, account_number` |
| PUT/DELETE | `/bank-accounts/{accountID}` | |

`total_paid` dihitung server = `amount + admin_bank + admin_counter`. Nomor struk `STR-000001` di-generate server.

---

## 9. Admin otomatis & hak akses

| Method | Path | Catatan |
|---|---|---|
| GET | `/outlets/{outletID}/auto-admin-rules` | `{auto_admin_enabled, rules[]}` |
| POST/PUT/DELETE | `/auto-admin-rules`, `/auto-admin-rules/{ruleID}` | owner. `outlet_id, tx_type, transfer_kind?, amount_from, amount_to, admin_amount, admin_type, is_active` |
| GET/PUT | `/permissions/{role}` | owner. `role` = `staff` \| `supervisor`. PUT body `{permissions: {key: bool}}` |

`GET /permissions/{role}` mengembalikan katalog lengkap `{key, group, label, allowed}` — **FE membangun checklist langsung dari sini**, jangan hardcode daftarnya.

**Admin otomatis dievaluasi di browser** (dokumentasi menuntut instan tanpa loading): fetch `rules` sekali per outlet, lalu saat nominal diketik cari aturan aktif yang `amount_from ≤ nominal ≤ amount_to` dengan `tx_type` (dan `transfer_kind`) yang cocok, isi field admin sesuai `admin_type` (`in` → admin dalam, `out` → admin luar).

---

## 10. Dashboard & laporan

**`GET /dashboard/summary?year=&month=&date=`** → `{period_from, period_to, outlet_count, summary{...}}`
**`GET /dashboard/outlets?year=&month=&date=&user_id=`** → `{period_from, period_to, outlets:[{metrics{...}, staff[]}]}`

`metrics` = `outlet_id, outlet_name, total_transaction, omset, gross_profit, bank_ops_fee, profit, expense, net_profit, asset_cash, asset_balance, total_asset`.

Periode: `date` (satu hari) > `month` (1-12) > default satu tahun penuh. `user_id` kosong = "semua pegawai". `staff[]` mengisi dropdown pegawai pada card cabang.

**Export** (`Content-Type` xlsx, langsung unduh) — parameter `date_from`, `date_to`, `user_id?`, `funding_source_id?`:
- `GET /outlets/{outletID}/reports/transactions.xlsx` — Laporan Transaksi Harian
- `GET /outlets/{outletID}/reports/digital.xlsx` — Laporan Transaksi Digital
- `GET /outlets/{outletID}/reports/cashflow.xlsx` — Laporan Cashflow
- `GET /outlets/{outletID}/reports/whatsapp` — JSON `{message, outlet_name, period_from, period_to}`; FE menampilkan pratinjau lalu membuka `wa.me` (integrasi nyata ditunda)

Format ketiga file mengikuti contoh `.xlsx` di `/docs` dan sudah diverifikasi kolom demi kolom.

---

## 11. Rumus — jangan dihitung ulang di FE

Semua agregat (omset, profit kotor, pot bank+ops, profit, profit bersih, aset, balancing) datang dari server. FE hanya menghitung sendiri **admin otomatis** dan **pratinjau total gaji** di form.

Catatan penting untuk tampilan: pengeluaran mengurangi **aset cash** sekaligus **profit bersih** — itu dua dimensi berbeda, bukan penghitungan ganda.



---

## Perubahan v3 (hasil revisi QA ronde 2)

### 1. Field agregat ditutup sesuai permission pemanggil

`GET /dashboard/summary`, `GET /dashboard/outlets`, `GET /outlets/{id}/transactions/summary`, dan `gross_profit` tiap baris `GET /outlets/{id}/transactions` kini menghormati permission.

Field yang izinnya dicabut **dinolkan**, bukan dihapus — bentuk respons tetap sama persis. FE tetap menyembunyikan kartunya lewat `can()` seperti sekarang; nilai nol tidak boleh dirender sebagai data.

| field | kunci yang membuka |
|---|---|
| `omset` | `dashboard.view_omset` |
| `gross_profit` | `dashboard.view_profit` · `dashboard.view_gross_profit` |
| `bank_ops_fee` | `dashboard.view_bank_fee` · `dashboard.view_bank_ops_fee` |
| `expense` | `dashboard.view_expense` |
| `net_profit` | `dashboard.view_net_profit` · `dashboard.view_profit` |
| `asset_cash` / `asset_balance` / `total_asset` | `dashboard.view_total_asset` · `view_asset_cash` · `view_balance` |
| ringkasan transaksi: `gross_profit`, `profit` | `transaction.view_profit` |
| ringkasan transaksi: aset | `transaction.view_total_asset` |

`profit` ikut ditutup bila `gross_profit` atau `bank_ops_fee` ditutup (nilainya bisa dihitung mundur). Begitu juga `net_profit` terhadap `expense`.

**Aturan penting:** bila katalog permission suatu role tidak punya kunci untuk field tersebut sama sekali, field **tetap tampil**. Katalog `staff` memang tidak punya kunci aset maupun pengeluaran, jadi staff tetap melihat keduanya — sama seperti yang dirender FE. `owner` selalu melihat semuanya.

### 2. Semua jenis dokumen membawa nominal dan nama platform

Dulu hanya `doc_type = transaction` yang punya `amount` dan nama platform; sisanya `0` dan `null`. Sekarang tiap baris `GET /outlets/{id}/transactions` terisi dari tabel detailnya:

| `doc_type` | sumber `amount` | `source_name` | `destination_name` |
|---|---|---|---|
| `transaction` | `transactions.amount` | sumber dana | terima dana |
| `balance_transfer` | `balance_transfers.amount` | platform asal | platform tujuan |
| `balance_adjustment` | `balance_adjustments.amount` | platform (bila `withdrawal`) | platform (bila `deposit`) |
| `expense` | `expenses.amount` | platform sumber | — |
| `payroll` | `payrolls.total_salary` | platform sumber | — |
| `debt` | `debts.amount` | platform sumber | — |
| `debt_payment` | `debt_payments.amount` | — | platform penerima |

**FE: hapus tebakan `row.amount || Math.abs(entries[0].delta)`.** Tebakan itu meleset sebesar admin pada pindah saldo, sehingga dokumen yang sama tampil beda antara halaman Pindah Saldo dan halaman Transaksi.

### 3. Field baru

- **`admin_amount`** pada tiap baris — berisi `admin_amount` pindah saldo / ambil-tambah saldo, `0` untuk jenis lain.
- **`funding_kind`** dan **`outlet_id`** pada tiap elemen `entries[]` — kind sumber dana (`cash_drawer`, `bank`, `ewallet`, `pulsa_server`, `other`) dan outlet pemilik entri tersebut.

### 4. `cash_direction` kini benar-benar arah kas, dan bisa `null`

Dulu bernilai `out` begitu ada satu entry ber-delta negatif — dan karena transaksi dua sisi selalu punya sisi negatif, mode pulsa & pembayaran digital salah berlabel "Keluar" padahal laci cash bertambah.

Sekarang dihitung dari delta bersih sumber dana ber-`kind = cash_drawer` **milik outlet yang sedang dibuka**:

| kondisi | nilai |
|---|---|
| laci cash berkurang | `"out"` |
| laci cash bertambah | `"in"` |
| laci cash tidak tersentuh, atau nol bersih | **`null`** |

**FE wajib menangani `null`** dengan menampilkan "—". Transfer antar bank memang tidak menyentuh uang tunai; memaksanya berlabel arah adalah mengarang. Berlaku juga untuk kolom Tipe di export transaksi harian.

### 5. `omset` tidak lagi memuat nominal transaksi `operational`

`operational` adalah biaya internal toko, bukan layanan pelanggan. Dulu nominalnya dihitung sebagai omset **sekaligus** sebagai biaya di `bank_ops_fee` — dua makna yang bertentangan untuk rupiah yang sama.

Sekarang omset mengecualikannya. `bank_ops_fee` **tidak berubah** (tetap memuat operasional, sesuai dokumentasi). Field `operational` pada ringkasan transaksi tetap ada dan terpisah. `total_transaction` tetap menghitung `operational` supaya jumlah baris tabel cocok dengan kartu ringkasan.

### 6. Penggajian jadi owner + supervisor

`GET /payrolls` dan `GET /payrolls/summary` kini `403` untuk role `staff`, menyamakannya dengan seluruh aksi tulis penggajian yang memang sudah `owner`/`supervisor` sejak awal.

**FE: sembunyikan menu "Penggajian Karyawan" dari sidebar untuk `staff`.** Pakai `me.user.role`, bukan permission key — katalog permission memang tidak punya kunci penggajian untuk role mana pun.

`GET /customers` dan `GET /debts` **tetap terbuka** untuk staff: itu data operasional loket, bukan data gaji.

---

## Perubahan v2 (hasil revisi QA ronde 1)

1. **Base path `/api`** menggantikan `/api/v1`. FE wajib memakai `NEXT_PUBLIC_API_URL=http://localhost:8080/api`.

2. **`POST /transactions` & `PUT /transactions/{documentID}`** menolak `source_funding_id` yang sama dengan `destination_funding_id` untuk jenis yang punya dua sisi (`cash_withdrawal`, `transfer`, `pulsa`, `digital_payment`) → `400 bad_request` "sumber dana dan tujuan dana tidak boleh sama".

3. **`POST /auto-admin-rules` & `PUT /auto-admin-rules/{ruleID}`** menolak rentang nominal yang beririsan dengan aturan **aktif** lain pada kombinasi `outlet_id + tx_type + transfer_kind` yang sama → `422 unprocessable` "rentang nominal beririsan dengan aturan aktif lain untuk jenis transaksi yang sama". Aturan dengan `is_active: false` tidak diperiksa dan tidak menghalangi.

4. **`GET /dashboard/summary`** kini selalu berbentuk sama, termasuk saat tenant belum punya outlet:
   `{"data": {"period_from": ..., "period_to": ..., "outlet_count": 0, "summary": {...semua nol...}}}`.
   **`GET /dashboard/outlets`** juga selalu `{"data": {"period_from": ..., "period_to": ..., "outlets": []}}`.

5. **Header periode export & pratinjau WA** mengikuti rentang yang diminta:
   - rentang satu hari → `Tanggal: Sabtu, 18 Juli 2026` (format contoh asli dipertahankan)
   - rentang lebih dari satu hari → `Periode: 1 Juli 2026 s.d 31 Juli 2026`
   Berlaku seragam untuk `transactions.xlsx`, `digital.xlsx`, `cashflow.xlsx`, dan `GET /outlets/{id}/reports/whatsapp`. Nama bulan selalu Bahasa Indonesia.

6. **Preflight CORS** kini mengirim `Access-Control-Max-Age: 600`, sehingga browser tidak lagi mengirim `OPTIONS` di setiap request.


---

## Perubahan v4 (hasil revisi QA ronde 3)

### Endpoint yang memotong saldo kini mengembalikan saldo terbaru

`plan_v2.md` §7 mewajibkan endpoint yang membuat pengeluaran/hutang/gaji mengembalikan saldo terbaru platform terdampak agar FE tidak perlu refetch. Kini dipenuhi lewat field **`balances`**:

```json
"balances": [
  { "funding_source_id": 5, "funding_name": "Laci Cash", "funding_kind": "cash_drawer", "balance": 19197500 }
]
```

| endpoint | membawa `balances` | field tambahan lain |
|---|---|---|
| `POST /expenses` | ya | `amount` |
| `PUT /expenses/{expenseID}` | ya | `amount` |
| `POST /debts` | ya | `amount` |
| `POST /debts/{debtID}/payment` | ya | `amount`, `status` |
| `PATCH /payrolls/{payrollID}/status` | ya (`paid` maupun `pending`) | `total_salary`, `status` |
| `POST /payrolls` | — (tidak memindah saldo) | `total_salary`, `status` |
| `PUT /payrolls/{payrollID}` | — (tidak memindah saldo) | `total_salary` |

`balance` adalah saldo berjalan platform **sesudah** operasi, langsung dari `funding_source_balances`.

**Kenapa `balances` dan bukan `entries` seperti `POST /transactions`.** `ledger.Void` menulis mutasi pembalik ke dokumen yang sama, bukan dokumen baru. Jadi untuk pembatalan (penggajian dikembalikan ke `pending`), `entries` dokumen itu berisi mutasi asli **dan** pembaliknya sekaligus — FE harus menebak mana yang terbaru lewat urutan id. `balances` tidak punya ambiguitas itu dan bentuknya sama untuk semua kasus.

`POST /transactions` **tidak berubah** — tetap mengembalikan baris dokumen utuh dengan `entries[]`, karena dokumen baru tidak pernah punya mutasi pembalik.

**Cara pakai di FE.** `balances` bersifat tambahan, bukan pengganti. Refetch `/outlets/{id}/funding-sources` yang ada tetap berfungsi. Bila ingin menghemat satu request per simpan, perbarui saldo di layar dari `balances` dan lewati refetch — **tapi siapkan jalur aman bila `balances` datang kosong**. Array kosong dikembalikan (bukan `500`) apabila query saldo gagal setelah penulisan ter-commit, supaya pengguna tidak melihat error lalu menyimpan ulang dan mencatat pengeluaran dua kali.


---

## Perubahan v5 (hasil revisi QA ronde 4)

### Endpoint baru: `GET /outlets/{outletID}/recorders`

Daftar orang yang **bisa muncul sebagai pencatat** di outlet tersebut — dipakai sebagai sumber dropdown filter "Pegawai".

```json
[
  { "id": 2, "full_name": "Gilang Ramadhan", "role": "staff" },
  { "id": 1, "full_name": "Hesti Puspita",   "role": "staff" },
  { "id": 9, "full_name": "Budi Santoso",    "role": "owner" },
  { "id": 8, "full_name": "Siti Rahmawati",  "role": "supervisor" }
]
```

Isinya: staff/admin outlet itu **+ owner + supervisor yang mencakup outlet itu** (supervisor `central` muncul di semua outlet; `per_outlet` hanya di outlet yang ditugaskan). Urutannya menaruh pegawai outlet lebih dulu, baru owner/supervisor.

**Kenapa ada.** Owner dan supervisor punya `outlet_id = NULL`, sehingga `GET /outlets/{id}/users` tidak pernah memuat mereka. Padahal owner memang mencatat transaksi (`plan_v2.md` §2 menyebutnya "default user pemindah saldo"). Akibatnya filter per pegawai tidak pernah menjumlah utuh — opsi "Semua pegawai" memasukkan transaksi owner tapi tidak ada opsi individual yang bisa menampilkannya.

**Kenapa endpoint terpisah, bukan melebarkan `/outlets/{id}/users`.** Endpoint itu tidak digerbangi role dan mengembalikan `email`, `username`, `whatsapp`. Menambahkan owner ke sana akan membocorkan kontak pemilik usaha ke setiap kasir. `recorders` hanya mengembalikan `id`, `full_name`, `role`.

**`GET /outlets/{id}/users` tidak berubah** — tetap berisi staff/admin outlet saja, untuk halaman Kelola User.

**FE:** ganti sumber dropdown "Pegawai" di halaman transaksi dari `/outlets/${id}/users` ke `/outlets/${id}/recorders`.

### `GET /dashboard/outlets` — isi `staff[]` melebar, kuncinya tetap

Tiap elemen `staff[]` kini juga memuat owner dan supervisor yang mencakup outlet itu, dan menambah field **`role`**:

```json
"staff": [ { "id": 2, "full_name": "Gilang Ramadhan", "role": "staff" }, … ]
```

Nama kuncinya sengaja tetap `staff` supaya FE tidak perlu diubah — kartu cabang langsung sembuh. Gunakan `role` bila ingin memberi label pada opsi non-pegawai, misalnya `Budi Santoso (Pemilik)`.

Filter `?user_id=` pada `/dashboard/outlets` dan `/outlets/{id}/transactions` **tidak berubah** — sejak awal sudah menerima id siapa pun dan mengembalikan angka yang benar. Yang dulu kurang hanya daftar pilihannya.


---

## Perubahan v6 (hasil revisi QA ronde 7)

### Penggerbangan field agregat: perambatan dihapus

Sejak v3, field turunan ikut ditutup bila salah satu komponennya ditutup:

```go
if !visible["gross_profit"] || !visible["bank_ops_fee"] { m.Profit = 0 }
if !visible["net_profit"]   || !visible["expense"]      { m.NetProfit = 0 }
```

**Aturan itu dihapus.** Sekarang tiap field digerbangi hanya oleh kuncinya sendiri.

**Kenapa dihapus.** Perlindungannya tidak pernah bekerja — dari angka yang tetap ditampilkan, nilai yang "disembunyikan" bisa dihitung dengan penjumlahan biasa: `profit = net_profit + expense`, dan `bank_ops = gross_profit − profit`. Sementara biayanya nyata: pemilik yang mencentang "Lihat profit" untuk pegawainya melihat kartu Profit berisi **Rp 0**, yang terbaca seolah usahanya tidak untung.

Katalog izin memperlakukan tiap angka sebagai centang mandiri. Sistem tidak menambahkan syarat yang tidak diminta pemilik.

### Tabel penggerbangan yang berlaku sekarang

| field | kunci yang membukanya |
|---|---|
| `omset` | `dashboard.view_omset` |
| `gross_profit` | `dashboard.view_profit` · `dashboard.view_gross_profit` |
| `profit` | sama dengan `gross_profit` |
| `bank_ops_fee` | `dashboard.view_bank_fee` · `dashboard.view_bank_ops_fee` |
| `expense` | `dashboard.view_expense` |
| `net_profit` | `dashboard.view_net_profit` · `dashboard.view_profit` |
| `asset_cash` / `asset_balance` / `total_asset` | `dashboard.view_total_asset` · `view_asset_cash` · `view_balance` |

Aturan lain **tidak berubah**: bila katalog suatu role tidak punya kunci untuk field tersebut sama sekali, field tetap tampil; `owner` selalu melihat semuanya; field yang tertutup **dinolkan**, bukan dihapus, sehingga bentuk respons tetap stabil.

`GET /outlets/{id}/transactions/summary` tidak berubah — `gross_profit` dan `profit` di sana memang satu kelompok di bawah `transaction.view_profit`, tanpa ketergantungan silang.

**FE tidak perlu diubah** untuk perubahan ini. Bentuk respons, nama field, dan makna nilai `0` semuanya tetap sama.

---

## Perubahan v7 (hasil revisi QA ronde 8)

### `amount` kini nominal sebenarnya untuk pulsa, pembayaran digital, dan jasa transfer

**Bentuk respons, nama field, dan tipe data tidak berubah.** Yang berubah adalah **nilai** `amount` untuk tiga jenis transaksi, dari salah menjadi benar.

Sebelumnya kolom `transactions.amount` dibiarkan `0` untuk ketiga jenis itu karena nominalnya disimpan di kolom lain. Akibatnya tabel menampilkan Rp 0, export menampilkan harga modal, dan omset kehilangan 10,3% dari throughput.

Aturan nominal yang kini berlaku di server:

| `tx_type` | nominal (`amount`) |
|---|---|
| `cash_withdrawal`, `transfer`, `agent_fee`, `operational` | `amount` sebagaimana disimpan |
| `pulsa`, `digital_payment` | `sell_price` (yang dibayar pelanggan) |
| `transfer_service` | `admin_counter` (satu-satunya uang yang berpindah) |

Aturan ini **satu definisi** di server dan dipakai bersama oleh lima tempat: omset dashboard, kartu per cabang, kolom `amount` di daftar transaksi, respons detail dokumen setelah simpan/ubah, dan kolom Nominal di export harian & digital.

**FE tidak boleh menghitung ulang nominal ini.** `sell_price`, `cost_price`, dan `admin_counter` tetap dikirim per baris untuk keperluan tampilan margin, tapi kolom Nominal cukup merender `amount`. Menyalin rumusnya ke FE membuka pintu cacat sebelah — kolom benar sementara export salah, atau sebaliknya.

### `omset` di pratinjau WhatsApp kini mengecualikan `operational`

`GET /outlets/{outletID}/reports/whatsapp` sebelumnya menjumlahkan semua baris transaksi termasuk `operational`, sehingga omsetnya lebih besar daripada omset dashboard dan omset ringkasan untuk hari yang sama — selisihnya persis sebesar nilai operasional.

Keputusan ronde 3 (lihat *Perubahan v3* butir 5) sudah mengeluarkan `operational` dari omset karena itu biaya internal toko, bukan layanan pelanggan. Dashboard dan ringkasan sudah patuh; handler WhatsApp terlewat. Sekarang ketiganya sama.

`total_transaction` pada pratinjau **tetap** menghitung `operational`, konsisten dengan dashboard.

### Ringkasan dampak untuk FE

Tidak ada pekerjaan integrasi. Tidak ada field baru, tidak ada field hilang, tidak ada endpoint baru. Halaman yang menampilkan `amount` otomatis menampilkan angka yang benar begitu server dijalankan dengan kode terbaru.
