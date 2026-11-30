# Laporan Revisi BE — v9
Tanggal: 2026-09-25
Penguji: QA
Pemicu: laporan langsung dari user

Ronde 7. User melaporkan: *"login sebagai hartono, di Hak Akses Pegawai saya centang lihat profit, lalu saat login ke akun eko malah profitnya tidak terlihat."*

Dua hal terpisah keluar dari penelusuran ini. Yang pertama **bukan bug**. Yang kedua **bug nyata**, dan penyebabnya adalah aturan yang QA sendiri minta di ronde 3.

---

## Yang BUKAN bug: hartono tidak mengatur izin eko

Hartono dan eko bekerja di **usaha yang berbeda**:

| Usaha | Pemilik | Pegawai |
|---|---|---|
| Agen Jaya Makmur | budi | **eko**, dewi, andi, dst |
| Berkah Digital | **hartono** | joko |

Jadi saat hartono mencentang "lihat profit", yang berubah adalah izin **joko** — bukan eko. Izin eko dikendalikan **budi**. Ini isolasi antar tenant bekerja persis seperti seharusnya.

Dibuktikan berurutan:

```
1. kondisi awal      : eko=False  joko=False
2. hartono mencentang: eko=False  joko=True    <- hanya pegawainya yang berubah
3. budi mencentang   : eko=True                <- barulah eko terbuka
4. budi mencabut     : eko=False               <- tertutup lagi
```

Tidak ada yang perlu diperbaiki di sini.

---

## Temuan 1: Field turunan dinolkan walau izinnya sudah dicentang
- severity: **major**
- status: open

### Gejalanya

Pemilik mencentang **"Lihat profit"** untuk pegawainya. Lalu di layar pegawai:

- Kartu **Profit Kantor** muncul (benar, karena izinnya ada)
- Tapi isinya **Rp 0**

Angka nol itu lebih buruk daripada kartunya disembunyikan, karena terbaca seolah usahanya tidak untung sama sekali.

### Langkah reproduksi

1. Sebagai `budi`, buka Hak Akses Pegawai. Centang **hanya** "Lihat profit". Biarkan "Lihat potongan bank" tidak dicentang. Simpan.
2. Login `eko@agenjaya.id`, buka Dashboard.

```
A. view_profit=True, view_bank_fee=False
   omset        = 338.217.000
   gross_profit =  10.726.000
   bank_ops_fee =           0
   profit       =           0   <-- NOL, padahal izinnya dicentang
   net_profit   =  -1.748.500

B. view_profit=True, view_bank_fee=True
   profit       =   9.201.500   <-- barulah muncul
```

### Kasus yang sama pada supervisor

Centang "Lihat profit bersih" tapi biarkan "Lihat pengeluaran" tidak dicentang:

```
   gross_profit = 32.186.000
   profit       = 27.504.000
   expense      =          0
   net_profit   =          0   <-- NOL, padahal izinnya dicentang
```

Jadi ini bukan kasus tunggal, melainkan pola yang mengenai **setiap kombinasi di mana izin induknya diberikan tapi salah satu komponennya tidak**.

### Akar masalah — dan ini kesalahan QA di ronde 3

Di `revisi/BE/laporan_v3.md` QA meminta aturan berikut, dan BE menerapkannya persis:

> "`profit` ikut ditutup bila `gross_profit` **atau** `bank_ops_fee` ditutup, karena `profit = gross − bank_ops` — kalau tidak, nilai yang disembunyikan bisa dihitung mundur. Alasan yang sama berlaku untuk `net_profit` terhadap `expense`."

Implementasinya di `dashboard.go`:
```go
if !visible["gross_profit"] || !visible["bank_ops_fee"] { m.Profit = 0 }
if !visible["net_profit"] || !visible["expense"]        { m.NetProfit = 0 }
```

Niatnya benar. Tapi **QA salah menilai dua hal sekaligus**:

**Pertama, perlindungannya tidak bekerja.** Nilai yang disembunyikan tetap bisa dihitung dari angka yang ditampilkan. Dibuktikan langsung pada kasus A di atas:

```
yang ditampilkan : gross_profit = 10.726.000
                   expense      = 10.950.000
                   net_profit   = -1.748.500

profit   = net_profit + expense  =  9.201.500   <- cocok persis dengan kasus B
bank_ops = gross - profit        =  1.524.500   <- cocok persis dengan kasus B
```

Jadi kedua angka yang "dilindungi" bisa diperoleh dengan penjumlahan sederhana. Aturan itu menutup satu jalan sambil membiarkan jalan lain terbuka lebar.

**Kedua, dampaknya ke pengguna tidak dipertimbangkan.** Katalog izin menampilkan "Lihat profit" dan "Lihat potongan bank" sebagai **dua centang terpisah**. Pemilik yang mencentang "Lihat profit" jelas bermaksud pegawainya melihat angka profit. Menampilkan Rp 0 sebagai gantinya bukan melindungi apa pun, hanya menipu.

Ini yang dilaporkan user, dan ia benar.

### Saran perbaikan

Hapus perambatannya. Gerbangi tiap field **hanya dengan kuncinya sendiri**:

```go
if !visible["omset"]        { m.Omset = 0 }
if !visible["gross_profit"] { m.GrossProfit = 0 }
if !visible["bank_ops_fee"] { m.BankOpsFee = 0 }
if !visible["gross_profit"] { m.Profit = 0 }      // ikut kunci profit saja
if !visible["expense"]      { m.Expense = 0 }
if !visible["net_profit"]   { m.NetProfit = 0 }   // ikut kunci net_profit saja
if !visible["asset"]        { ... }
```

Alasannya:
1. Perambatan tidak melindungi apa pun, sudah dibuktikan di atas.
2. Katalog izin memperlakukan tiap angka sebagai centang mandiri. Kode harus menghormati maksud pemilik, bukan menambahkan aturan yang tidak dia minta.
3. Kalau pemilik memang ingin menyembunyikan potongan bank sekaligus profit, dia tinggal tidak mencentang keduanya. Itu pilihan dia, bukan keputusan sistem.

Perlu diperhatikan: `profit` tetap memakai kunci yang sama dengan `gross_profit` (`dashboard.view_profit` / `dashboard.view_gross_profit`), karena keduanya memang satu kelompok informasi di katalog. Yang dihapus hanya ketergantungan silang ke `bank_ops_fee` dan `expense`.

### Verifikasi yang diminta setelah perbaikan

1. Centang **hanya** "Lihat profit" untuk pegawai. Login pegawai. Kartu Profit Kantor harus menampilkan **angka sebenarnya**, bukan Rp 0.
2. Centang **hanya** "Lihat profit bersih" untuk supervisor, tanpa "Lihat pengeluaran". Kartu Profit Bersih harus menampilkan angka sebenarnya.
3. Cabut "Lihat profit". Kartunya harus **hilang sepenuhnya** dari layar, dan server harus mengirim 0. Penggerbangan dasarnya tidak boleh ikut rusak.
4. Ulangi untuk keempat titik: `/dashboard/summary`, `/dashboard/outlets`, `/outlets/{id}/transactions/summary`, dan `gross_profit` per baris tabel.

---

## Sisa pengujian ronde 7 — bersih

- 27 endpoint `GET` semuanya 200, tidak ada 500
- Isolasi tenant: semua 404
- Batas antar-outlet staff 403/403/200; penggajian staff 403, supervisor 200, owner 200
- Alur uang F3/F4: 15 pemeriksaan lulus (rumus ketujuh jenis, arah mutasi, edit presisi, hapus selisih nol, ketiga penanggung biaya pindah saldo)
- Integritas ledger: 0 saldo negatif, 0 entry rusak, 0 selisih cache vs ledger
- `PUT /permissions` terbukti hanya menyentuh tenant pemanggil
