# Database Ledgerin — PostgreSQL

Skema multi-tenant untuk platform agen keuangan multi-outlet. Sumber kebenaran saldo adalah **ledger mutasi** (`ledger_documents` → `ledger_entries`), bukan angka saldo yang ditimpa.

Seluruh isi folder ini sudah diuji dijalankan berurutan pada **PostgreSQL 16** dari database kosong: 23 file struktur + 21 file seeder jalan tanpa error, dengan hasil verifikasi nol selisih saldo.

---

## 1. Struktur — jalankan SEKARANG (sebelum fase BE)

Jalankan `db/script/1..23` **berurutan**. Nomor mengikuti dependency foreign key, jadi urutan tidak boleh diacak.

```bash
for f in db/script/*.sql; do psql -U postgres -d ledgerin -v ON_ERROR_STOP=1 -f "$f"; done
```

Di Windows PowerShell:

```powershell
Get-ChildItem db\script\*.sql | Sort-Object { [int]($_.Name -split '_')[0] } | ForEach-Object {
    psql -U postgres -d ledgerin -v ON_ERROR_STOP=1 -f $_.FullName
}
```

| # | Tabel | Isi |
|---|---|---|
| 1 | `tenants` | akar isolasi, mode supervisor, timezone |
| 2 | `outlets` | toko per tenant, flag 24 jam, switch admin otomatis |
| 3 | `users` | owner / supervisor / admin / staff; login pakai **email** |
| 4 | `refresh_tokens` | sesi JWT |
| 5 | `password_reset_tokens` | struktur siap; alur reset belum dibangun fase ini |
| 6 | `supervisor_assignments` | `outlet_id NULL` = supervisor pusat |
| 7 | `role_permissions` | checklist hak akses per tenant per role |
| 8 | `funding_sources` | platform/sumber dana per outlet + urutan tampil |
| 9 | `funding_source_balances` | cache saldo berjalan (1 baris per platform) |
| 10 | `ledger_documents` | induk semua peristiwa saldo |
| 11 | `ledger_entries` | baris mutasi, satu per platform terdampak |
| 12 | `transactions` | detail transaksi layanan + `gross_profit` tersimpan |
| 13 | `balance_transfers` | pindah saldo internal & lintas cabang |
| 14 | `balance_adjustments` | ambil & tambah saldo |
| 15 | `customers` | pelanggan |
| 16 | `debts` | hutang pelanggan |
| 17 | `debt_payments` | pelunasan hutang |
| 18 | `payrolls` | penggajian |
| 19 | `expenses` | muara tunggal seluruh pengeluaran |
| 20 | `bank_accounts` | master rekening untuk struk |
| 21 | `receipt_settings` | header/footer/logo struk per outlet |
| 22 | `receipts` | riwayat cetak struk |
| 23 | `auto_admin_rules` | aturan admin otomatis per outlet |

---

## 2. Seeder — JANGAN dijalankan sekarang

Seeder baru dijalankan **saat akan mulai QA testing**, supaya tidak perlu diisi ulang bila ada revisi BE/FE di tengah jalan.

```bash
for f in $(ls db/seed/*.sql | sort -t/ -k3 -n); do psql -U postgres -d ledgerin -v ON_ERROR_STOP=1 -f "$f"; done
```

Atau pakai skrip pembantu yang sudah mengurutkan sendiri dan berjalan di atas container `docker compose`:

```bash
docker compose up -d
bash db/apply.sh --reset --seed   # drop schema, struktur, lalu seeder
bash db/apply.sh                  # struktur saja
```

Seeding memakan ~23 detik (~8.900 dokumen / ~16.400 baris mutasi).

Urutan eksekusi: `1, 2, 3, 6, 7, 8, 9, 10, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24`.

Dua catatan penomoran:

- **Nomor 4, 5, dan 11 tidak ada.** `refresh_tokens` dan `password_reset_tokens` tidak butuh data awal.
- **`ledger_entries` ada di nomor 24, bukan 11.** Mutasi hanya bisa dihitung setelah seluruh dokumen dan detailnya (transaksi, pindah saldo, hutang, pengeluaran, gaji) ada. File 24 menurunkan setiap baris mutasi langsung dari detail tersebut, menghitung `balance_before`/`balance_after` dengan window function, lalu menyinkronkan cache di `funding_source_balances`. Ini menghindari penulisan nominal dua kali di dua file yang bisa berbeda diam-diam.

### Isi seeder

| Data | Jumlah | Untuk menguji |
|---|---|---|
| Tenant | 2 | **isolasi lintas tenant** — "Berkah Digital" harus tidak pernah terlihat oleh "Agen Jaya Makmur" |
| Outlet | 4 (3 + 1) | pilih toko, pindah toko, dashboard multi-cabang |
| User | 12 | 4 role, 1 pegawai nonaktif, mode supervisor pusat & per-cabang |
| Sumber dana | 23 | jumlah platform berbeda per outlet (5–7) |
| Transaksi | ~8.600 | pagination 10/15/25/50, filter jenis/platform/pegawai/tanggal, deteksi N+1 |
| Pindah saldo | 12 manual + 200 top up | 8 internal + 4 lintas cabang + top up saldo pulsa/e-wallet |
| Ambil/tambah saldo | 15 | balancing = penambahan − pengurangan |
| Pengeluaran | 30 | 20 manual + 4 dari hutang + 6 dari gaji |
| Hutang | 8 | 4 lunas + 4 belum, sebagian dicatat sebagai pengeluaran |
| Penggajian | 12 | 6 dibayar (bulan lalu) + 6 pending (bulan berjalan) |
| Pelanggan / bank / struk / aturan admin | 13 / 7 / 9 / 11 | master data & form |

Akun demo (tenant "Agen Jaya Makmur"): `budi@agenjaya.id` (owner), `siti@agenjaya.id` (supervisor pusat), `andi@agenjaya.id` (admin outlet), `dewi@agenjaya.id` (pegawai). Tenant kedua: `hartono@berkahdigital.id`. **Semua user demo memakai password `password123`** (hash bcrypt asli sudah ada di seeder).

### Seluruh tanggal relatif terhadap `now()`

Tidak ada tanggal yang di-hardcode. Transaksi tersebar 40 hari ke belakang sampai hari seeding, 210 transaksi/hari untuk 3 outlet (70/outlet/hari) pada jam 07:00–21:00. Baris yang jatuh setelah `now()` sengaja tidak dibuat, jadi tidak akan pernah ada dokumen bertanggal masa depan — karena itu jumlah transaksi bergeser sedikit tiap kali seeding.

Gaji dibayar tanggal 5 bulan berjalan (mundur ke bulan sebelumnya bila tanggal itu belum lewat), dengan periode gaji satu bulan sebelum tanggal bayar. Baris `pending` memakai bulan berjalan.

### Aturan anti-korelasi — WAJIB dibaca sebelum mengubah seeder

Outlet dipilih dengan `n % 3`. Maka setiap pembagian lain yang harus merata **wajib memakai pembagi koprima terhadap 3**, atau memakai `n / 3` supaya lepas dari pembagian outlet:

| yang dibagi | rumus | alasan |
|---|---|---|
| jenis transaksi | `n % 101` | 101 prima → ketujuh jenis muncul di ketiga outlet |
| nominal dasar | `n % 23` | 23 prima |
| bank / server pulsa / e-wallet | `(n / 3) % total` | lepas dari pembagian outlet |

Melanggar aturan ini menghasilkan data yang tampak wajar tapi timpang — misalnya seluruh transaksi satu outlet terkunci ke satu bank, atau satu jenis transaksi tidak pernah muncul di outlet tertentu. Keduanya sudah pernah terjadi di proyek ini. Rincian di `memory/schema_v2.md`.

### Keseimbangan saldo

Server pulsa dan e-wallet hanya berkurang saat dipakai, jadi tiap platform mendapat 20 dokumen top up (`TOP-xxxx`) dari laci cash setiap 2 hari. Nominalnya **dihitung dari drain sebenarnya** (`SUM(cost_price)` transaksi terkait) plus margin 8%, sehingga otomatis menyesuaikan bila volume transaksi diubah.

---

## 3. Aturan yang dijaga database

Beberapa aturan bisnis sengaja ditegakkan di level DB agar tidak bisa bocor lewat bug aplikasi:

- **Isolasi tenant lewat composite foreign key.** Setiap FK antar tabel domain memakai pasangan `(tenant_id, id)`, bukan `id` saja. Menunjuk outlet, user, atau sumber dana milik tenant lain ditolak database — sudah diuji dan terbukti diblokir.
- `balance_after = balance_before + delta` pada setiap baris mutasi.
- Pindah saldo dengan penanggung biaya `none` wajib ber-admin 0.
- Ambil saldo boleh berbiaya admin, tambah saldo tidak.
- `expenses` berbentuk sesuai sumbernya: `manual` wajib punya dokumen ledger + sumber dana; `debt` dan `payroll` tidak boleh punya keduanya karena mutasinya sudah dicatat dokumen induknya (mencegah saldo terpotong dua kali).
- Uang disimpan `BIGINT` rupiah — tidak ada floating point.

**Saldo negatif tidak dicegah constraint.** Validasi "saldo tidak cukup" adalah tugas BE, dengan pesan yang bisa dibaca pengguna. Constraint database akan ikut menolak koreksi dan input bertanggal mundur yang sebenarnya sah.

## 4. Catatan untuk Backend

- Tulis dokumen + mutasi + update cache saldo dalam **satu transaksi DB**, kunci baris `funding_source_balances` dengan `SELECT ... FOR UPDATE` urut `funding_source_id` menaik (mencegah deadlock pada pindah saldo lintas cabang).
- Hapus data keuangan = **void + mutasi pembalik**, bukan `DELETE`.
- Arah mutasi mengikuti kontrak: `source_funding_id` adalah platform yang **berkurang**, `destination_funding_id` yang **bertambah**. Rumus lengkap per jenis ada di `memory/schema_v2.md`.
- Rekonsiliasi cache saldo (untuk QA / audit):
  ```sql
  SELECT b.funding_source_id, b.balance, sum(e.delta) AS ledger
  FROM funding_source_balances b
  LEFT JOIN ledger_entries e ON e.funding_source_id = b.funding_source_id
  GROUP BY b.funding_source_id, b.balance
  HAVING b.balance <> COALESCE(sum(e.delta), 0);
  ```
  Harus mengembalikan nol baris.
