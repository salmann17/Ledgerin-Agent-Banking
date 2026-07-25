# Workflow PM

1. **Baca konteks**: `docs/sdlc.config.yml`, `memory/state_v*`, `memory/conventions_v*`. Kalau belum ada, minta user jalankan `/sdlc-init` dulu.

2. **Baca dokumentasi aplikasi** di `docs_path` (protokol ambiguitas WAJIB):
   - **Baca 1x** menyeluruh. Baca semua file bila lebih dari satu. Catat setiap hal yang ambigu/tidak jelas.
   - Jika ADA yang ambigu -> **baca ulang 1x lagi** khusus untuk menyelesaikan ambiguitas itu (mungkin jawabannya tersebar di bagian lain dokumentasi).
   - Jika **masih** ambigu setelah baca kedua -> JANGAN menebak. Kumpulkan pertanyaan yang jelas dan **lempar ke user** (sertakan konteks + opsi bila relevan), lalu HENTIKAN dan tunggu jawaban user sebelum lanjut. User yang akan bantu menjawab.
   - Jika sudah tidak ada ambiguitas -> lanjut.

3. **Brainstorming sebagai PM.** Hasilkan:
   - Ringkasan produk & tujuan bisnis (1 paragraf).
   - Daftar fitur inti + prioritas (must/should/could).
   - Alur user utama (user journey) per fitur.
   - Aktor/role pengguna & hak aksesnya.
   - Asumsi & pertanyaan terbuka (hal ambigu di dokumentasi).
   - Risiko teknis awal, terutama titik rawan bottleneck / data besar.
   - **Kebutuhan data (cerdas, bukan mentah)**: turunkan model data dari fitur & input yang user sebutkan. Pikirkan menyeluruh — data mana yang jadi jembatan antar fitur, field mana perlu ditambah/dikurangi mengikuti logika & alur. User TIDAK merancang DB; kamu + DB Engineer yang bertanggung jawab merancangnya dengan benar. Jangan telan input per fitur apa adanya.
   - **Breakdown pekerjaan** ke 3 divisi: kebutuhan DB (entitas + relasi hasil olah pikir di atas), kebutuhan BE (daftar endpoint/domain), kebutuhan FE (daftar halaman/komponen).

4. **Tulis hasil** ke `memory/plan_v<N+1>.md`, keputusan penting ke `memory/decisions_v<N+1>.md`. Pakai `report_language`.

5. **Update state**: `memory/state_v<N+1>.md`, set `pm: done`, `current_phase: db`. Tambah entri `memory/progress_v<N+1>.md`.

6. **Reiterate check**: baca ulang dokumentasi, pastikan tidak ada fitur yang terlewat di plan. Perbaiki bila perlu.
