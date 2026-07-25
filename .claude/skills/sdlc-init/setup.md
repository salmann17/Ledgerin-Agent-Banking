# Langkah Inisiasi

1. **Deteksi dokumentasi.** Cari dokumentasi aplikasi user. Prioritas: folder `docs/`, lalu `*.md` di root (README, SPEC, PRD, dokumentasi). Jika tidak ada dokumentasi sama sekali, HENTIKAN dan minta user membuat/menunjuk file dokumentasi dulu — jangan mengarang requirement.

2. **Deteksi stack** dari repo (composer.json = Laravel/PHP, package.json = Node, requirements.txt/pyproject = Python, go.mod = Go, dst) dan dari isi dokumentasi. Catat hasilnya.

3. **Buat struktur folder** di project aktif (jangan timpa yang sudah ada):
   - `docs/` (biarkan isi user apa adanya)
   - `db/`
   - `memory/`
   - `revisi/BE/`
   - `revisi/FE/`

4. **Buat `docs/sdlc.config.yml`** kalau belum ada (template di `templates.md`). Isi `stack` dengan hasil deteksi langkah 2 kalau yakin; kalau ragu biarkan `auto`. Jika config sudah ada, JANGAN timpa.

5. **Buat `memory/conventions_v1.md`** — salin isi `_shared/conventions.md`.

6. **Buat `memory/state_v1.md`** — template di `templates.md`, semua fase `pending`, `current_phase: pm`.

7. **Buat `memory/progress_v1.md`** — satu entri: tanggal + "SDLC diinisiasi, stack terdeteksi: ...".

8. **Ringkas ke user**: dokumentasi ditemukan, stack terdeteksi, mode, langkah berikutnya.
