# State v26 — setelah revisi BE ronde 8
Tanggal: 2026-09-26

## Status fase

| Fase | Status |
|---|---|
| DB | done |
| BE | **done** — `revisi/BE/laporan_v12.md`, 3 temuan resolved |
| FE | **revisi terbuka** — `revisi/FE/laporan_v10.md` |
| QA | **belum passed** |

Perintah berikutnya: **`/fe`**, lalu `/qa`.

## Yang dikerjakan BE ronde ini

Dua temuan `revisi/BE/laporan_v11.md` selesai, plus satu temuan yang BE temukan sendiri saat verifikasi.

Akar tunggalnya: `transactions.amount` bernilai 0 untuk `pulsa`, `digital_payment`, `transfer_service`, tetapi lima tempat membacanya sebagai nominal.

Perbaikannya **satu definisi dipakai lima pemakai** — helper `txNominal(alias)` di `transaction.go`:

| `tx_type` | nominal |
|---|---|
| cash_withdrawal, transfer, agent_fee, operational | `amount` |
| pulsa, digital_payment | `sell_price` |
| transfer_service | `admin_counter` |

Dipakai di `dashboard.go` (`outletMetrics`), `transaction.go` (`ListTransactions`, `TransactionSummary`, `respondDocument`), dan `report.go` (`reportRows`).

`documentAmount()` di `report.go` dipersempit — fallback tebakan lewat `entries` kini **hanya** untuk dokumen non-transaksi, menutup risiko entry pembalik pada dokumen void.

**Temuan 3 (BE temukan sendiri):** omset di pratinjau WhatsApp masih memuat `operational`, sehingga beda dengan dashboard dan ringkasan untuk hari yang sama — selisihnya persis sebesar nilai operasional, terbukti di tiga hari. Ini melanggar keputusan ronde 3 (`api_v3.md`) yang sudah mengeluarkan `operational` dari omset; handler WhatsApp terlewat. Diperbaiki. Ini angka yang diteruskan pemilik ke grup WhatsApp, jadi dampaknya keluar dari aplikasi.

## Hasil verifikasi

```
omset lama   : 1.016.229.000
omset kini   : 1.137.847.000  = tepat sesuai hitungan manual
gross_profit · bank_ops_fee · profit · expense · net_profit -> tidak bergeser
TRX-008364   : 163.500 di ketiga tempat (dulu 163.500 / 0 / 160.000)
baris Rp 0   : tidak ada (dulu 16 dari 50)
WA omset     : sama dengan ringkasan, tiga hari diuji
performa     : tidak ada regresi, dashboard summary justru 0,0134 -> 0,0083 dtk
integritas   : 6 invarian ledger semuanya nol
```

## Catatan PENTING untuk FE

**Temuan `revisi/FE/laporan_v10.md` sudah tertutup dari sisi server.** `row.amount` kini sudah benar untuk keenam jenis, jadi baris render kolom Nominal di `src/app/(app)/transaksi/[outletId]/page.tsx` tidak perlu diubah.

**Jangan hitung ulang nominal di FE.** Rumusnya hidup di satu tempat di server; menyalinnya ke FE membuka cacat sebelah. Ini juga permintaan eksplisit QA di poin 2 laporan FE.

Yang masih jadi keputusan FE: poin 3 laporan itu — apakah baris pulsa & digital perlu memperlihatkan harga modal/jual supaya margin terlihat dari daftar. `sell_price` dan `cost_price` sudah dikirim per baris.

Kontrak API tidak berubah bentuknya. Detail di `memory/api_v7.md` bagian *Perubahan v7*.

## Catatan PENTING untuk QA

**Angka baseline bergeser bukan karena kode.** Seeder membangun data relatif terhadap tanggal hari ini, dan hari berganti dari 25 ke 26 September di tengah ronde ini. Setelah `bash db/apply.sh --reset --seed`, baseline pemilik September 2026 sekarang:

```
total_transaction  5.356
omset              1.161.946.000
gross_profit          32.812.000
bank_ops_fee           4.774.500
profit                28.037.500
expense               22.025.000
net_profit             6.012.500
```

Jangan pakai angka dari `state_v25.md` sebagai acuan — itu baseline tanggal 25.

**`passed` tetap tidak boleh diberikan** sampai daftar verifikasi browser di `revisi/FE/laporan_v10.md` ditutup manusia. Kabar baik: **alat browser Chrome kini tersedia** di sesi ini (sebelumnya tidak ada selama 3 ronde), jadi daftar itu akhirnya bisa dikerjakan.

## Kondisi lingkungan

- Docker Desktop hidup, container `ledgerin-db` sehat.
- API port 8080 berjalan dengan kode terbaru.
- FE port 3000 berjalan dengan bundel lama — perlu `next build` ulang setelah FE selesai bekerja.
- Database di kondisi seed bersih: 2 tenant, 4 outlet, 12 user, 8.821 dokumen, 8.533 transaksi, 13 pelanggan.

`docs/sdlc.config.yml` masih menulis `fe_theme: neumorphism+modern-gradient+glassmorphism+fintech-style`, tidak lagi cocok dengan arah visual user. Menunggu keputusan user.
