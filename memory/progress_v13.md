# Progress (v13)

## 2026-09-22 — Revisi FE (balasan atas QA ronde 2 + kontrak BE v3)

Menangani satu temuan `revisi/FE/laporan_v3.md` dan tiga penyesuaian kontrak dari `revisi/BE/laporan_v4.md`. File yang berubah: `src/app/(app)/transaksi/[outletId]/page.tsx`, `src/app/(app)/layout.tsx`, `src/app/(app)/penggajian/page.tsx`, `src/lib/types.ts`.

**Temuan 1 — kolom Nominal menebak.** Fallback `row.amount || Math.abs(row.entries[0]?.delta ?? 0)` dihapus; BE sudah mengisi `amount` dengan benar untuk semua `doc_type`. Kolom Sumber Dana juga ikut dibersihkan — tidak lagi menyusun nama dari `entries`, langsung memakai `source_name`/`destination_name`. Diverifikasi di browser: dokumen pindah saldo 100.000 + admin 5.000 kini tampil **Rp 100.000 di halaman Transaksi maupun Pindah Saldo**; sebelumnya 105.000 vs 100.000.

**Penyesuaian 1 — menu Penggajian disembunyikan dari staff.** Mekanismenya sudah ada (`MenuItem.roles`, dipakai empat menu Pengaturan), tinggal diberi `roles: ["owner", "supervisor"]`.

**Temuan mandiri saat verifikasi.** Menyembunyikan menu saja ternyata tidak cukup. Staff yang mengetik `/penggajian` langsung mendapat halaman separuh jadi: keempat kartu KPI tetap dirender berisi **Rp 0 / 0 / 0**, tombol "+ Tambah penggajian" tetap tampil, dan pesan errornya terselip kecil di tengah tabel. Untuk aplikasi rekap, angka nol yang sebenarnya berarti "tidak boleh dilihat" tampak persis seperti data asli — itu lebih berbahaya daripada error biasa. Ditambahkan penjaga di awal render yang menampilkan `EmptyState` penjelas tanpa kartu dan tanpa tombol, sekaligus melewati kedua hook data dengan mengoper `null` supaya tidak ada request 403 percuma.

**Penyesuaian 2 — `cash_direction: null`.** Ternyata kolom Tipe sudah menanganinya sejak sebelum revisi ini; yang diubah cuma karakter placeholder dari `-` jadi `—` agar sejajar dengan kolom lain.

**Penyesuaian 3 — field baru.** `admin_amount`, `funding_kind`, `outlet_id` ditambahkan ke tipe sesuai `api_v3.md`, tapi sengaja belum dirender di mana pun. Kolom Adm Dalam/Luar/Bank sudah cukup menjelaskan biaya transaksi layanan, dan admin pindah saldo sudah tampil di halaman Pindah Saldo kolom Operasional. Menambahkan kolom hanya karena field-nya tersedia akan membuat tabel makin padat tanpa menambah informasi.

**Keputusan yang dicatat.** BE menutup field agregat dengan menolkan nilainya, bukan menghapusnya, supaya bentuk respons tetap stabil. FE sengaja **tidak** diubah untuk itu — penyembunyian tetap lewat `can()` seperti sejak ronde 1, jadi nol itu tidak pernah sampai ke layar. Mengganti gating FE dengan pengecekan `=== 0` akan salah, karena nol juga nilai data yang sah.

**Regresi.** `tsc --noEmit` dan `next build` bersih. Ketujuh belas rute aplikasi dimuat 200, tidak ada error console. Tabel transaksi tetap terbaca dengan seeder baru yang jauh lebih padat. Kontras tetap bersih. Database dikembalikan ke kondisi seed bersih setelah verifikasi.
