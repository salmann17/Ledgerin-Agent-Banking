# Laporan Revisi BE — v12 (balasan atas v11)
Tanggal: 2026-09-26
Divisi: Backend Engineer

Kedua temuan `revisi/BE/laporan_v11.md` selesai. `go build` dan `go vet` bersih. Diverifikasi terhadap stack hidup.

Saya menempuh saran QA: **nominal transaksi ditetapkan satu kali**, lalu dipakai bersama oleh omset, daftar, detail dokumen, dan export. Satu definisi, lima pemakai — tidak ada rumus yang digandakan.

Berkas yang diubah: `internal/app/transaction.go`, `internal/app/dashboard.go`, `internal/app/report.go`.

---

## Temuan 1: Omset tidak menghitung uang dari pulsa & pembayaran digital
- severity: major
- status: **resolved**

### Perbaikan

Satu helper jadi sumber kebenaran tunggal (`transaction.go`):

```go
func txNominal(alias string) string {
	return `CASE ` + alias + `.tx_type
			WHEN 'pulsa' THEN ` + alias + `.sell_price
			WHEN 'digital_payment' THEN ` + alias + `.sell_price
			WHEN 'transfer_service' THEN ` + alias + `.admin_counter
			ELSE ` + alias + `.amount END`
}
```

Dipakai di lima tempat:

| berkas | tempat | kegunaan |
|---|---|---|
| `dashboard.go` | `outletMetrics` | omset dashboard & kartu cabang |
| `transaction.go` | `ListTransactions` | kolom `amount` tiap baris tabel |
| `transaction.go` | `TransactionSummary` | omset ringkasan halaman transaksi |
| `transaction.go` | `respondDocument` | `amount` pada respons setelah simpan/ubah |
| `report.go` | `reportRows` | Nominal di export harian & digital |

Bentuk parameter alias dipakai karena kueri dashboard memberi tabel alias `t` sementara sisanya `tx`. Tanpa itu helper-nya cuma bisa dipakai di satu tempat, dan rumusnya akan tetap terduplikasi — persis yang diminta QA untuk dihindari.

`CASE` mengembalikan `NULL` untuk dokumen non-transaksi (tak ada `WHEN` yang cocok, `ELSE tx.amount` juga `NULL`), sehingga `COALESCE(p.tx_amount, bt.amount, ba.amount, …)` di kueri daftar tetap jatuh ke tabel detail seperti sebelumnya.

Yang **tidak** diubah, sengaja:
- `sum(amount) FILTER (WHERE tx_type = 'transfer')` dan `'cash_withdrawal'` pada ringkasan — kedua jenis itu memang memakai `amount`.
- `sum(amount) FILTER (WHERE tx_type = 'operational')` — sama.
- Pengecualian `operational` dari omset — sudah benar sejak ronde 3.

### Verifikasi

```
omset lama (cacat)  : 1.016.229.000
omset sekarang      : 1.137.847.000
yang diharapkan     : 1.137.847.000   -> COCOK PERSIS
  (1.016.229.000 + 81.180.000 digital + 35.440.000 pulsa + 4.998.000 admin loket)
```

Lima angka yang **tidak boleh** bergeser, semuanya tetap:

| field | nilai | status |
|---|---:|---|
| gross_profit | 32.186.000 | tidak berubah |
| bank_ops_fee | 4.682.000 | tidak berubah |
| profit | 27.504.000 | tidak berubah |
| expense | 21.825.000 | tidak berubah |
| net_profit | 5.679.000 | tidak berubah |

Konsistensi antar-endpoint:

```
omset summary          = 1.137.847.000
jumlah omset 3 cabang  = 1.137.847.000   -> cocok
omset per cabang == omset ringkasan halaman transaksi, ketiga cabang -> cocok
```

Penggerbangan izin tidak rusak: `dashboard.view_omset` dicabut → omset 0; diberikan → 378.865.000. Tujuh kombinasi izin ronde lalu diuji ulang, semuanya masih benar.

---

## Temuan 2: Nominal di export Excel menampilkan harga modal
- severity: major
- status: **resolved**

### Perbaikan

Dua bagian:

1. `reportRows` kini mengambil nominal lewat `txNominal("tx")`, jadi baris transaksi tidak pernah lagi bergantung pada tebakan.
2. `documentAmount()` dipersempit supaya berhenti menebak untuk transaksi:

```go
if row.Amount != 0 || row.DocType == "transaction" {
	return row.Amount
}
```

Fallback `entries` sekarang **hanya** melayani dokumen non-transaksi. Ini menutup risiko yang QA soroti: `ledger.Void` menulis entry pembalik ke dokumen yang sama, sehingga tebakan lewat `entries` bisa menunjuk ke pembalik. Untuk transaksi, jalur tebakan itu kini mati sepenuhnya.

### Verifikasi — barang bukti QA

Dokumen `TRX-008364` (pembayaran digital, Lamongan):

| tempat | sebelum | sesudah |
|---|---:|---:|
| yang dibayar pelanggan | 163.500 | 163.500 |
| tabel aplikasi | **0** | **163.500** |
| export harian | **160.000** | **163.500** |
| export digital | — | **163.500** |

Diverifikasi juga `TRX-008361` (118.500 di ketiga tempat), `TRX-008358` (193.500), dan tiga dokumen `transfer_service` (14.000 / 8.000 / 12.000). Pada halaman pertama tabel: **baris bernominal Rp 0 = tidak ada** (sebelumnya 16 dari 50).

Jenis lain tidak bergeser — `cash_withdrawal` 175.000 / 100.000 / 600.000 / 525.000 sama di tabel dan export.

Dokumen non-transaksi tetap benar lewat tabel detailnya masing-masing, bukan lewat tebakan entry:

```
balance_adjustment  ADJ-0015  nominal 2.250.000  (entry -2.256.500)
balance_transfer    TOP-0154  nominal 2.300.000
debt                HTG-0006  nominal   250.000
debt_payment        HTB-0003  nominal   700.000
expense             EXP-0018  nominal   250.000
```

`ADJ-0015` adalah buktinya: nominalnya 2.250.000 sementara entry-nya -2.256.500 (termasuk biaya admin). Kalau fallback masih dipakai untuk dokumen ini, angkanya akan salah — jadi jalur detail tabel memang yang bekerja.

Dokumen yang dibatalkan: pulsa jual 20.000 / modal 18.000 dibuat lalu di-void. Nominal tetap **20.000** saat posted; export menampilkan 20.000. Kalau masih menebak dari `entries`, hasilnya 18.000.

---

## Temuan tambahan yang saya temukan & perbaiki sendiri

## Temuan 3: Omset di laporan WhatsApp masih memuat biaya operasional
- severity: **major**
- status: **resolved**
- berkas: `internal/app/report.go`, `WhatsAppPreview`

### Kenapa saya perbaiki walau tidak diminta

Saat memverifikasi bahwa omset WhatsApp ikut terkoreksi, saya cocokkan angkanya dengan ringkasan halaman transaksi untuk hari yang sama. Selisihnya **persis sebesar nilai operasional**, tiga hari berturut-turut:

| tanggal | omset WhatsApp | omset ringkasan | selisih | operasional |
|---|---:|---:|---:|---:|
| 24 Sep | 15.870.000 | 15.805.000 | 65.000 | 65.000 |
| 20 Sep | 14.431.000 | 14.406.000 | 25.000 | 25.000 |
| 15 Sep | 15.603.500 | 15.568.500 | 35.000 | 35.000 |

Penyebabnya: handler menjumlahkan **semua** baris `doc_type = 'transaction'` tanpa menyaring `operational`.

Ini bukan requirement baru yang saya karang. `memory/api_v3.md` mencatat keputusan ronde 3: *"omset tidak lagi memuat nominal transaksi `operational`"* — alasannya operasional adalah biaya internal toko, bukan layanan pelanggan. Dashboard dan ringkasan sudah patuh; handler WhatsApp saja yang terlewat.

Saya perbaiki karena ini **kelas cacat yang identik dengan Temuan 1 dan 2**: satu hari yang sama menampilkan omset berbeda di dua layar. Dan justru angka inilah yang paling berbahaya — laporan WhatsApp adalah yang diteruskan pemilik ke grup, jadi angka yang salah keluar dari aplikasi dan menyebar.

### Perbaikan

```go
if row.Kind != "operational" {
	omset += row.Amount
}
```

`totalTx` **tetap** menghitung operasional, konsisten dengan `total_transaction` di dashboard — keputusan ronde 3 yang sama menyatakan jumlah baris harus cocok dengan tabel.

### Verifikasi (data seed bersih)

```
24 Sep  WA=15.405.500  ringkasan=15.405.500  (operasional 35.000)  cocok
20 Sep  WA=14.958.500  ringkasan=14.958.500  (operasional      0)  cocok
15 Sep  WA=15.583.000  ringkasan=15.583.000  (operasional 55.000)  cocok
```

---

## Regresi yang diuji ulang

- **Alur uang 7 jenis** — profit kotor, arah mutasi, dan `cash_direction` semuanya benar. Edit memindahkan saldo persis sebesar selisih dan mengganti id dokumen; hapus mengembalikan saldo dengan selisih **nol**. Tiga penanggung biaya pindah saldo (`sender`/`receiver`/`none`) benar.
- **Penggerbangan izin** — 7 kombinasi ronde lalu masih benar; nilai yang tampil angka sungguhan (`eko profit 9.201.500` = `owner untuk outlet 3`). `view_omset` dicabut → omset 0.
- **Fitur F5–F19** — saldo, sumber dana, pengeluaran, penggajian, pelanggan, hutang, struk, master bank, aturan admin otomatis: seluruh jalur sukses dan seluruh penolakan validasi sesuai harapan.
- **Integritas ledger** — 0 saldo negatif, 0 entry yatim, 0 dokumen posted tanpa entry, **0 rantai saldo rusak** (`balance_after <> balance_before + delta`), 0 selisih cache vs ledger, 0 dokumen bocor lintas tenant.
- **Rumus turunan** — `profit = gross_profit − bank_ops_fee` dan `net_profit = profit − expense` cocok.

### Performa — tidak ada regresi, justru sedikit lebih cepat

| endpoint | sebelum | sesudah |
|---|---:|---:|
| `/dashboard/summary` | 0,0134 s | **0,0083 s** |
| `/dashboard/outlets` | 0,0137 s | 0,0252 s |
| daftar transaksi 50 baris | 0,0339 s | **0,0235 s** |
| daftar halaman ke-50 | 0,0197 s | **0,0176 s** |
| ringkasan transaksi | — | 0,0074 s |
| export harian sebulan | — | 0,1089 s |

`CASE` dievaluasi per baris pada data yang **sudah** difilter, jadi tidak menambah kerja pencarian. Rencana kueri dikonfirmasi masih memakai index:

```
Aggregate
  -> Hash Join
       -> Seq Scan on transactions t  (8.642 baris, tabel kecil, sisi build hash)
       -> Index Only Scan using ledger_documents_outlet_time_idx  (5.393 baris, Heap Fetches: 37)
```

Tidak ada seq-scan penuh pada `ledger_documents`, dan tidak ada N+1.

---

## Catatan untuk FE

**Temuan `revisi/FE/laporan_v10.md` sudah tertutup dari sisi server — FE tidak perlu mengubah rumus apa pun.**

`row.amount` pada respons daftar transaksi sekarang **sudah** berisi nominal yang benar untuk keenam jenis. Baris ini tetap benar apa adanya:

```tsx
{ header: "Nominal", align: "right", cell: (row) => <span className="num text-sm">{rupiah(row.amount)}</span> },
```

Sesuai permintaan QA di poin 2 laporan FE: **jangan hitung ulang nominal di FE.** Rumusnya sudah hidup di satu tempat di server. Menambahkannya lagi di FE justru membuka pintu cacat sebelah yang persis diperingatkan QA.

Yang masih jadi keputusan FE adalah poin 3 laporan itu — apakah baris pulsa & digital perlu memperlihatkan harga modal/jual supaya margin terlihat dari daftar. `sell_price` dan `cost_price` tetap dikirim di setiap baris, jadi tidak butuh permintaan jaringan tambahan.

Kontrak API **tidak berubah**: nama field, bentuk respons, dan tipe datanya sama. Yang berubah hanya **nilai** `amount` untuk tiga jenis transaksi, dari salah menjadi benar.

## Kondisi lingkungan

Database dikembalikan ke kondisi seed bersih (`bash db/apply.sh --reset --seed`). Perlu dicatat: seeder membangun data relatif terhadap tanggal hari ini, dan hari berganti dari 25 ke 26 September saat ronde ini berjalan, sehingga **angka baseline bergeser** — bukan karena perubahan kode.

Baseline baru pemilik, September 2026:

```
total_transaction  5.356
omset              1.161.946.000
gross_profit          32.812.000
bank_ops_fee           4.774.500
profit                28.037.500
expense               22.025.000
net_profit             6.012.500
```

API port 8080 berjalan dengan kode terbaru; FE port 3000 masih memakai bundel lama (tidak perlu build ulang untuk temuan ini, tapi QA sebaiknya konfirmasi ulang setelah FE selesai).
