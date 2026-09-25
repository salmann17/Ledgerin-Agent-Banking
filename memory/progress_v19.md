# Progress (v19)

## 2026-09-25 — Revisi FE (penyesuaian kontrak BE v5)

Tidak ada laporan QA terbuka untuk FE; pekerjaan datang dari `revisi/BE/laporan_v8.md`. File yang berubah: `src/lib/format.ts`, `src/lib/types.ts`, `layout.tsx`, `transaksi/[outletId]/page.tsx`, `dashboard/page.tsx`, `laporan/[outletId]/page.tsx`.

**Penyesuaian yang diminta BE.** Dropdown "Pegawai" di halaman transaksi pindah dari `/outlets/{id}/users` ke `/outlets/{id}/recorders`. Kartu cabang dashboard tidak perlu ganti sumber karena BE mempertahankan kunci `staff` dan hanya melebarkan isinya.

**Label pencatat non-pegawai.** Tanpa ini pemilik usaha muncul di daftar berjudul "Pegawai" tanpa penjelasan. `roleLabel` sebelumnya fungsi privat di `layout.tsx` — dipindahkan ke `format.ts` dan diekspor, ditambah `namaPencatat` yang memberi akhiran hanya untuk `owner` dan `supervisor`. `staff` dan `admin` tidak diberi akhiran karena mereka memang pegawai outlet itu. Sekarang tidak ada lagi dua salinan pemetaan role di codebase.

Label "Semua pegawai" sengaja dipertahankan walau BE menawarkan alternatif "Semua" — `docs/ledgerin.md` baris 47 menyebut opsi itu dengan nama tersebut, dan akhiran role sudah cukup menjelaskan.

**Temuan mandiri yang paling berharga dari ronde ini.** Setelah mengganti sumber di halaman transaksi, saya telusuri siapa lagi yang memakai `/outlets/{id}/users`. Ada tiga tempat, dan satu di antaranya bermasalah: halaman **Laporan Digital** memakainya untuk filter "Pilih pegawai" yang ikut jadi parameter `user_id` pada **export**. Artinya transaksi yang dicatat pemilik usaha tidak pernah bisa diekspor secara terpisah — padahal file Excel itu keluaran yang dipegang dan dicocokkan orang di luar aplikasi. QA tidak menemukannya karena pengujiannya menembak endpoint export langsung dengan `user_id`, bukan lewat dropdown.

Dua pemakaian lainnya sengaja **tidak** diubah: dropdown Penggajian menjawab "siapa yang digaji" (pemilik usaha tidak digaji lewat modul itu), dan halaman Kelola User butuh data kontak yang memang tidak ada di `recorders`. Ini contoh kenapa penggantian sumber tidak boleh diborong serentak tanpa melihat maksud tiap dropdown.

Pembagiannya kini tegas dan dicatat di `ui_v5.md`: **filter "siapa yang mencatat" pakai `/recorders`; daftar "siapa pegawai outlet ini" pakai `/users`.**

**Regresi.** `tsc --noEmit` dan `next build` bersih, 21 rute dimuat 200. Perubahan ronde sebelumnya masih utuh di bundel produksi: `hint:"Nominal + biaya admin"`, `roles:["owner","supervisor"]` pada menu Penggajian, kolom Nominal bersih dari tebakan `Math.abs`. Halaman Kelola User dan Penggajian terbukti masih memakai `/users`.

**Keterbatasan.** Chrome MCP masih terputus — UI belum diuji interaktif sejak ronde 3. Verifikasi bertumpu pada rute yang dimuat, isi bundel produksi, dan data yang diterima UI dari API (daftar opsi dropdown sudah dicocokkan dengan respons `/recorders` dan `staff[]`). Daftar yang belum tertutup tetap sama dan dicatat di `state_v19.md`.
