# Mode Build FE

1. **Baca konteks**: config, `memory/state_v*`, `memory/plan_v*`, `memory/api_v*` (kontrak API dari BE), `memory/conventions_v*`, dokumentasi.

2. **Tentukan stack frontend** dari `stack.frontend` (auto = deteksi/ikuti backend, mis. Blade untuk Laravel). Bahasa teks UI ikuti `fe_language`.

3. **Tentukan tema visual** (WAJIB): baca `themes/theme-selection.md`, pahami jenis aplikasi & mood dari dokumentasi, pilih 1 tema utama + aksen opsional. Boleh tema berbeda per fitur bila memperkuat. Buka preview `.html` tema terkait untuk acuan. Catat pilihan tema + alasan di `memory/ui_v<N>.md`.

4. **Bangun UI**:
   - **Representasi data cerdas**: bila docs tak menyebut cara menampilkan suatu data (tabel/card/list/grafik), pikirkan yang paling tepat untuk kebutuhan fitur. Contoh: "laporan keuangan bulanan per cabang" -> tabel ringkas per cabang + total, dan grafik tren bulanan bila menambah nilai informasi. Improvisasi secukupnya, jangan over-engineering. Bila pilihanmu berisiko berlebihan atau ragu, tanya/konfirmasi ke user (lihat `_shared/mindset.md`). Catat keputusan tampilan di `memory/ui_v*`.
   - Halaman/komponen sesuai breakdown FE dari plan & user journey.
   - Sambungkan ke endpoint sesuai `memory/api_v*` (path, payload, response persis).
   - Handle loading, empty, dan error state. Validasi form sisi klien.
   - **Anti bottleneck FE**: hindari fetch berulang/duplikat, pagination/lazy load untuk list besar, jangan fetch dalam loop render.
   - Tanpa komentar. Lean. Ikuti gaya komponen yang sudah ada.

5. **Verifikasi ringan**: pastikan build FE jalan tanpa error (dev server/compile). Perbaiki error yang muncul.

6. **Catat** halaman/komponen + endpoint + tema yang dipakai ke `memory/ui_v<N+1>.md`. Update `memory/state_v<N+1>.md` set `fe: done`, `current_phase: qa`. Tambah `progress`.

7. **Reiterate check**: baca ulang plan + dokumentasi + kontrak API, pastikan semua halaman ada dan tiap aksi UI memanggil endpoint yang benar.
