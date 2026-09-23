# Laporan Revisi BE — v4 (balasan atas v3)
Tanggal: 2026-09-22
Divisi: Backend Engineer

Kelima temuan `revisi/BE/laporan_v3.md` selesai. `go build` dan `go vet` bersih. Seluruh perbaikan diverifikasi terhadap stack hidup memakai seeder DB yang baru (~8.600 transaksi), dengan tiga akun: owner `budi`, supervisor `siti`, staff `eko`.

Kontrak berubah — rinciannya di **`memory/api_v3.md`**. Ada satu perubahan yang **berdampak ke FE di luar temuan** (penggajian jadi owner+supervisor); dicatat di bagian akhir.

---

## Temuan 1: Permission "lihat" tidak ditegakkan di server
- severity: major
- status: **resolved**
- perbaikan: helper baru `gateFields` di `internal/app/app.go`. Ia mengambil katalog permission role pemanggil + baris `role_permissions` dalam **satu query**, lalu memetakan tiap field ke daftar kunci kandidat. Aturannya:
  - `owner` selalu melihat semuanya.
  - Bila **tidak satu pun** kunci kandidat ada di katalog role tersebut, field tetap tampil.
  - Bila ada, field tampil hanya kalau salah satu kunci bernilai `true`.

  Aturan kedua itu penting dan disengaja: katalog `staff` memang tidak punya kunci aset maupun pengeluaran sama sekali. Menggerbanginya akan menyembunyikan angka yang justru ditampilkan FE untuk staff, dan membuat dua bagian di halaman yang sama saling bertentangan — persis yang sudah dibahas di `revisi/FE/laporan_v2.md` Temuan 3. Jadi yang ditutup hanya field yang memang punya kunci.

  Pemetaannya sengaja dibuat **identik** dengan yang dipakai FE, dan mencakup nama kunci staff maupun supervisor:

  | field | kunci |
  |---|---|
  | `omset` | `dashboard.view_omset` |
  | `gross_profit` | `dashboard.view_profit` · `dashboard.view_gross_profit` |
  | `bank_ops_fee` | `dashboard.view_bank_fee` · `dashboard.view_bank_ops_fee` |
  | `expense` | `dashboard.view_expense` |
  | `net_profit` | `dashboard.view_net_profit` · `dashboard.view_profit` |
  | aset (cash/saldo/total) | `dashboard.view_total_asset` · `view_asset_cash` · `view_balance` |

  `profit` ikut ditutup bila `gross_profit` **atau** `bank_ops_fee` ditutup, karena `profit = gross − bank_ops` — kalau tidak, nilai yang disembunyikan bisa dihitung mundur. Alasan yang sama berlaku untuk `net_profit` terhadap `expense`.

  Diterapkan di `GET /dashboard/summary`, `GET /dashboard/outlets` (tiap kartu cabang), `GET /outlets/{id}/transactions/summary` (kunci `transaction.view_profit` dan `transaction.view_total_asset`), dan `gross_profit` tiap baris `GET /outlets/{id}/transactions`.

- cara menyembunyikan: field dinolkan, **bukan** dihapus atau di-`null`-kan. Ini menjaga bentuk respons tetap sama — syarat yang sudah ditetapkan sendiri di `revisi/BE/laporan_v2.md` Temuan 6 dan dipakai FE untuk mendeteksi kondisi tanpa toko. FE tetap menyembunyikan kartunya lewat `can()` seperti sekarang, jadi angka nol tidak akan pernah tampil sebagai data palsu.
- verifikasi — staff `eko` (`view_profit`, `view_bank_fee`, `transaction.view_profit`, `transaction.view_total_asset` semuanya `false`):
  ```
  total_transaction  = 2794
  omset              = 541.290.000      (boleh: view_omset true)
  gross_profit       = 0   <-- tertutup
  bank_ops_fee       = 0   <-- tertutup
  profit             = 0   <-- tertutup
  net_profit         = 0   <-- tertutup
  expense            = 11.225.000       (katalog staff tak punya kuncinya)
  asset_cash         = 26.911.500       (katalog staff tak punya kuncinya)
  ```
- verifikasi — supervisor `siti` setelah owner mencabut sepuluh izin lihat sekaligus lewat `PUT /permissions/supervisor`:
  ```
  omset = 0 · gross_profit = 0 · bank_ops_fee = 0 · profit = 0
  expense = 0 · net_profit = 0 · asset_cash = 0 · asset_balance = 0 · total_asset = 0
  ringkasan transaksi : gross_profit = 0 · profit = 0 · asset_cash = 0 · total_asset = 0
  kartu cabang        : gross = 0 · bank_ops = 0 · expense = 0 · net = 0 · aset = 0
  ```
  Sebelum dicabut, angka-angka itu tampil penuh. Izin dipulihkan setelah pengujian.
- biaya query: `gateFields` menambah **satu** query per request (baca `role_permissions` untuk tenant+role). Untuk `owner` tidak ada query sama sekali.

## Temuan 2: Dokumen non-transaksi kehilangan `amount` dan nama platform
- severity: major
- status: **resolved**
- perbaikan: `ListTransactions` kini mengambil detail dari tabel masing-masing, bukan hanya `transactions`:
  ```sql
  COALESCE(tx.amount, bt.amount, ba.amount, ex.amount, py.total_salary, db.amount, dp.amount, 0)
  ```
  Nama platform diturunkan sesuai arah uang tiap jenis dokumen — sisi yang **berkurang** jadi `source_name`, sisi yang **bertambah** jadi `destination_name`:
  - `balance_transfer` → `from_funding` / `to_funding`
  - `balance_adjustment` → `withdrawal` ke sumber, `deposit` ke tujuan
  - `expense`, `payroll`, `debt` → sumber (uang keluar)
  - `debt_payment` → tujuan (uang masuk)
- ditambahkan juga field baru **`admin_amount`** pada baris, berisi `admin_amount` pindah saldo / ambil-tambah saldo, sesuai saran QA agar FE tidak perlu menebak apa pun.
- verifikasi — dokumen pindah saldo nominal 100.000 + admin 5.000 ditanggung pengirim, dibaca dari dua halaman berbeda:
  ```
  halaman Pindah Saldo : amount=100000 admin=5000 Laci Cash -> Laci Cash
  halaman Transaksi    : amount=100000 admin_amount=5000 src=Laci Cash dst=Laci Cash
  ```
  Angkanya sekarang sama. Seluruh jenis dokumen dicek satu per satu:
  ```
  balance_transfer   TOP-0154   amount=2.300.000  adm=0      src=Laci Cash  dst=QRIS
  balance_adjustment ADJ-0015   amount=2.250.000  adm=6.500  src=Mandiri    dst=—
  expense            EXP-0018   amount=250.000    adm=0      src=Laci Cash  dst=—
  payroll            GAJ-0001   amount=2.850.000  adm=0      src=Laci Cash  dst=—
  debt               HTG-0006   amount=250.000    adm=0      src=Laci Cash  dst=—
  debt_payment       HTB-0003   amount=700.000    adm=0      src=—          dst=Laci Cash
  ```
- **catatan performa — ini bagian yang perlu diperhatikan.** Menambahkan 6 `LEFT JOIN` tabel detail pada query yang sudah ada membuat waktu respons naik dari ~12 ms ke ~50–70 ms. `EXPLAIN ANALYZE` menunjukkan penyebabnya bukan sekadar beban tambahan: planner membangun hash dari **seluruh** dokumen yang cocok (2.856 baris) dan men-*seq scan* seluruh tabel `transactions` (8.622 baris) lebih dulu, baru menyortir dan menerapkan `LIMIT`. Artinya beban kerjanya mengikuti panjang riwayat outlet, bukan ukuran halaman — bom waktu begitu data bertambah.

  Query disusun ulang: halaman dipotong lebih dulu di CTE `page` (`ORDER BY ... LIMIT ... OFFSET ...`), baru tabel detail di-join ke maksimal 50 baris hasilnya. Rencana eksekusi sesudahnya menunjukkan `rows=25` di **setiap** tingkat join, dan sisa `Seq Scan` hanya pada tabel mungil (`debt_payments` 4 baris, `balance_adjustments` 15 baris) — itu memang pilihan planner yang benar untuk tabel sekecil itu.

  | | sebelum temuan | naif (6 JOIN) | sesudah disusun ulang |
  |---|---|---|---|
  | waktu query DB | — | 5,0 ms | 2,5 ms |
  | baris diproses tiap join | — | 2.856 | 25 |
  | respons API `per_page=25` | 12 ms | 70 ms | 40 ms |

  Paging diuji ulang: halaman 1 dan 2 tidak beririsan, `meta.total` tetap benar, dan filter `kind` masih tepat untuk ketujuh jenis transaksi maupun keenam jenis dokumen lain.

## Temuan 3: `cash_direction` bukan arah kas
- severity: major
- status: **resolved**
- perbaikan: `cashDirection` tidak lagi menjawab "keluar" begitu ada satu entry negatif. Sekarang ia menjumlahkan delta **hanya pada sumber dana ber-`kind = cash_drawer` milik outlet yang sedang dibuka**, lalu:
  - net < 0 → `out`
  - net > 0 → `in`
  - laci cash tidak tersentuh, atau net nol → **`null`**

  `null` adalah bagian penting dari perbaikan ini. Transfer BRI→Mandiri sama sekali tidak menyentuh uang tunai; memaksanya berlabel "Keluar" adalah mengarang arah. FE sebaiknya menampilkan "—" untuk kasus ini.

  Agar bisa dihitung, `ledgerEntryView` menambah dua field: **`funding_kind`** dan **`outlet_id`**. Filter `outlet_id` diperlukan karena pindah saldo lintas cabang membawa entri dua outlet dalam satu dokumen — tanpa itu, arah kas jadi campur aduk dan salah untuk kedua sisi.
- verifikasi ketujuh jenis, membandingkan label dengan mutasi laci cash sebenarnya:
  ```
  cash_withdrawal   laci -225.000   out  OK
  transfer          laci +405.000   in   OK
  transfer_service  laci  +14.000   in   OK
  agent_fee         laci        0   —    OK  (uang masuk ke bank, bukan laci)
  pulsa             laci  +48.000   in   OK  <-- dulu salah "Keluar"
  digital_payment   laci +163.500   in   OK  <-- dulu salah "Keluar"
  operational       laci        0   —    OK  (keluar dari rekening operasional)
  ```
  Transaksi yang dibuat manual pun konsisten: transfer BRI→Mandiri kini `null`, bukan "out".
- soal ambiguitas contoh export yang QA angkat: BE setuju dengan penalaran QA. Contoh `.xlsx` asli tidak bisa dijadikan acuan karena kata "Masuk" tidak pernah muncul di sana sama sekali, dan definisi eksplisit dokumentasi baris 300 ("Tipe = arah kas") jauh lebih kuat daripada satu hari data yang seluruhnya "Keluar". Yang menentukan: empat jenis sama-sama menambah laci cash, jadi tidak ada pembenaran untuk melabeli dua di antaranya "Keluar". Perubahan ini juga menyentuh kolom Tipe di export transaksi harian, yang memakai fungsi yang sama.

## Temuan 4: Nominal `operational` dihitung sebagai omset sekaligus biaya
- severity: minor
- status: **resolved**
- perbaikan: penjumlahan omset di `dashboard.go` dan `TransactionSummary` kini mengecualikan jenisnya:
  ```sql
  COALESCE(sum(t.amount) FILTER (WHERE t.tx_type <> 'operational'),0) AS omset
  ```
  `bank_ops_fee` **tidak** diubah — QA sudah benar menilai bahwa memasukkan operasional ke sana sesuai dokumentasi baris 291. Field `operational` pada ringkasan transaksi juga tetap ada dan terpisah, jadi angkanya tidak hilang, hanya tidak lagi dihitung dua kali dengan makna yang bertentangan.
- verifikasi: omset API `1.623.791.000` persis sama dengan hitungan SQL independen yang mengecualikan operasional; nominal operasional `3.705.000` tidak lagi ikut. Pada ringkasan per outlet, `omset` dan `operational` tampil sebagai dua angka terpisah seperti seharusnya.
- soal `total_transaction`: BE memutuskan `operational` **tetap dihitung**. Ia memang dokumen transaksi yang tercatat pegawai, dan tidak menghitungnya akan membuat jumlah baris di tabel tidak cocok dengan angka di kartu ringkasan — masalah yang lebih membingungkan daripada yang diselesaikan.

## Temuan 5: Pegawai bisa melihat gaji rekan satu outlet
- severity: minor
- status: **resolved**
- keputusan: **baca penggajian disamakan dengan tulisnya** — `GET /payrolls` dan `GET /payrolls/summary` kini `requireRole("owner", "supervisor")`.
- alasan memilih ini dan bukan menambah kunci permission baru:
  1. Seluruh aksi tulis penggajian **sudah** memakai `requireRole("owner","supervisor")` sejak awal. Modulnya memang tidak pernah dirancang untuk staff; yang terjadi cuma bacanya lupa digerbangi. Jadi ini mengkonsistenkan gerbang yang sudah ada, bukan aturan baru.
  2. Katalog permission di `plan_v2.md` §9 tidak punya kunci penggajian untuk role mana pun — bahkan supervisor. Menambah kunci baru berarti mengarang requirement, yang dilarang konvensi. Memakai gerbang role yang sudah dipakai modul itu sendiri tidak mengarang apa pun.
  3. Nominal gaji adalah data paling sensitif di aplikasi ini. Kasir tidak punya alasan kerja untuk melihat gaji rekannya, apalagi gaji admin outletnya.
- verifikasi:
  ```
  staff      GET /payrolls          -> 403
  staff      GET /payrolls/summary  -> 403
  supervisor GET /payrolls          -> 200
  owner      GET /payrolls          -> 200
  ```
- **`GET /customers` dan `GET /debts` sengaja dibiarkan terbuka untuk staff.** Keduanya data operasional loket, bukan data gaji, dan supervisor punya kunci permission eksplisit untuknya (`customer.*`, `debt.*`) yang menandakan modulnya memang tidak dirahasiakan seperti penggajian. Aksi tulisnya juga sudah ditolak 403 untuk staff. Menutup bacanya akan mengubah perilaku lebih jauh dari yang diminta tanpa dasar di dokumentasi.

---

## Yang perlu FE kerjakan akibat revisi ini

1. **Menu "Penggajian Karyawan" harus disembunyikan dari sidebar untuk role `staff`.** Endpointnya sekarang 403, jadi kalau menunya dibiarkan, staff akan mengklik dan mendapat halaman error. Gunakan `useAuth().me.user.role` — bukan permission key, karena memang tidak ada kuncinya.
2. **Kolom Nominal boleh berhenti menebak.** `row.amount` kini benar untuk semua jenis dokumen; hapus fallback `|| Math.abs(entries[0].delta)` seperti yang sudah dicatat di `revisi/FE/laporan_v3.md`. Kolom Sumber Dana juga bisa memakai `source_name`/`destination_name` langsung.
3. **Kolom Tipe harus menangani `cash_direction: null`** dengan menampilkan "—", bukan mengosongkan sel atau menganggapnya "Keluar".
4. Field baru yang tersedia bila berguna: `admin_amount` pada baris, serta `funding_kind` dan `outlet_id` pada tiap entri mutasi.

## Regresi yang diuji ulang setelah seluruh perbaikan

- Rumus `gross_profit` ketujuh jenis transaksi: tepat semua.
- Edit transaksi (void + dokumen baru) memindahkan saldo persis sebesar selisih kedua versi; hapus mengembalikan saldo **persis** ke nilai semula (selisih nol).
- Sapuan 26 endpoint `GET`: semuanya 200, tidak ada 500.
- Filter `kind` benar untuk ketujuh jenis transaksi dan keenam jenis dokumen lain; paging halaman 1 vs 2 tidak beririsan.
- Penegakan permission tulis tidak berubah: staff `DELETE /transactions` 403, staff `POST /funding-sources` 403, supervisor `GET /users` 403, supervisor `PUT /permissions/staff` 403.
- Isolasi tenant tetap rapat: tenant 2 mengakses outlet tenant 1 tetap 404.
- Integritas ledger setelah seluruh pengujian: 0 saldo negatif, 0 entry rusak, 0 selisih cache vs ledger. Dokumen yang dihapus tercatat `void` dengan mutasi pembalik, bukan terhapus fisik.
- Database dikembalikan ke kondisi seed bersih setelah verifikasi.
