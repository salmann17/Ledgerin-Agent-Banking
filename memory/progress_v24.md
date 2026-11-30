# Progress (v24)

## 2026-09-25 - Revisi FE (balasan atas QA ronde 6)

Menangani satu temuan major `revisi/FE/laporan_v8.md`: cache SWR tidak dibersihkan saat ganti akun. File yang berubah: `src/lib/auth.tsx`.

**Perbaikannya.** Ditambahkan helper `resetCache()` di `AuthProvider` yang mengosongkan seluruh cache global SWR lewat `mutate(() => true, undefined, { revalidate: false })`, lalu dipanggil di tiga titik: `login()`, `register()`, dan `logout()`.

**Kenapa tiga tempat, bukan cukup logout.** Pengguna bisa berpindah akun tanpa logout - cukup mengetik `/login` di alamat lalu masuk dengan akun lain. Kalau hanya logout yang dibersihkan, jalur itu tetap bocor. Urutannya juga penting: pembersihan dilakukan sebelum `/me` diambil, supaya permintaan pertama dengan token baru tidak bertabrakan dengan sisa cache sesi sebelumnya.

**Kenapa logout memakai muat ulang penuh.** `router.push()` hanya berpindah di sisi klien; konteks JavaScript tidak pernah direset - dan itulah akar masalahnya. `window.location.href` mengosongkan seluruh memori JavaScript, bukan cuma cache SWR, jadi tidak ada state lain yang bisa tertinggal. Untuk aplikasi keuangan jaminan itu sepadan dengan tambahan waktu sepersekian detik.

`login()` dan `register()` sengaja tetap `router.push()` - keduanya sudah membersihkan cache, dan muat ulang penuh di sana hanya memperlambat tanpa manfaat.

**Tidak ada pekerjaan dari revisi BE ronde ini.** `revisi/BE/laporan_v10.md` menghapus perambatan penggerbangan, tapi bentuk respons dan makna nilai 0 tidak berubah, jadi FE tidak perlu disesuaikan.

**Verifikasi.** Terpasang di bundel produksi: pembersihan cache, muat ulang penuh saat logout, dan `useSWRConfig` di auth. `tsc --noEmit` dan `next build` bersih, 21 rute dimuat 200. Perubahan ronde sebelumnya masih utuh: hint KPI, gerbang menu Penggajian, dropdown `/recorders`, label pencatat, dan kolom Nominal bersih dari tebakan.

**Yang belum bisa saya buktikan sendiri.** Perbaikan ini menyentuh perilaku antar sesi, dan itu justru yang tidak bisa diverifikasi tanpa browser. Langkah uji yang wajib dijalankan sudah ditulis rinci di laporan dan di `state_v24.md` - termasuk kasus terburuk berupa pergantian akun dalam hitungan detik, karena `dedupingInterval: 4000` dulu menekan penyegaran sepenuhnya di rentang itu.

Aturan baru dicatat di `ui_v6.md`: setiap penambahan state global yang menyimpan data pengguna wajib ikut dibersihkan di `resetCache()`. Jangan pernah berasumsi perpindahan halaman akan mereset apa pun - di Next.js App Router, navigasi klien tidak memuat ulang dokumen.
