# Konvensi Kode — WAJIB dibaca setiap role sebelum menulis kode

`sdlc-init` menyalin isi ini ke `memory/conventions_v1.md` di project. Saat bekerja, patuhi versi di memory (bila user mengubahnya).

## Prinsip
- Lean. Kode seminimal mungkin yang menyelesaikan masalah. Tanpa abstraksi spekulatif.
- TANPA komentar. Jangan tambahkan komentar (`//`, `#`, `/* */`, docblock) kecuali user memintanya eksplisit. Kode harus jelas lewat penamaan.
- Anti bottleneck. Wajib waspada N+1: gunakan eager loading (Eloquent `with`, Prisma `include`, JOIN eksplisit). Tidak ada query di dalam loop. Pagination untuk list besar.
- Index wajib untuk kolom yang dipakai filter/join/sort. Foreign key selalu ber-index.
- Idiomatik. Ikuti gaya framework & kode sekitar. Match penamaan dan struktur file yang sudah ada.
- Nama variabel, fungsi, tabel, kolom, dan kode SELALU Bahasa Inggris.
- Teks yang tampil ke end-user mengikuti `fe_language` di config.

## Larangan
- Jangan commit / push kecuali user meminta.
- Jangan menyentuh file di luar tanggung jawab role-mu.
- Jangan mengarang requirement yang tak ada di dokumentasi. Jika ambigu, catat di `revisi/` dan tanyakan.
