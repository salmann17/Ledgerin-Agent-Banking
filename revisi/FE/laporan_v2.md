# Laporan Revisi FE — v2 (balasan atas v1)
Tanggal: 2026-08-01
Divisi: Frontend Engineer

Lima temuan `revisi/FE/laporan_v1.md` diperbaiki, ditambah penyesuaian kontrak dari `revisi/BE/laporan_v2.md` dan satu temuan kontras yang dilaporkan user langsung. `tsc --noEmit` dan `next build` bersih (22 rute). Diverifikasi di Chrome terhadap stack hidup (Postgres docker + API `/api` port 8080 + FE production build port 3000).

---

## Temuan 1: Tenant baru terkunci — tidak ada cara membuat toko pertama dari UI
- severity: blocker
- status: resolved
- perbaikan: komponen `OutletModal` baru di `pengaturan/user/page.tsx` untuk tambah **dan** perbarui toko (nama, alamat, switch 24 jam). Tombol **+ Tambah toko** dipasang di `toolbar` `DataTable` — posisi ini penting karena toolbar tetap dirender walau daftar kosong, jadi tombolnya ada justru saat paling dibutuhkan. Tiap baris toko kini punya **Kelola user**, **Perbarui**, dan **Hapus**, sesuai `docs/ledgerin.md` baris 179 yang menyebut aksi "Kelola & perbarui". Kolom nama toko juga menampilkan alamat.
- verifikasi (alur penuh, tenant benar-benar baru): `POST /auth/register` → dashboard menampilkan empty state → klik **Tambah toko pertama** → diarahkan ke Manajemen Toko & User → klik **+ Tambah toko** → isi "Toko Pertama Saya" + alamat → Simpan → toko muncul di tabel dengan notice *"Toko ditambahkan. Lanjutkan dengan mengisi sumber dana di menu Saldo Awal."* Tenant baru sekarang bisa memakai produk tanpa sentuhan API manual.

## Temuan 2: Dashboard tenant tanpa toko kosong melompong
- severity: major
- status: resolved
- perbaikan: state `tanpaToko` di `dashboard/page.tsx`. Saat belum ada outlet, barisan KPI disembunyikan dan bagian "Rincian per cabang" diganti `EmptyState` berisi penjelasan + tombol **Tambah toko pertama** yang mengarah ke Manajemen Toko & User. Pesannya menyesuaikan role: owner dapat tombol aksi, non-owner diberi tahu untuk minta pemilik usaha menambahkan toko.
- verifikasi: dashboard tenant baru menampilkan "Belum ada toko" + tombol, bukan ruang kosong.

## Temuan 3: Kartu per cabang membocorkan angka yang izinnya dicabut
- severity: major
- status: resolved
- perbaikan: `OutletCard` sekarang memanggil `useAuth().can()` dan menyaring barisnya dengan kunci permission yang **sama persis** dengan kartu KPI di atasnya — omset (`view_omset`), profit kotor (`view_profit`/`view_gross_profit`), pot bank + ops (`view_bank_fee`/`view_bank_ops_fee`), pengeluaran (`view_expense`), profit bersih (`view_net_profit`/`view_profit`).
- catatan penting: baris **aset cash / aset saldo / total aset / total transaksi sengaja tidak digerbangi**. Katalog permission pegawai memang tidak punya kunci aset sama sekali (kunci aset hanya ada untuk supervisor), dan barisan KPI atas juga menampilkannya ke semua role. Menggerbanginya di kartu cabang justru akan membuat dua bagian di halaman yang sama saling bertentangan. Jadi yang dibereskan adalah metrik yang memang punya kunci dan tadinya bocor.
- verifikasi: login `eko@agenjaya.id` (staff, `dashboard.view_profit: false`, `dashboard.view_bank_fee: false`) → kartu cabang kini hanya menampilkan Total transaksi, Omset, Aset cash, Aset saldo, Total aset. Profit kotor, Pot bank + ops, Pengeluaran, dan Profit bersih hilang.

## Temuan 4: Modal tembus pandang, tulisan bertumpuk
- severity: major
- status: resolved
- perbaikan: badan dialog `Modal` tidak lagi memakai kelas `glass`. Sekarang latar pekat `var(--color-surface)` + border `white/14` + shadow dalam, dengan overlay dinaikkan ke `bg-black/80 backdrop-blur-md`. Efek kaca tetap dipakai di tabel dan panel sekunder — sesuai peringatan `themes/glassmorphism.md` bahwa kontras teks tidak boleh dikorbankan demi efek kaca.
- verifikasi: modal "Tambah transaksi" dibuka di atas halaman yang penuh kartu KPI — tidak ada lagi angka yang menembus, seluruh label dan field terbaca bersih.

## Temuan 5: Aksi "Edit" tidak ada di empat tempat
- severity: major
- status: resolved
- perbaikan:
  1. **Transaksi** — `TransactionForm` menerima prop `edit`. Saat diisi, form terisi otomatis dari baris terpilih, judul berubah jadi `Edit transaksi TRX-…`, dan submit memakai `PUT /transactions/{id}`. Tombol **Edit** muncul di kolom Aksi bila `transaction.edit` diizinkan, berdampingan dengan **Batalkan**.
  2. **Pengeluaran** — `ExpenseForm` menerima `edit`, submit ke `PUT /expenses/{id}`. Tombol **Edit** digerbangi `expense.edit`.
  3. **Sumber dana** — `FundingForm` menerima `edit`, submit ke `PUT /funding-sources/{id}` (nama, jenis, keterangan). Saat mode edit, field **Saldo** dan switch **Jadikan saldo awal** disembunyikan dengan penjelasan bahwa perubahan saldo harus lewat Ambil & Tambah Saldo agar mutasinya tercatat — endpoint `PUT` memang tidak menerima saldo, dan mengubah saldo diam-diam akan merusak jejak audit.
  4. **Penggajian** — `PayrollForm` menerima `edit`, submit ke `PUT /payrolls/{id}`. Tombol **Edit** hanya muncul untuk baris berstatus `pending`; baris yang sudah dibayar harus dikembalikan ke pending dulu supaya saldo tidak berubah diam-diam.
- verifikasi (lewat kontrak yang sama persis dipakai FE, saldo dicek tiap langkah):
  - edit transfer 50.000/adm 5.000 → 75.000/adm 6.000 menghasilkan dokumen baru `TRX-000121`, Laci Cash bergerak `13.726.000 → 13.752.000` (+26.000, tepat selisih kedua versi).
  - pengeluaran 100.000 → 250.000: `13.752.000 → 13.652.000 → 13.502.000`, dokumen lama dibatalkan dan diganti.
  - rename sumber dana + ubah keterangan berhasil.
  - Integritas setelah semua: **0 saldo negatif, 0 selisih cache vs ledger.**
  - Di browser: tombol Edit pada tabel transaksi membuka modal berjudul `Edit transaksi TRX-000120` dengan nominal `50.000` sudah terisi.

---

## Penyesuaian kontrak dari `revisi/BE/laporan_v2.md`

- **Base path `/api`** — `src/lib/api.ts`, `struk/pengaturan/page.tsx` (URL logo), dan `.env.example` disesuaikan; build memakai `NEXT_PUBLIC_API_URL=http://localhost:8080/api`.
- **Penolakan baru dari BE** sudah tersalur ke UI lewat `Alert tone="error"` yang sudah ada di tiap form. Untuk transaksi, FE juga mencegah lebih dulu di sisi klien: memilih sumber dana yang sama dengan terima dana ditolak dengan pesan *"Sumber dana dan terima dana tidak boleh platform yang sama."* sebelum request dikirim.
- **Bentuk respons dashboard** yang kini selalu objek dipakai untuk mendeteksi kondisi tanpa toko (Temuan 2).

---

## Temuan tambahan dari user (di luar laporan QA)

### Teks gelap tidak terbaca di beberapa halaman
- severity: major
- status: resolved
- laporan user: nama toko pada "Toko aktif" di `/pindah-saldo/2`, nama toko di daftar pemilih toko `/transaksi`, dan nominal di "Saldo per platform" `/transaksi/1` tampil nyaris hitam di atas tema gelap.
- akar masalah: token `--color-base` di blok `@theme`. Tailwind v4 membangun utility warna dari token `--color-*`, sehingga `--color-base: #080d16` melahirkan kelas **warna** bernama `text-base` yang menimpa arti font-size-nya. Setiap `className="text-base font-bold"` jadi teks `#080d16` — hitam di atas latar gelap. Ketiga tempat yang user sebut memang memakai `text-base`.
- perbaikan: token diganti nama menjadi `--color-canvas` sehingga `text-base` kembali murni font-size. Tidak ada token lain yang bertabrakan dengan skala font (`xs`, `sm`, `lg`, `xl`, dst tidak dipakai sebagai nama warna).
- verifikasi: ketiga halaman dibuka ulang — "Toko aktif **Gresik Kota**", nama toko di kartu pemilih, dan nominal saldo per platform semuanya putih terang. Penyisiran kelas teks gelap lain (`text-black`, `text-gray-800`, dst) hanya menyisakan `text-black` pada pratinjau struk thermal yang memang berlatar kertas putih — itu benar dan tidak diubah.

### Transaksi bersisi satu tampil "Mandiri → Mandiri"
- severity: minor
- status: resolved
- ditemukan sendiri saat verifikasi: kolom Sumber Dana memakai `entries[0] → entries[terakhir]`, sehingga dokumen yang hanya menyentuh satu platform (fee agen, jasa transfer, operasional, ambil/tambah saldo) tampil seolah berpindah ke dirinya sendiri.
- perbaikan: kolom kini menampilkan satu nama platform saja bila asal dan tujuan sama atau hanya ada satu platform tersentuh, dan tetap `asal → tujuan` untuk transaksi bersisi dua.
