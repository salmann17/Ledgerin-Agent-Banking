# Laporan Revisi DB — v2 (balasan atas v1)
Tanggal: 2026-09-22
Divisi: Database Engineer

Ketiga temuan `revisi/DB/laporan_v1.md` selesai. **Struktur tabel tidak disentuh sama sekali** — seluruh perbaikan ada di `db/seed/`. Jadi tidak ada DDL yang perlu dijalankan ulang; BE dan FE tidak terdampak kontraknya.

`bash db/apply.sh --reset --seed` kini jalan penuh sampai seeder 24 dalam ~23 detik.

---

## Temuan 1: Seeder penggajian gagal setiap tanggal ≥ 22
- severity: blocker
- status: **resolved**
- perbaikan:
  1. `10_ledger_documents.sql` — tanggal bayar gaji tidak lagi diturunkan dari offset `now() − 21 hari`. Sekarang **tanggal 5 bulan berjalan pukul 10:00 WIB**, dan bila tanggal itu belum lewat (user menyeed pada tanggal 1–4), mundur otomatis ke tanggal 5 bulan sebelumnya:
     ```sql
     CASE WHEN date_trunc('month', now() AT TIME ZONE 'Asia/Jakarta') + INTERVAL '4 days 10 hours'
               <= (now() AT TIME ZONE 'Asia/Jakarta')
          THEN date_trunc('month', now() AT TIME ZONE 'Asia/Jakarta') + INTERVAL '4 days 10 hours'
          ELSE date_trunc('month', now() AT TIME ZONE 'Asia/Jakarta') - INTERVAL '1 month' + INTERVAL '4 days 10 hours'
     END
     ```
  2. `18_payrolls.sql` — periode baris `paid` diturunkan dari **satu bulan sebelum tanggal bayar**, bukan dari bulan tanggal bayar:
     ```sql
     EXTRACT(YEAR  FROM date_trunc('month', pd.occurred_at AT TIME ZONE 'Asia/Jakarta') - INTERVAL '1 month')::int,
     EXTRACT(MONTH FROM date_trunc('month', pd.occurred_at AT TIME ZONE 'Asia/Jakarta') - INTERVAL '1 month')::int,
     ```
     Ini sekaligus lebih benar secara bisnis: gaji bulan lalu memang dibayar di awal bulan ini.
- kenapa bentrok tidak mungkin terjadi lagi: baris `pending` memakai bulan berjalan, baris `paid` memakai bulan sebelum tanggal bayar. Bila tanggal bayar di bulan berjalan → periode paid = bulan lalu. Bila tanggal bayar mundur ke bulan lalu (tanggal 1–4) → periode paid = dua bulan lalu. Keduanya tidak pernah sama dengan bulan berjalan.
- verifikasi: logika disimulasikan terhadap **455 hari berturut-turut (1 Jan 2026 – 31 Mar 2027)**:
  ```
  hari disimulasikan           | 455
  BENTROK periode paid=pending |   0
  tanggal bayar di MASA DEPAN  |   0
  ```
  Contoh perilaku di sekitar batas bulan:
  | hari seeding | tanggal bayar | periode paid | periode pending |
  |---|---|---|---|
  | 2026-09-01 | 2026-08-05 | 2026-07 | 2026-09 |
  | 2026-09-05 | 2026-08-05 | 2026-07 | 2026-09 |
  | 2026-09-06 | 2026-09-05 | 2026-08 | 2026-09 |
  | 2026-09-22 | 2026-09-05 | 2026-08 | 2026-09 |
  | 2026-09-30 | 2026-09-05 | 2026-08 | 2026-09 |

  Dan seeder benar-benar dijalankan hari ini — tanggal 22, hari yang dulu gagal — sampai tuntas ke seeder 24.

## Temuan 2: Keterangan dokumen penggajian menyebut periode masa depan
- severity: minor
- status: **resolved**
- perbaikan: keterangan dokumen dan catatan baris gaji memakai sumber tanggal yang sama dengan periodenya, bukan offset terpisah:
  ```sql
  'Penggajian periode ' || to_char(date_trunc('month', pay.paid_local) - INTERVAL '1 month', 'YYYY-MM')
  ```
- verifikasi: `SELECT DISTINCT note FROM ledger_documents WHERE doc_type='payroll'` → `Penggajian periode 2026-08`, cocok dengan `payrolls.period_month = 8` yang berstatus `paid`. Tidak ada lagi bulan yang belum terjadi.

## Temuan 3: Profit bersih bulanan selalu negatif
- severity: minor
- status: **resolved**
- akar masalah sebenarnya ada dua, dan yang kedua lebih penting daripada sekadar volume:
  1. Volume transaksi terlalu rendah (120 dokumen untuk 3 outlet lintas beberapa bulan).
  2. **Komposisi jenis transaksi tidak masuk akal.** Dengan `n % 7`, jenis `operational` mendapat porsi 1/7 ≈ 14% dari seluruh transaksi. Operasional adalah biaya internal toko (listrik, sewa), bukan layanan pelanggan — 14% jelas keliru. Nominalnya saja (Rp 765.000) sudah melampaui total profit kotor (Rp 648.000). Menaikkan volume tanpa membereskan ini justru memperbesar kerugian.
- perbaikan:
  1. **Komposisi realistis** lewat `n % 101` (bilangan prima) di `12_transactions.sql`:
     | jenis | porsi |
     |---|---|
     | tarik tunai | 30/101 |
     | transfer | 30/101 |
     | mode pulsa | 15/101 |
     | pembayaran digital | 10/101 |
     | jasa transfer | 8/101 |
     | fee agen | 7/101 |
     | **operasional** | **1/101** |
  2. **Volume wajar**: 210 transaksi/hari untuk 3 outlet (70/outlet/hari) selama 40 hari, jam 07:00–21:00. Ini angka yang masuk akal untuk agen laku pandai aktif.
  3. **Potongan bank diturunkan ke tingkat nyata**: transfer 2.500 → 1.000, tarik tunai 1.000 → 500. Angka lama membuat bank mengambil 50% dari admin loket, yang tidak realistis.
  4. **Admin loket bervariasi** mengikuti nominal: transfer `5.000 + (n%5)*1.500`, jasa transfer `8.000 + (n%5)*2.000`.
- hasil pada bulan berjalan (tenant 1):
  ```
  transaksi bulan ini  4.601
  omset                886.167.000
  profit kotor          28.240.500
  pot bank + ops         4.066.000
  profit                24.174.500
  pengeluaran           21.350.000   (gaji 18.600.000 + manual + hutang)
  = PROFIT BERSIH        2.824.500   <-- positif
  ```
  Positifnya sengaja dibuat tipis, bukan besar — margin agen laku pandai memang tipis, dan QA tetap perlu melihat angka merah di sebagian cabang/periode.

## Temuan tambahan yang ditemukan sendiri saat perbaikan

### Setiap outlet ber-3-bank terkunci ke satu bank saja
- severity: major (tidak ada di laporan QA)
- status: **resolved**
- cara ketemu: setelah menaikkan volume, saldo akhir BCA Gresik Kota masih persis sama dengan saldo awalnya — Rp 10.000.000, tidak bergerak sedikit pun. Pemeriksaan membuktikan penyebabnya:
  ```
  outlet       | bank    | dipakai transaksi
  Gresik Kota  | Mandiri | 1881      <-- hanya satu bank
  Gresik Pusat | BCA     | 1881      <-- hanya satu bank
  Lamongan     | BRI     |  939
  Lamongan     | Mandiri |  941
  ```
- akar masalah: outlet dipilih dengan `n % 3` di `10_ledger_documents.sql`, sedangkan bank dipilih dengan `n % bank.total` di `12_transactions.sql`. Untuk outlet yang punya **3** bank, kedua pembagian bergantung pada `n mod 3` yang sama, sehingga indeks bank terkunci mengikuti indeks outlet. Outlet Lamongan lolos hanya karena kebetulan punya 2 bank (`gcd(3,2)=1`). Bug ini **sudah ada sejak seeder pertama**, cuma tidak kelihatan saat volume masih 120 baris. Kelas kesalahannya persis sama dengan yang diperingatkan di laporan QA soal `% 6`.
- perbaikan: pemilihan platform dilepas dari pembagian outlet dengan membagi tiga lebih dulu — `((n / 3) % total) + 1` — diterapkan pada bank di `12_transactions.sql` dan `14_balance_adjustments.sql`, serta pada server pulsa dan e-wallet.
- efek samping yang ikut beres: Digipos dulu tidak pernah dipakai transaksi sama sekali (CTE-nya memaksa `rn = 1`), sekarang ikut terpakai.
- verifikasi:
  ```
  Gresik Kota  | bank         | BCA         | 627
  Gresik Kota  | bank         | BRI         | 627
  Gresik Kota  | bank         | Mandiri     | 627
  Gresik Kota  | pulsa_server | Digipos     | 208
  Gresik Kota  | pulsa_server | Radar Pulsa | 207
  ```
  Ketujuh jenis transaksi juga muncul di ketiga outlet dengan porsi hampir identik — tidak ada sel kosong.

### Saldo server pulsa & e-wallet akan habis pada volume tinggi
- severity: major (konsekuensi langsung dari Temuan 3, ditangani sekalian)
- status: **resolved**
- masalah: `pulsa` dan `digital_payment` hanya **mengurangi** saldo server pulsa / e-wallet (`-cost_price`) tanpa pernah menambah. Pada 120 transaksi drain-nya kecil; pada volume realistis drain-nya puluhan juta dan saldo pasti minus. Inilah sebab percobaan menaikkan volume sebelumnya gagal.
- perbaikan: setiap server pulsa dan e-wallet mendapat **20 dokumen top up** (`TOP-xxxx`, doc_type `balance_transfer`) dari laci cash, satu tiap 2 hari. Nominalnya tidak di-hardcode melainkan **dihitung dari drain sebenarnya**:
  ```sql
  GREATEST(ceil(COALESCE(drain.total_cost, 0) * 1.08 / 20.0 / 50000.0) * 50000, 50000)::bigint
  ```
  dengan `drain` = `SUM(cost_price)` transaksi `pulsa`/`digital_payment` pada sumber dana itu. Jadi bila volume transaksi diubah lagi nanti, top up ikut menyesuaikan sendiri — tidak perlu menghitung ulang manual.
- ini juga realistis: agen memang menyetor ulang saldo server pulsa dari uang tunai hasil penjualan.

---

## Verifikasi menyeluruh setelah seluruh perbaikan

```
saldo akhir negatif      | 0
saldo antara negatif     | 0      <-- balance_after < 0 pada baris mutasi mana pun
entry rusak              | 0      <-- balance_after <> balance_before + delta
cache vs ledger mismatch | 0
```

Diuji juga terhadap API yang berjalan, memakai data baru:
- `GET /dashboard/summary` mengembalikan profit bersih positif dan seluruh angkanya konsisten.
- Performa **tidak turun** meski data 70× lebih banyak: tabel transaksi 11–14 ms untuk `per_page` 10/25/50, halaman ke-100 33 ms, `dashboard/outlets` 13 ms. Tidak ada N+1 baru.

## Catatan untuk fase berikutnya

- **Struktur tidak berubah** — `db/script/*.sql` sama persis seperti sebelumnya. Tidak perlu dijalankan ulang kecuali database dibuat dari nol.
- Acuan skema terbaru: **`memory/schema_v2.md`**. Di sana ada bagian baru **"Aturan anti-korelasi"** yang wajib dibaca siapa pun yang akan mengubah seeder lagi — melanggarnya menghasilkan data yang tampak wajar tapi timpang, dan itu sudah dua kali terjadi.
- Angka total transaksi bergeser sedikit tiap seeding karena baris yang jatuh setelah `now()` sengaja tidak dibuat. Ini disengaja supaya tidak pernah ada dokumen bertanggal masa depan.
- Temuan BE nomor 4 di `revisi/BE/laporan_v3.md` (nominal `operational` ikut terhitung sebagai omset) **belum** tersentuh revisi ini — itu ranah BE. Selisihnya sekarang kecil karena porsi operasional turun jadi 1%, tapi tetap perlu diperbaiki.
