# Progress (v23)

## 2026-09-25 - Revisi BE (balasan atas QA ronde 7)

Menangani satu temuan major `revisi/BE/laporan_v9.md`: field `profit` dan `net_profit` dinolkan walau izinnya sudah dicentang. File yang berubah: `internal/app/dashboard.go`, dua baris.

**Perbaikannya kecil, tapi keputusannya yang penting.** Perambatan penggerbangan dihapus - tiap field kini digerbangi hanya oleh kuncinya sendiri:

```go
// sebelum
if !visible["gross_profit"] || !visible["bank_ops_fee"] { m.Profit = 0 }
if !visible["net_profit"]   || !visible["expense"]      { m.NetProfit = 0 }
// sesudah
if !visible["gross_profit"] { m.Profit = 0 }
if !visible["net_profit"]   { m.NetProfit = 0 }
```

Aturan lama itu diminta QA di ronde 3 dengan niat mencegah nilai dihitung mundur. QA sendiri yang kemudian membuktikan aturannya salah pada dua hal: perlindungannya tidak bekerja karena `profit = net_profit + expense` dan `bank_ops = gross - profit` tetap bisa dihitung dari angka yang ditampilkan, sementara akibatnya pemilik yang mencentang "Lihat profit" untuk pegawainya melihat kartu berisi Rp 0.

BE setuju sepenuhnya. Katalog izin memperlakukan tiap angka sebagai centang mandiri; sistem tidak berhak menambahkan syarat yang tidak diminta pemilik, apalagi menampilkan nol yang menyesatkan.

`transaction.go` diperiksa dan tidak perlu diubah - di sana `gross_profit` dan `profit` memang satu kelompok di bawah `transaction.view_profit`, tanpa ketergantungan silang.

**Verifikasi.** Tujuh kombinasi izin diuji untuk pegawai dan supervisor. Kasus yang dilaporkan user - centang hanya "lihat profit" - kini menampilkan profit sementara `bank_ops_fee` tetap tertutup sesuai izinnya. Nilainya juga diperiksa sebagai angka sebenarnya, bukan sekadar bukan-nol: profit eko untuk outlet 3 adalah 9.201.500, cocok persis dengan pandangan owner untuk outlet yang sama.

**Regresi.** Penggerbangan dasar tidak ikut rusak - seluruh izin supervisor dicabut lalu dihitung berapa field yang masih berisi angka, hasilnya 0 bocor di keempat titik. 27 endpoint GET 200, isolasi tenant semua 404, batas antar-outlet benar, alur uang lulus semua, integritas ledger nol di semua invarian.

Kontrak diperbarui ke `memory/api_v6.md`. Tidak ada pekerjaan FE dari revisi ini - bentuk respons, nama field, dan makna nilai 0 semuanya tetap sama.

Database dikembalikan ke kondisi seed bersih.
