# Laporan Revisi BE — v3
Tanggal: 2026-09-22
Penguji: QA

Ronde 2. Seluruh F1–F19 diuji ulang, bukan hanya area terdampak. **Tujuh temuan ronde 1 semuanya masih sembuh** (sumber=tujuan ditolak 400 di POST maupun PUT, aturan admin beririsan ditolak 422 sementara aturan non-aktif tetap lolos, header periode export mengikuti rentang, base path `/api`, `Access-Control-Max-Age: 600`, bentuk respons dashboard konsisten).

Yang terbukti **benar** dan tidak perlu disentuh:
- Rumus `gross_profit` ketujuh jenis transaksi tepat, termasuk D28 — pada tarik tunai 500.000 / adm dalam 2.000 / adm luar 3.000 / adm bank 1.000, laci bergerak −497.000 dan bank +501.000.
- Edit transaksi = void + dokumen baru dengan koreksi saldo presisi; hapus mengembalikan saldo **persis** ke nilai semula (selisih nol).
- Pengeluaran, penggajian (`paid` ⇄ `pending`), dan hutang (keluar saat dicatat, masuk saat lunas, pengeluaran turunan di-void) memindahkan saldo tepat sesuai nominal.
- Balancing = Σ deposit − Σ withdrawal, cocok sampai rupiah terakhir.
- Isolasi tenant rapat: 15 endpoint baca & tulis lintas tenant semuanya 404.
- Batas antar-outlet benar untuk staff, admin outlet, dan supervisor (`central` maupun `per_outlet`).
- Seluruh aksi tulis yang permission-nya `false` ditolak 403, termasuk endpoint khusus owner.
- Tidak ada N+1: waktu respons datar di `per_page` 10/15/25/50. Tidak ada satu pun 500 pada sapuan 26 endpoint + 10 input ngawur.

---

## Temuan 1: Permission "lihat" tidak ditegakkan di server — angka profit & aset tetap dikirim API
- severity: major
- status: open
- langkah reproduksi:
  1. Login `eko@agenjaya.id` (staff). `GET /me` menunjukkan `dashboard.view_profit: false`, `dashboard.view_bank_fee: false`, `transaction.view_profit: false`, `transaction.view_total_asset: false`.
  2. Panggil `GET /dashboard/summary` dan `GET /outlets/3/transactions/summary` dengan token yang sama.
  3. Ulangi untuk supervisor: sebagai owner `PUT /permissions/supervisor` dengan `dashboard.view_gross_profit`, `view_net_profit`, `view_omset`, `view_expense`, `view_total_asset`, `transaction.view_profit`, `transaction.view_total_asset` semuanya `false`. Login ulang `siti@agenjaya.id`, panggil endpoint yang sama.
- ekspektasi: field yang izinnya dicabut tidak dikirim (atau dinolkan), sesuai `plan_v2.md` §7 — "Validasi permission di server, tidak cukup di UI".
- aktual: API tetap mengirim angka lengkap. Untuk supervisor yang seluruh izinnya baru saja dicabut owner:

  | field | nilai yang tetap terkirim |
  |---|---|
  | `omset` | 11.952.500 |
  | `gross_profit` | 684.000 |
  | `net_profit` | −23.282.500 |
  | `expense` | 23.050.000 |
  | `total_asset` | 256.265.500 |
  | `summary.gross_profit` | 237.000 |
  | `summary.profit` | −113.000 |
  | `summary.total_asset` | 52.391.500 |

  Baris tabel `GET /outlets/{id}/transactions` juga tetap membawa `gross_profit` per dokumen untuk staff yang `transaction.view_profit: false`.
- bukti bahwa FE sudah benar, jadi ini murni sisi server: dashboard staff memang tidak menampilkan kartu Profit / Pengeluaran / Profit bersih, halaman transaksi staff tidak menampilkan kartu Profit & Total Aset, dan tabelnya tidak punya kolom Profit. Perlindungannya kosmetik — siapa pun bisa membuka DevTools atau memanggil API langsung memakai token miliknya sendiri.
- catatan: pola yang benar **sudah ada** di codebase. `transaction.wa_total_profit: false` membuat `GET /outlets/{id}/reports/whatsapp` menjawab `403 forbidden`. Terapkan pendekatan setara pada field agregat.
- saran perbaikan: di `dashboard.go` dan `TransactionSummary`, nolkan atau hilangkan field sesuai permission pemanggil sebelum `httpx.Data`. Untuk baris tabel, kosongkan `gross_profit` bila `transaction.view_profit` tidak diizinkan. Periksa juga export Excel bila ia membawa kolom profit untuk role yang tidak berhak.

## Temuan 2: Dokumen non-transaksi kehilangan `amount` dan nama platform di tabel transaksi
- severity: major
- status: open
- langkah reproduksi:
  1. `POST /balance-transfers` dengan `amount: 100000`, `admin_amount: 5000`, `operational_borne_by: "sender"`.
  2. `GET /outlets/1/balance-transfers` → baris menampilkan `amount: 100000`. Benar.
  3. `GET /outlets/1/transactions?kind=balance_transfer` → dokumen yang sama menampilkan `amount: 0`, `source_name: null`, `destination_name: null`.
- ekspektasi: satu dokumen bernilai sama di mana pun ia ditampilkan.
- aktual: seluruh `doc_type` selain `transaction` mengembalikan `amount: 0` dan nama platform `null`:

  ```
  balance_transfer   PDS-000014  amount=0  src=None dst=None  entries=[(Laci Cash,-1000),(Laci Cash,1000)]
  balance_adjustment ADJ-0015    amount=0  src=None dst=None  entries=[(Mandiri,-2256500)]
  debt_payment       HTB-0003    amount=0  src=None dst=None  entries=[(Laci Cash,700000)]
  expense            EXP-0018    amount=0  src=None dst=None  entries=[(Laci Cash,-250000)]
  debt               HTG-0006    amount=0  src=None dst=None  entries=[(Laci Cash,-250000)]
  payroll            GAJ-0001    amount=0  src=None dst=None  entries=[(Laci Cash,-2850000)]
  ```
- dampak nyata yang terlihat user: FE menambal dengan `row.amount || Math.abs(entries[0].delta)`, dan tambalan itu meleset begitu ada admin. Dokumen `PDS-000013` yang sama tampil **Rp 100.000 di halaman Pindah Saldo** tetapi **Rp 105.000 di halaman Transaksi**. Untuk aplikasi rekap, dua halaman yang menyebut angka berbeda untuk satu dokumen adalah cacat yang langsung dipersoalkan klien.
- catatan desain: `plan_v2.md` §8 menyebut dropdown jenis di halaman transaksi sengaja mencakup pengeluaran & gaji (D8/D15) "agar setiap penurunan saldo punya baris penjelas". Baris penjelas yang nominalnya nol tidak menjelaskan apa pun.
- saran perbaikan: isi `amount` dari tabel detail masing-masing (`balance_transfers.amount`, `balance_adjustments.amount`, `expenses.amount`, `payrolls.total_salary`, `debts.amount`, `debt_payments.amount`) dan isi `source_name`/`destination_name` dari funding source terkait. Sertakan juga `admin_amount` bila relevan agar FE tidak perlu menebak apa pun.

## Temuan 3: `cash_direction` bukan arah kas — mode pulsa & pembayaran digital salah label
- severity: major
- status: open
- langkah reproduksi:
  1. `POST /transactions` jenis `pulsa`, sumber Radar Pulsa, tujuan Laci Cash, `cost_price: 18000`, `sell_price: 20000`.
  2. Perhatikan `cash_direction` pada respons, lalu buka kolom **Tipe** di `/transaksi/{outletId}`.
- ekspektasi: `docs/ledgerin.md` baris 300 menyatakan kolom "Tipe" (Keluar/Masuk) = **arah kas**. Pada mode pulsa laci cash bertambah Rp 20.000, jadi seharusnya **Masuk**.
- aktual: **Keluar**. Penyebabnya `cashDirection()` di `internal/app/transaction.go:180` mengembalikan `out` bila **ada** entry ber-delta negatif:

  ```go
  for _, e := range entries {
      if e.Delta < 0 { return ptr("out") }
  }
  ```

  Karena transaksi dua sisi selalu punya satu sisi negatif, kolom ini praktis hanya pernah berbunyi "Masuk" untuk dokumen bersisi satu yang menambah saldo.
- hasil uji ketujuh jenis — arah laci cash yang sebenarnya vs label yang tampil:

  | jenis | mutasi laci cash | label | benar? |
  |---|---|---|---|
  | `cash_withdrawal` | −497.000 | Keluar | ya |
  | `transfer` | tidak menyentuh laci | Keluar | menyesatkan |
  | `transfer_service` | +7.000 | Masuk | ya |
  | `agent_fee` | +15.000 | Masuk | ya |
  | `pulsa` | **+20.000** | **Keluar** | **tidak** |
  | `digital_payment` | **+55.000** | **Keluar** | **tidak** |
  | `operational` | −30.000 | Keluar | ya |

  Inkonsistensi internalnya jelas: pada keempat jenis `transfer_service`, `agent_fee`, `pulsa`, `digital_payment` laci cash sama-sama bertambah, tetapi dua di antaranya dilabeli "Keluar".
- catatan kejujuran soal bukti: QA memeriksa `docs/laporan_transaksi_Gresik_1_18-07-2026...xlsx` untuk mencari acuan. Di sana kata "Masuk" **tidak pernah muncul sama sekali** dan semua baris berbunyi "Keluar", termasuk baris `Radar Pulsa → LACI CASH` dan `Jasa Transfer`. Jadi contoh asli tidak bisa dipakai menurunkan aturan yang benar — satu hari data yang seluruhnya "Keluar" tidak memberi informasi pembeda. Dasar temuan ini adalah definisi eksplisit di dokumentasi baris 300 **ditambah** inkonsistensi internal pada tabel di atas.
- saran perbaikan: tentukan arah dari sumber dana ber-`kind = cash_drawer` saja — delta negatif ⇒ `out`, positif ⇒ `in`, dan `null` bila dokumen tidak menyentuh laci cash sama sekali (misalnya transfer BRI→Mandiri) supaya FE bisa menampilkan "—" alih-alih arah yang mengada-ada. Bila BE menilai definisi lain lebih tepat untuk domain ini, silakan ambil keputusan itu — tetapi tuliskan alasannya di laporan balasan dan pastikan keempat jenis di atas konsisten satu sama lain.

## Temuan 4: Nominal transaksi `operational` dihitung sebagai omset sekaligus sebagai biaya
- severity: minor
- status: open
- langkah reproduksi: `GET /dashboard/summary`, lalu bandingkan dengan rekap per jenis langsung di database.
- ekspektasi: `docs/ledgerin.md` baris 283 mendefinisikan **Omset = total nominal transaksi layanan** — nilai uang yang diputar untuk melayani pelanggan.
- aktual: `operational` ikut masuk penjumlahan omset **dan** ikut masuk `bank_ops_fee`:

  ```
  omset BE          = 11.207.500
  rincian per jenis = agent_fee 192.500 + cash_withdrawal 5.125.000 + transfer 5.125.000 + operational 765.000
  bank_ops_fee BE   = 879.000 = admin_bank 62.000 + operational 765.000 + admin pindah saldo 52.000
  ```

  Rp 765.000 yang sama tampil sebagai uang yang diputar sekaligus sebagai potongan — omset menggelembung 6,8%.
- catatan: memasukkan `operational` ke `bank_ops_fee` **sudah benar** dan sesuai dokumentasi baris 291 ("potongan bank + biaya operasional"). Yang keliru hanya memasukkannya ke omset. Transaksi `operational` adalah biaya internal toko (listrik, sewa, dsb. dari rekening operasional), bukan layanan ke pelanggan. Rumus kedua endpoint (`/dashboard/*` dan `/outlets/{id}/transactions/summary`) sudah konsisten satu sama lain, jadi perbaikannya satu tempat per endpoint.
- saran perbaikan: kecualikan `tx_type = 'operational'` dari penjumlahan omset di `dashboard.go` dan `TransactionSummary`. Soal `total_transaction`, QA menyarankan `operational` tetap dihitung karena ia memang dokumen transaksi — tapi keputusan ada di BE, cukup tuliskan pilihannya.

## Temuan 5: Pegawai bisa melihat gaji rekan satu outlet
- severity: minor
- status: open
- langkah reproduksi: login `eko@agenjaya.id` (staff) → `GET /payrolls`.
- ekspektasi: nominal gaji orang lain bukan informasi yang wajar dilihat kasir.
- aktual: mengembalikan 6 baris gaji seluruh pegawai Gresik Pusat lengkap dengan nominalnya (Andi 3.400.000, Dewi 3.150.000, dst) plus `total_salary` outlet. `GET /payrolls/summary` juga terbuka. Hal serupa berlaku untuk `GET /debts` dan `GET /customers`.
- catatan: aksi tulisnya **sudah benar** ditolak 403, dan cakupan bacanya **sudah benar** dibatasi ke outlet sendiri, bukan seluruh tenant. Jadi ini bukan kebocoran lintas outlet.
- alasan severity rendah dan keputusan diserahkan ke BE: katalog permission di `plan_v2.md` §9 memang **tidak punya kunci apa pun** untuk penggajian/hutang/pelanggan pada role `staff`, dan dokumentasi tidak membahasnya. Menambah kunci baru berarti memperluas cakupan, jadi QA tidak menyebutnya cacat kontrak. Dua pilihan wajar: sembunyikan menu Penggajian / Catat Hutang / Pelanggan dari sidebar staff, atau tambahkan kunci permission baru. Bila BE menilai ini di luar cakupan, cukup tulis alasannya dan temuan ditutup.
