# Laporan QA untuk FE — v10
Tanggal: 2026-09-25
Divisi penguji: QA Engineer
Ronde: QA ke-8

Perbaikan ronde lalu (`revisi/FE/laporan_v9.md`) **terpasang dan utuh di bundel produksi**, dan 27 rute aplikasi dimuat 200. Satu temuan baru di halaman Transaksi.

> **Urutan kerja:** temuan di bawah berpasangan dengan `revisi/BE/laporan_v11.md`. **Tunggu BE selesai lebih dulu** — kalau BE menempuh saran QA (menyediakan nominal terhitung dari server), kolom ini bisa langsung benar tanpa FE mengubah rumus apa pun. Yang tersisa untuk FE hanyalah verifikasi dan keputusan tampilan di bagian "Yang tetap jadi pekerjaan FE".

---

## Temuan 1: Kolom Nominal menampilkan Rp 0 untuk pulsa, pembayaran digital, dan jasa transfer
- severity: **major**
- halaman: Transaksi cabang (`/transaksi/[outletId]`)
- berkas: `src/app/(app)/transaksi/[outletId]/page.tsx` baris 130

### Yang terjadi

```tsx
{ header: "Nominal", align: "right", cell: (row) => <span className="num text-sm">{rupiah(row.amount)}</span> },
```

`row.amount` bernilai 0 untuk tiga jenis transaksi, karena nominalnya disimpan di kolom lain: `sell_price` untuk pulsa dan pembayaran digital, `admin_counter` untuk jasa transfer.

Pada halaman pertama tabel outlet Lamongan, **16 dari 50 baris tampil Rp 0**:

| jenis | nominal tampil | harga jual | harga modal | profit kotor tampil |
|---|---:|---:|---:|---:|
| cash_withdrawal | 175.000 | 0 | 0 | 3.000 |
| transfer | 400.000 | 0 | 0 | 5.000 |
| agent_fee | 5.000 | 0 | 0 | 5.000 |
| **pulsa** | **0** | 48.000 | 45.000 | 3.000 |
| **digital_payment** | **0** | 163.500 | 160.000 | 3.500 |
| **transfer_service** | **0** | 0 | 0 | 14.000 |

### Kenapa ini serius

Barisnya tidak terlihat rusak. Tidak ada error, tidak ada tanda tanya — cuma "Rp 0" yang rapi di kolom yang rapi, padahal pelanggan benar-benar membayar Rp 163.500. Pemilik toko yang mencocokkan tabel ini dengan buku catatannya akan menemukan selisih dan menyimpulkan aplikasinya kehilangan uang.

Angka `profit kotor` di baris yang sama **sudah benar** (3.500), jadi barisnya tampak setengah hidup: untungnya ada, transaksinya nol. Itu justru lebih membingungkan daripada baris yang jelas-jelas kosong.

Data yang dibutuhkan sudah dikirim BE di baris yang sama (`sell_price`, `cost_price`, `admin_counter`) — tidak ada permintaan jaringan tambahan yang diperlukan.

### Yang diharapkan

Kolom Nominal menampilkan uang yang benar-benar berpindah:

| jenis | nominal |
|---|---|
| cash_withdrawal, transfer, agent_fee, operational | `amount` |
| pulsa, digital_payment | `sell_price` |
| transfer_service | `admin_counter` |

---

## Yang tetap jadi pekerjaan FE setelah BE selesai

1. **Verifikasi ulang kolom Nominal** di halaman Transaksi untuk keenam jenis di tabel atas, termasuk pada dokumen yang sudah dibatalkan.
2. **Jangan menghitung ulang nominal di FE** kalau BE sudah menyediakannya. Rumus yang sama di dua tempat adalah persis cara cacat ini bisa kambuh sebelah — kolom benar, export salah, atau sebaliknya. Kalau BE mengirim nominal terhitung, FE cukup merendernya.
3. **Putuskan tampilan modal/jual untuk baris pulsa & digital.** Saat ini kolom `harga jual` dan `harga modal` tidak muncul di tabel sama sekali, sehingga pengguna tidak punya cara melihat marginnya dari daftar. Ini bukan temuan — dokumentasi tidak mewajibkannya — tapi setelah kolom Nominal benar, baris pulsa akan menampilkan 48.000 dengan profit 3.000 tanpa penjelasan dari mana. Pertimbangkan tooltip atau baris detail. Kalau diputuskan tidak perlu, cukup catat alasannya di laporan balasan.

---

## Regresi ronde lalu — semua utuh

Diperiksa di bundel produksi `.next/static/chunks/`:

```
pembersihan cache SWR    : ADA  (revalidate:!1)
logout muat ulang penuh  : ADA  (location.href="/login")
useSWRConfig di auth     : ADA
dropdown pakai /recorders: ADA
label peran Pemilik      : ADA
label peran Supervisor   : ADA
hint "Nominal + biaya admin" : ADA
```

**27 rute dimuat 200**, termasuk rute dinamis: `/`, `/login`, `/register`, `/dashboard`, `/transaksi`, `/transaksi/1`, `/pindah-saldo`, `/pindah-saldo/1`, `/ambil-saldo`, `/ambil-saldo/1`, `/sumber-dana`, `/sumber-dana/1`, `/pengeluaran`, `/pengeluaran/1`, `/penggajian`, `/pelanggan`, `/piutang`, `/laporan`, `/laporan/1`, `/struk/cetak`, `/struk/master-bank`, `/struk/pengaturan`, `/pengaturan/user`, `/pengaturan/user/1`, `/pengaturan/akses`, `/pengaturan/akses-supervisor`, `/pengaturan/admin-otomatis`.

---

## Yang MASIH belum bisa diverifikasi tanpa browser

Alat browser masih tidak tersedia ronde ini (dikonfirmasi ulang). Daftar berikut **belum pernah diuji di browser sungguhan** dan tetap menjadi alasan produk belum boleh dinyatakan siap:

1. **Pergantian akun lintas tenant** — perbaikan cache SWR ronde lalu. Login `hartono@berkahdigital.id`, catat angka Dashboard (149 transaksi, omset 33 juta), logout, login `budi@agenjaya.id` **di tab yang sama**. Angka harus langsung milik Agen Jaya Makmur (~5.200 transaksi, omset ~1 miliar), tanpa kedipan angka Berkah Digital. Ulangi tanpa logout (ketik `/login` di alamat), dan ulangi dalam hitungan detik.
2. **Pergantian akun satu tenant** — login `budi`, buka Dashboard, logout, login `eko`. Kartu Profit tidak boleh sempat muncul di layar eko.
3. **Kontras teks** — belum pernah dilihat manusia sejak ronde 2.
4. **Perilaku modal** dan pengisian otomatis admin saat mengetik.
5. **Pratinjau struk termal** dan hasil cetaknya.
6. **Responsif layar kecil.**
