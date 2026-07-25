# [NAMA APLIKASI] — Dokumentasi Produk

> Cara pakai: isi tiap bagian di bawah. Ganti semua teks dalam `[...]`. Hapus contoh (ditandai _contoh:_) setelah kamu isi. Makin jelas & lengkap, makin sedikit PM bertanya balik. Bagian bertanda **(wajib)** tidak boleh kosong.

---

## 1. Identitas Produk (wajib)

- **Nama produk:** [nama]
- **Ringkasan 1 paragraf:** [aplikasi ini apa, untuk siapa, menyelesaikan apa]
  _contoh: Aplikasi kasir untuk UMKM kuliner yang mencatat penjualan, stok bahan, dan laporan harian._
- **Tujuan bisnis / metrik sukses:** [masalah yang dipecahkan + ukuran keberhasilan]
  _contoh: Mengurangi selisih kas harian; target 200 transaksi/hari tercatat akurat._
- **Target pengguna:** [siapa penggunanya]

---

## 2. Aktor & Role (wajib)

| Role | Deskripsi | Hak akses utama |
|------|-----------|-----------------|
| [admin] | [pengelola sistem] | [kelola user, lihat semua laporan] |
| [kasir] | [operator harian] | [buat transaksi, lihat stok] |
| [...] | | |

---

## 3. Daftar Fitur (wajib)

Untuk tiap fitur, isi prioritas (`must` / `should` / `could`) dan acceptance criteria (kondisi fitur dianggap benar).

### Fitur: [nama fitur]
- **Prioritas:** [must/should/could]
- **Deskripsi:** [apa yang dilakukan fitur ini]
- **Data yang diinput (bila fitur ini menerima input):** [sebut saja apa yang diinput user; TIDAK perlu mikir tabel/relasi DB]
  _contoh: nama produk, harga, stok, kategori._
- **Acceptance criteria (opsional):** [kondisi fitur dianggap benar — boleh kosong; bila kosong, QA akan menentukan kriteria wajar sendiri]
  - [ ] [contoh: transaksi tersimpan dengan total & waktu benar]

_(salin blok ini untuk tiap fitur)_

---

## 4. Alur Pengguna / User Journey (wajib)

Tuliskan langkah demi langkah alur utama tiap fitur.

### Alur: [nama alur]
1. [user membuka ...]
2. [user melakukan ...]
3. [sistem menampilkan/menyimpan ...]
4. [selesai — hasil akhir]

_(salin untuk tiap alur penting)_

---

## 5. Aturan Bisnis (wajib)

Aturan, validasi, batasan, dan perhitungan yang harus dipatuhi sistem.

- [contoh: Stok tidak boleh minus; transaksi ditolak bila stok kurang.]
- [contoh: Diskon maksimal 50% dari harga jual.]
- [contoh: Hanya admin yang boleh menghapus transaksi.]

---

## 6. Catatan Data (kamu TIDAK perlu merancang database)

Kamu tidak perlu memikirkan tabel, relasi, atau struktur DB. Cukup sebutkan **data yang diinput di tiap fitur** (di Bagian 3). PM & Database Engineer yang akan menurunkan entitas, relasi, dan keterkaitan antar fitur secara cerdas dari situ.

- **Estimasi volume (opsional, bila kamu tahu):** [contoh: ~5.000 produk, ~1.000 transaksi/hari] — membantu antisipasi bottleneck.
- **Data yang harus terhubung antar fitur (opsional):** [contoh: transaksi terkait dengan produk & kasir] — sebut bila kamu sadar ada keterkaitan; kalau tidak, biar PM/DB yang menyimpulkan.

---

## 7. Kebutuhan Non-Fungsional

- **Performa:** [target respon, jumlah user bersamaan — contoh: <300ms, 50 user aktif]
- **Keamanan:** [autentikasi, otorisasi, data sensitif]
- **Skala:** [proyeksi pertumbuhan data/user]
- **Target device:** [web desktop / mobile / keduanya]

---

## 8. Preferensi Frontend

- **Mood/gaya yang diinginkan:** [deskripsi bebas]
- **Tema (opsional, pilih dari katalog):** [glassmorphism | neumorphism | bento-ui | dashboard-profesional | modern-gradient | luxury-premium | fintech-style | apple-style]
  _boleh sebut tema per fitur, mis. "dashboard pakai dashboard-profesional, halaman publik pakai modern-gradient"_
- **Referensi visual (opsional):** [link/nama aplikasi yang jadi acuan]
- **Bahasa teks UI:** [id / en] → mengisi `fe_language`

---

## 9. Integrasi Eksternal

- [contoh: Payment gateway Midtrans untuk pembayaran]
- [contoh: WhatsApp API untuk notifikasi]
- [kosongkan bila tidak ada]

---

## 10. Di Luar Lingkup (Out of Scope)

Hal yang eksplisit TIDAK dikerjakan (agar tidak ada asumsi liar).

- [contoh: Tidak ada fitur multi-cabang di versi ini]
- [contoh: Tidak ada aplikasi mobile native]

---

## 11. Konfigurasi SDLC

Atur di file terpisah `docs/sdlc.config.yml` (sudah dibuatkan). Sesuaikan `mode`, `stack`, `database`, dan bahasa. Lihat komentar di file itu.

---

## 12. Asumsi & Pertanyaan Terbuka

Hal yang kamu sendiri belum yakin — bantu PM tahu di mana harus konfirmasi.

- [contoh: Belum yakin apakah satu produk bisa dijual di banyak kategori]
- [pertanyaan lain...]
