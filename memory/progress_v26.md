# Progress v26 — revisi BE ronde 8
Tanggal: 2026-09-26

## Yang dikerjakan

Memperbaiki 2 temuan `revisi/BE/laporan_v11.md` + 1 temuan yang ditemukan sendiri saat verifikasi.

| Temuan | Status |
|---|---|
| 1. Omset tidak menghitung throughput pulsa & pembayaran digital | resolved |
| 2. Nominal export menampilkan harga modal (fallback `documentAmount`) | resolved |
| 3. Omset laporan WhatsApp masih memuat `operational` — **ditemukan BE** | resolved |

## Pendekatan

Ketiganya berakar pada satu hal: `transactions.amount` sengaja 0 untuk `pulsa`, `digital_payment`, `transfer_service`, tapi lima tempat membacanya sebagai nominal.

Alih-alih menambal lima tempat dengan rumus yang sama, dibuat **satu helper** `txNominal(alias)` di `transaction.go` yang menghasilkan ekspresi `CASE` SQL, lalu dipakai bersama. Bentuk berparameter alias dipilih karena kueri dashboard memberi alias `t` sementara sisanya `tx` — tanpa itu rumusnya tetap terduplikasi, persis yang QA minta dihindari.

Berkas diubah: `internal/app/transaction.go` (helper + 3 kueri), `internal/app/dashboard.go` (1 kueri), `internal/app/report.go` (1 kueri + `documentAmount` + `WhatsAppPreview`).

## Keputusan yang diambil

- **`documentAmount()` dipersempit, bukan dihapus.** Fallback tebakan lewat `entries` masih dibutuhkan dokumen non-transaksi, tapi kini mati untuk `doc_type = 'transaction'`. Ini menutup risiko entry pembalik pada dokumen void yang QA soroti, tanpa merusak jalur yang masih memakainya. Dibuktikan dengan `ADJ-0015`: nominal 2.250.000 sementara entry -2.256.500 — kalau fallback dipakai untuk dokumen ini angkanya akan salah, jadi jalur tabel detail memang yang bekerja.
- **Jenis lain sengaja tidak disentuh.** Filter `transfer`, `cash_withdrawal`, dan `operational` pada ringkasan tetap memakai `amount` karena ketiganya memang memakai kolom itu.
- **`agent_fee` tetap masuk omset.** QA menyebutnya sebagai penguat argumen, bukan permintaan perubahan. Uangnya memang berpindah ke laci, jadi secara throughput itu benar.
- **Temuan 3 diperbaiki walau tidak diminta.** Bukan requirement karangan: keputusan ronde 3 di `api_v3.md` sudah mengeluarkan `operational` dari omset, handler WhatsApp saja yang terlewat. Kelas cacatnya identik dengan temuan 1 dan 2 (satu hari, dua angka omset berbeda), dan justru inilah angka yang diteruskan pemilik ke grup WhatsApp.
- **`totalTx` di WhatsApp tetap menghitung `operational`**, konsisten dengan `total_transaction` dashboard sesuai keputusan ronde 3 yang sama.

## Verifikasi

- Omset `1.016.229.000` → `1.137.847.000`, **tepat** sesuai hitungan manual (+81.180.000 digital, +35.440.000 pulsa, +4.998.000 admin loket).
- Lima angka yang tak boleh bergeser (gross_profit, bank_ops_fee, profit, expense, net_profit) semuanya tetap.
- Konsistensi antar-endpoint: omset summary = jumlah 3 cabang = omset ringkasan tiap cabang.
- `TRX-008364` kini 163.500 di ketiga tempat (dulu 163.500 / **0** / **160.000**). Diuji juga `TRX-008361`, `TRX-008358`, dan tiga dokumen `transfer_service`.
- Baris bernominal Rp 0 di halaman pertama tabel: **tidak ada** (dulu 16 dari 50).
- Dokumen void: pulsa jual 20.000 / modal 18.000 tetap bernominal 20.000, tidak jatuh ke 18.000.
- WhatsApp omset = omset ringkasan, diuji tiga hari.
- Penggerbangan izin 7 kombinasi masih benar; `view_omset` dicabut → omset 0.
- Fitur F5–F19, alur uang 7 jenis, edit/hapus selisih nol, 3 penanggung biaya pindah saldo: semua lolos.
- Integritas ledger: 6 invarian nol, termasuk rantai saldo `balance_after = balance_before + delta`.
- Performa tidak regresi; `/dashboard/summary` justru 0,0134 → 0,0083 dtk. Rencana kueri masih index-only scan, `Heap Fetches: 37`.

## Catatan lingkungan yang bisa menyesatkan

Seeder membangun data relatif terhadap tanggal hari ini, dan hari berganti 25 → 26 September di tengah ronde. Setelah reseed, jumlah dokumen turun 8.928 → 8.821 dan seluruh baseline bergeser. **Ini bukan efek perubahan kode.** Baseline baru dicatat di `memory/state_v26.md`; jangan pakai angka `state_v25.md`.

## Berikutnya

`/fe` → `/qa`.

Temuan FE sudah tertutup dari sisi server — FE tidak perlu mengubah rumus, cukup verifikasi dan memutuskan poin 3 (tampilan margin pulsa/digital).

Alat browser Chrome kini tersedia, jadi daftar verifikasi browser yang menahan status `passed` selama 3 ronde akhirnya bisa dikerjakan.
