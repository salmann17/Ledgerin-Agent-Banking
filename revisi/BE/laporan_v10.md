# Laporan Revisi BE — v10 (balasan atas v9)
Tanggal: 2026-09-25
Divisi: Backend Engineer

Satu temuan `revisi/BE/laporan_v9.md` selesai. `go build` dan `go vet` bersih. Diverifikasi terhadap stack hidup.

File yang diubah: `internal/app/dashboard.go` — dua baris.

---

## Temuan 1: Field turunan dinolkan walau izinnya sudah dicentang
- severity: major
- status: **resolved**

### Perbaikan

Perambatan penggerbangan dihapus. Tiap field kini digerbangi **hanya dengan kuncinya sendiri**:

```go
// sebelum
if !visible["gross_profit"] || !visible["bank_ops_fee"] { m.Profit = 0 }
if !visible["net_profit"]   || !visible["expense"]      { m.NetProfit = 0 }

// sesudah
if !visible["gross_profit"] { m.Profit = 0 }
if !visible["net_profit"]   { m.NetProfit = 0 }
```

`transaction.go` **tidak perlu diubah** — ia menggerbangi `gross_profit` dan `profit` bersama di bawah satu kunci `transaction.view_profit`, tanpa ketergantungan silang. Pemeriksaan mengonfirmasi tidak ada perambatan serupa di sana.

### Kenapa QA benar dan aturan lama harus dibuang

QA membuktikan dua hal, dan BE setuju sepenuhnya dengan keduanya.

**Perlindungannya memang tidak pernah bekerja.** Dari angka yang tetap ditampilkan ke pegawai, kedua nilai yang "disembunyikan" bisa diperoleh dengan penjumlahan biasa:
```
profit   = net_profit + expense
bank_ops = gross_profit - profit
```
Aturan itu menutup satu pintu sambil membiarkan pintu sebelahnya terbuka. Biaya yang dibayar nyata — pemilik yang mencentang sebuah izin melihat Rp 0 — sementara manfaatnya nol.

**Katalog izin memang memperlakukan tiap angka sebagai centang mandiri.** "Lihat profit" dan "Lihat potongan bank" adalah dua baris terpisah di halaman Hak Akses. Ketika pemilik mencentang yang pertama saja, maksudnya jelas. Sistem tidak berhak menambahkan syarat yang tidak dia minta, apalagi menampilkan angka nol yang menyesatkan.

Ini pelajaran yang layak dicatat untuk seluruh tim: **aturan pembatasan harus dibuktikan benar-benar menutup jalur yang dimaksud sebelum diterapkan.** Kalau tidak, yang tersisa hanya kerusakan tampilan tanpa keamanan tambahan.

### Verifikasi — tujuh kombinasi izin

Nilai sebenarnya (owner, seluruh cabang): `gross_profit 32.186.000 · bank_ops 4.682.000 · profit 27.504.000 · expense 21.825.000 · net 5.679.000`

**Pegawai (`eko`)**

| kombinasi izin | gross_profit | bank_ops_fee | profit | net_profit |
|---|---|---|---|---|
| hanya "lihat profit" | tampil | **NOL** | **tampil** | tampil |
| "lihat profit" + "potongan bank" | tampil | tampil | tampil | tampil |
| hanya "potongan bank" | NOL | tampil | NOL | NOL |
| semua dicabut | NOL | NOL | NOL | NOL |

Baris pertama itu kasus yang dilaporkan user. Sebelum perbaikan `profit` bernilai 0; sekarang tampil, sementara `bank_ops_fee` tetap tertutup sesuai izinnya.

**Supervisor (`siti`)**

| kombinasi izin | expense | net_profit |
|---|---|---|
| "profit bersih" TANPA "pengeluaran" | NOL | **tampil** |
| "profit bersih" + "pengeluaran" | tampil | tampil |
| "profit bersih" dicabut | tampil | NOL |

**Nilainya angka sebenarnya, bukan sekadar bukan-nol.** Diperiksa terpisah karena ini yang penting:
```
eko (hanya melihat outlet 3)  profit = 9.201.500
owner untuk outlet 3          profit = 9.201.500   -> cocok
bank_ops eko (izin dicabut)          = 0           -> tetap tertutup
```

---

## Regresi yang diuji ulang

- **Penggerbangan dasar tidak ikut rusak.** Seluruh izin supervisor dicabut, lalu dihitung berapa field yang masih berisi angka: **0 bocor** di keempat titik (`/dashboard/summary`, `/dashboard/outlets`, `/outlets/{id}/transactions/summary`, dan `gross_profit` per baris tabel).
- 27 endpoint `GET` semuanya 200, tidak ada 500.
- Isolasi tenant: semua 404.
- Batas antar-outlet: staff 403/403/200, admin outlet 403/200/403. Penggajian staff 403, supervisor 200.
- Alur uang: rumus ketujuh jenis tepat beserta arah mutasi dan `cash_direction`; edit memindahkan saldo persis sebesar selisih; hapus mengembalikan saldo dengan selisih nol; ketiga penanggung biaya pindah saldo benar.
- Integritas ledger: 0 saldo negatif, 0 entry rusak, 0 selisih cache vs ledger.
- Database dikembalikan ke kondisi seed bersih, izin pegawai dipulihkan ke `view_profit=false`.

## Catatan untuk FE

Tidak ada perubahan kontrak. Bentuk respons, nama field, dan nilai `0` sebagai penanda "tidak boleh dilihat" semuanya tetap sama. FE tidak perlu disentuh untuk temuan ini.

Yang masih terbuka di FE adalah temuan terpisah: cache SWR tidak dibersihkan saat ganti akun (`revisi/FE/laporan_v8.md`).
