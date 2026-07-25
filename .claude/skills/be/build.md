# Mode Build BE

1. **Baca konteks**: config, `memory/state_v*`, `memory/plan_v*`, `memory/schema_v*`, `memory/conventions_v*`, dokumentasi.

2. **Tentukan stack backend** dari `stack.backend` (auto = deteksi dari repo). Ikuti idiom framework tersebut.

3. **Bangun backend**:
   - Model/entity memetakan skema DB (nama kolom persis dari `memory/schema_v*`).
   - Endpoint sesuai breakdown BE dari plan: validasi input, otorisasi per role, response konsisten.
   - **Anti N+1 wajib**: eager loading relasi (with/include/JOIN). Tidak ada query di dalam loop. Pagination untuk list besar.
   - Error handling rapi, status code benar.
   - Tanpa komentar. Lean.

4. **Verifikasi ringan**: jalankan linter/test yang ada atau nyalakan server untuk pastikan boot tanpa error. Minimal pastikan tidak ada error sintaks.

5. **Catat** endpoint ke `memory/api_v<N+1>.md` (method, path, payload, response) — kontrak untuk FE. Update `memory/state_v<N+1>.md` set `be: done`, `current_phase: fe`. Tambah `progress`.

6. **Reiterate check**: baca ulang plan + dokumentasi + schema, pastikan semua endpoint ada dan sesuai kontrak.
