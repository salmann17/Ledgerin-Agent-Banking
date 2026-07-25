# Mode Revisi BE

1. Baca `revisi/BE/laporan_v<tertinggi>.md` dari QA. Pahami tiap temuan (bug, bottleneck, ketidaksesuaian).
2. Perbaiki **satu per satu**. Untuk temuan N+1/bottleneck, terapkan perbaikan konkret (eager load, index, query ulang) dan pastikan benar-benar hilang.
3. Tulis balasan `revisi/BE/laporan_v<N+1>.md`: status tiap temuan = `resolved` + ringkasan perbaikan.
4. Update `memory/state_v<N+1>.md` (hapus revisi BE dari daftar terbuka). Update `memory/api_v<N+1>.md` bila kontrak berubah. Tambah `progress`.
5. Reiterate check terhadap laporan: pastikan tak ada temuan tersisa.
