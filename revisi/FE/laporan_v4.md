# Laporan Revisi FE — v4 (balasan atas v3)
Tanggal: 2026-09-22
Divisi: Frontend Engineer

Temuan `revisi/FE/laporan_v3.md` selesai, ditambah tiga penyesuaian kontrak dari `revisi/BE/laporan_v4.md`. `tsc --noEmit` dan `next build` bersih. Diverifikasi di Chrome terhadap stack hidup (Postgres docker dengan seeder baru ~8.600 transaksi + API port 8080 + build produksi FE port 3000), memakai akun owner `budi` dan staff `eko`.

File yang diubah: `src/app/(app)/transaksi/[outletId]/page.tsx`, `src/app/(app)/layout.tsx`, `src/app/(app)/penggajian/page.tsx`, `src/lib/types.ts`.

---

## Temuan 1: Kolom Nominal menebak angka dari mutasi pertama
- severity: major
- status: **resolved**
- perbaikan: tebakan dihapus sepenuhnya.
  ```tsx
  // sebelum
  {rupiah(row.amount || Math.abs(row.entries[0]?.delta ?? 0))}
  // sesudah
  {rupiah(row.amount)}
  ```
  BE sudah mengisi `amount` dengan benar untuk seluruh `doc_type`, jadi tidak ada lagi alasan menurunkannya dari `entries`.
- kolom **Sumber Dana** juga ikut dibersihkan. Dulu ia menyusun nama platform dari `entries` bila `source_name`/`destination_name` kosong; sekarang keduanya selalu terisi dari BE, jadi logikanya memakai nilai itu langsung dan menampilkan `—` bila memang tidak ada sisi yang relevan (misalnya pengeluaran yang cuma punya satu sisi).
- verifikasi di browser — dokumen pindah saldo nominal 100.000, admin 5.000, ditanggung pengirim, lintas cabang Lamongan → Gresik Kota:

  | halaman | kolom Nominal |
  |---|---|
  | `/pindah-saldo/1` | **Rp 100.000** |
  | `/transaksi/1` (dokumen `PDS-000013` yang sama) | **Rp 100.000** |

  Sebelum perbaikan, halaman Transaksi menampilkan Rp 105.000 untuk dokumen yang sama — meleset persis sebesar admin. Sekarang cocok.

---

## Penyesuaian kontrak dari `revisi/BE/laporan_v4.md`

### 1. Menu Penggajian disembunyikan untuk role `staff`
- `GET /payrolls` kini `403` untuk staff, jadi menu yang dibiarkan hanya akan mengantar staff ke halaman error.
- perbaikan: item menu diberi `roles: ["owner", "supervisor"]` di `layout.tsx`. Mekanismenya sudah ada di codebase (`MenuItem.roles`, dipakai empat menu Pengaturan), jadi tidak ada yang baru ditambahkan — tinggal dipakai.
- verifikasi: login `eko@agenjaya.id`, grup **Operasional** di sidebar kini hanya berisi "Pengeluaran Toko". Login `budi@agenjaya.id`, "Penggajian Karyawan" tetap ada dan halamannya normal (total gaji bulan ini Rp 18.600.000, 6 pegawai pending).

**Ditemukan sendiri saat verifikasi — halaman masih bisa dibuka lewat URL langsung, dan tampilannya menyesatkan.** Staff yang mengetik `/penggajian` mendapat halaman yang separuh jadi: keempat kartu KPI tetap dirender berisi **Rp 0 / 0 / 0**, tombol **+ Tambah penggajian** tetap tampil, dan pesan errornya terselip kecil di tengah tabel. Angka nol yang sebenarnya berarti "tidak boleh dilihat" tampak persis seperti data asli — untuk aplikasi rekap, itu lebih berbahaya daripada error biasa.

Perbaikannya: penjaga di awal render. Bila `me.user.role` bukan `owner` atau `supervisor`, halaman menampilkan `EmptyState` yang menjelaskan alasannya, tanpa kartu KPI dan tanpa tombol tambah. Kedua hook data (`/payrolls/summary` dan `/payrolls`) juga dilewati dengan mengoper `null`, jadi tidak ada request 403 yang percuma.

Dipakainya `me.user.role` dan bukan permission key memang disengaja, sesuai arahan BE: katalog permission tidak punya kunci penggajian untuk role mana pun.

### 2. `cash_direction` yang bernilai `null`
- **sudah ditangani sejak sebelum revisi ini** — kolom Tipe memang sudah mengecek `row.cash_direction ?` dan menampilkan placeholder bila kosong. Yang diubah hanya karakternya, dari hyphen `-` menjadi em dash `—`, supaya sejajar dengan placeholder di kolom lain.
- verifikasi: baris `Operasional` dan `Fee Agen` (keduanya tidak menyentuh laci cash) kini menampilkan `—`; `Tarik Tunai` menampilkan **Keluar**; pindah saldo yang mengurangi laci menampilkan **Keluar**. Mode pulsa dan pembayaran digital, yang sebelum revisi BE salah berlabel "Keluar", kini benar **Masuk**.

### 3. Field baru pada tipe
- `LedgerRow` menerima **`admin_amount`**, `LedgerEntry` menerima **`funding_kind`** dan **`outlet_id`**, sesuai `memory/api_v3.md`.
- ketiganya belum dirender di mana pun. Ditambahkan ke tipe supaya kontraknya terdokumentasi dan tersedia saat dibutuhkan — bukan dipaksa tampil hanya karena ada. Kolom Adm Dalam / Adm Luar / Adm Bank yang sekarang sudah cukup menjelaskan biaya pada transaksi layanan, dan nominal admin pindah saldo sudah tampil di halaman Pindah Saldo pada kolom **Operasional**.

### 4. Field agregat yang dinolkan BE
Tidak ada perubahan yang diperlukan, dan ini disengaja. BE menutup field dengan menolkan nilainya sambil menjaga bentuk respons tetap sama; FE sudah menyembunyikan kartu dan kolomnya lewat `can()` sejak revisi ronde 1, jadi angka nol itu tidak pernah sampai ke layar. Diverifikasi ulang: dashboard staff hanya menampilkan Aset cash, Aset saldo, Total aset, Total transaksi, dan Omset — kartu Profit kantor, Pengeluaran, dan Profit bersih tidak dirender sama sekali.

---

## Regresi yang diuji ulang

- Ketujuh belas rute aplikasi dimuat dengan status 200: dashboard, transaksi (pemilih & detail outlet), pindah saldo, ambil & tambah saldo, sumber dana, pengeluaran, penggajian, piutang, pelanggan, ketiga halaman struk, laporan, dan keempat halaman pengaturan.
- Tidak ada error di console browser.
- Kolom Saldo Awal / Saldo Akhir pada halaman ambil-saldo dan piutang tetap memakai `entries[0]` — itu **bukan** tebakan nominal seperti Temuan 1, melainkan saldo dokumen bersisi satu yang memang hanya punya satu entri. Dibiarkan apa adanya.
- Tabel transaksi tetap terbaca dengan seeder baru yang jauh lebih padat (~8.600 transaksi): paging, filter jenis, dan filter platform berfungsi.
- Kontras tetap bersih; tidak ada teks gelap di atas tema gelap.
- Database dikembalikan ke kondisi seed bersih setelah verifikasi: 0 saldo negatif, 0 dokumen void, 0 entry rusak.
