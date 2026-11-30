# Laporan QA untuk BE — v11
Tanggal: 2026-09-25
Divisi penguji: QA Engineer
Ronde: QA ke-8

Perbaikan ronde lalu (`revisi/BE/laporan_v10.md`) **terbukti sembuh** dan tidak menimbulkan regresi. Namun sapuan ronde ini menemukan dua cacat perhitungan baru pada jenis transaksi **pulsa, pembayaran digital, dan jasa transfer**.

Keduanya berakar pada satu hal: kolom `transactions.amount` **sengaja dibiarkan 0** untuk ketiga jenis itu, tetapi ada tiga tempat yang tetap memakainya seolah-olah itu nominal transaksi.

---

## Temuan 1: Omset tidak menghitung uang dari pulsa & pembayaran digital
- severity: **major**
- endpoint: `GET /dashboard/summary`, `GET /dashboard/outlets`, `GET /outlets/{id}/transactions/summary`, `GET /outlets/{id}/reports/whatsapp`
- berkas: `internal/app/dashboard.go` baris 87, `internal/app/transaction.go` baris 309

### Yang terjadi

Omset dihitung `sum(amount) FILTER (WHERE tx_type <> 'operational')`. Untuk `pulsa` dan `digital_payment`, `amount` selalu 0 — nilainya ada di `sell_price`. Akibatnya seluruh uang dari kedua layanan itu **tidak pernah masuk omset**.

Data nyata Agen Jaya Makmur, September 2026:

| jenis | jumlah transaksi | masuk omset sekarang | nominal sebenarnya |
|---|---:|---:|---:|
| cash_withdrawal | 1.558 | 505.375.000 | 505.375.000 |
| transfer | 1.560 | 506.850.000 | 506.850.000 |
| agent_fee | 364 | 4.004.000 | 4.004.000 |
| **digital_payment** | **520** | **0** | **81.180.000** |
| **pulsa** | **780** | **0** | **35.440.000** |
| transfer_service | 416 | 0 | 4.998.000 (admin loket) |

```
omset yang ditampilkan          : Rp 1.016.229.000
nominal pulsa + digital hilang  : Rp   116.620.000
porsi yang hilang               : 10,3%
```

**1.300 dari 5.250 transaksi bulan itu (25%) menyumbang Rp 0 ke omset.**

### Kenapa ini cacat, bukan pilihan desain

`docs/ledgerin.md` baris 284 menyatakan:

> **Omset** = total nominal (throughput) transaksi layanan pada periode/filter — nilai uang yang diputar (bukan profit).

Pulsa dan pembayaran digital adalah **transaksi layanan**, dan dokumen yang sama mencantumkan keduanya di rincian profit kotor ("Mode pulsa → harga jual − harga modal", "Pembayaran digital → nominal jual − nominal modal"). Uangnya pun benar-benar berpindah: pelanggan menyerahkan Rp 48.000 ke laci, server pulsa berkurang Rp 45.000.

Ada pula ketidakkonsistenan internal yang menguatkan ini: `agent_fee` — yang nominalnya **murni fee, bukan throughput** — justru **dihitung** sebagai omset. Jadi sistem memasukkan uang yang bukan throughput, sambil membuang throughput yang sungguhan.

Saya sudah menelusuri seluruh `memory/` dan `revisi/`: tidak ada keputusan PM yang pernah mengecualikan pulsa dari omset. Ronde-ronde sebelumnya hanya memverifikasi "omset tanpa operasional" — bagian pulsa tidak pernah diperiksa.

### Yang diharapkan

Nominal per jenis transaksi ditetapkan satu kali, lalu dipakai bersama oleh omset, tabel, dan export:

| jenis | nominal |
|---|---|
| cash_withdrawal, transfer, agent_fee, operational | `amount` |
| pulsa, digital_payment | `sell_price` |
| transfer_service | `admin_counter` |

Saran QA: sediakan nominal terhitung ini di sisi BE (mis. lewat `CASE` pada kueri daftar dan agregat) sehingga **ketiga pemakai memakai angka yang sama**. Itu sekaligus menutup Temuan 2 dan temuan FE `revisi/FE/laporan_v10.md` tanpa ada rumus yang digandakan di dua tempat.

`operational` tetap dikecualikan dari omset seperti sekarang — itu sudah benar dan jangan diubah.

---

## Temuan 2: Nominal di export Excel menampilkan harga modal, bukan yang dibayar pelanggan
- severity: **major**
- endpoint: `GET /outlets/{id}/reports/transactions.xlsx`, `GET /outlets/{id}/reports/digital.xlsx`
- berkas: `internal/app/report.go` baris 86-99 (`documentAmount`)

### Yang terjadi

`documentAmount()` menebak nominal dari `entries` saat `amount == 0`:

```go
if row.Amount != 0 { return row.Amount }
for _, e := range row.Entries {
    if e.Delta < 0 { return -e.Delta }   // <- ini harga modal
}
```

Untuk pulsa/digital, entry bernilai negatif adalah pengurangan server pulsa = **harga modal**. Jadi export melaporkan modal sebagai nominal transaksi.

### Bukti: satu transaksi, tiga angka berbeda

Dokumen `TRX-008364` (pembayaran digital, outlet Lamongan, 25 September 2026):

| tempat | angka yang muncul |
|---|---:|
| yang sebenarnya dibayar pelanggan (`sell_price`) | **163.500** |
| kolom Nominal di tabel aplikasi | **0** |
| kolom Nominal di export Excel | **160.000** |

Diverifikasi juga pada `TRX-008361` (118.500 / 0 / 115.000) dan `TRX-008358` (193.500 / 0 / 190.000).

Satu transaksi menampilkan tiga angka berbeda di tiga layar. Untuk aplikasi rekap uang, inilah kelas cacat yang paling merusak kepercayaan — tidak ada pesan error, angkanya cuma salah diam-diam, dan pemilik baru sadar saat mencocokkan dengan catatan manualnya.

### Risiko tambahan pada fallback yang sama

Tebakan lewat `entries` juga **rapuh untuk dokumen yang dibatalkan**. `ledger.Void` menulis entry pembalik ke **dokumen yang sama**, sehingga `entries` berisi entry asli dan pembaliknya sekaligus; `entries[0]` maupun "entry negatif pertama" bisa menunjuk ke pembalik, bukan transaksi aslinya. Masalah ini sudah pernah menggigit di ronde 5 pada jalur lain (temuan `balances`). Kalau nominal sudah disediakan dari kolom yang benar, fallback ini tidak lagi dibutuhkan untuk transaksi — dan sebaiknya dipersempit hanya untuk dokumen non-transaksi.

---

## Yang sudah diuji dan LOLOS ronde ini

Tidak ada temuan pada area berikut.

**Perbaikan ronde lalu — sembuh.** Tujuh kombinasi izin diuji ulang; kasus "centang HANYA lihat profit" menghasilkan `gross_profit=tampil | bank_ops_fee=NOL | profit=tampil | net_profit=tampil`, dan nilainya angka sungguhan (`eko profit 9.201.500` = `owner untuk outlet 3` 9.201.500).

**Rumus & alur uang.** Ketujuh jenis transaksi benar untuk profit kotor, arah mutasi, dan `cash_direction`. Edit memindahkan saldo persis sebesar selisih dan mengganti id dokumen; hapus mengembalikan saldo dengan selisih **nol**. Ketiga penanggung biaya pindah saldo (`sender`/`receiver`/`none`) benar.

**Hak akses.** Isolasi tenant 12 endpoint semua 404. Batas outlet: staff 403/403/200, admin 403/200/403. Penggajian staff 403, supervisor 200. Seluruh izin supervisor dicabut → 0 field bocor di empat titik agregat.

**Mode supervisor** (diuji ulang dengan field `supervisor_mode` yang benar): `per_outlet` mempersempit cakupan ke outlet yang ditugaskan (siti → `[1]`, outlet 2 dan 3 → 403, kartu dashboard 1, ringkasan 2.800 = outlet 1); penambahan outlet kedua melebarkan ke `[1,2]`; kembali ke `central` melebarkan ke `[1,2,3]`. Pergantian mode menghapus seluruh penugasan lama — perilaku ini **disengaja dan benar**, karena penugasan lama tidak valid di mode baru. Supervisor tanpa penugasan melihat `[]` dan dashboard bernilai 0, bukan bocor. Validasi silang benar: `central` + outlet diisi → 400, `per_outlet` tanpa outlet → 400, outlet tak ada → 400, penugasan ganda → 409, non-supervisor → 400, pegawai/supervisor ubah mode → 403.

**Onboarding tenant baru.** Daftar → 201, peran owner, katalog 27 izin staff tersedia, dashboard bernilai nol, token palsu 401. Outlet baru lahir **tanpa sumber dana sama sekali** — ini sesuai desain (pendaftaran mengarahkan ke halaman Sumber Dana), dan sepuluh endpoint diuji pada outlet kosong itu semuanya 200, tidak ada 500.

**Sapuan 31 endpoint GET** semuanya 200. **Input ngawur** ditolak rapi: nominal 0/negatif 400, JSON rusak 400, body kosong 400, id bukan angka 400, id raksasa 404, tanggal ngawur 400, nama kosong/5.000 huruf 400, SQL injection 400 dan tabel `users` utuh. Paginasi diklem ketat (`per_page` hanya 10/15/25/50, `page < 1` → 1), halaman 1/2/3 tidak beririsan.

**Performa.** Daftar transaksi 50 baris 0,034 dtk; halaman ke-50 0,020 dtk; dashboard 0,013 dtk. Waktu rata-rata per `per_page` 10/15/25/50 = 0,028/0,019/0,022/0,025 dtk — datar, tidak ada N+1.

**Integritas ledger.** 0 saldo negatif, 0 entry yatim, 0 dokumen posted tanpa entry, 0 selisih cache vs ledger, 0 dokumen bocor lintas tenant.

**Database sudah dikembalikan** ke kondisi seed bersih (`bash db/apply.sh --reset --seed`): 2 tenant, 4 outlet, 12 user, 8.928 dokumen, 13 pelanggan, 2 penugasan. Angka baseline pemilik kembali persis: gross 32.186.000 · profit 27.504.000 · net 5.679.000.

### Catatan koreksi dari QA

Pada sapuan pertama saya sempat mencatat 8 endpoint "gagal" dan beberapa pelanggaran integritas. Semuanya **salah dari sisi penguji**, bukan produk: path-nya saya karang sendiri, dan invarian `sum(delta) = 0` tidak berlaku di skema ini karena `ledger_entries` hanya mencatat mutasi sumber dana — selisihnya memang profit. Sudah diuji ulang dengan path dari `router.go` dan invarian yang benar; hasilnya bersih. Dicatat di sini supaya tidak ada yang mengejar hantu.
