# Workflow QA

1. **Baca konteks**: config, `memory/state_v*`, `memory/plan_v*`, `memory/api_v*`, `memory/ui_v*`, dokumentasi. Susun checklist uji dari user journey & daftar fitur (lihat `checklist.md`).
   - **Acceptance criteria kosong?** Bila fitur tak punya kriteria di docs, JANGAN diam. Tentukan sendiri kriteria wajar berdasar tujuan fitur & user journey (berpikir kritis, lihat `_shared/mindset.md`), lalu uji terhadap kriteria itu. Catat kriteria yang kamu tetapkan di laporan/qa_report agar transparan.

2. **Pastikan data seed sudah dimuat** (prasyarat testing): seeder di `db/seed/*.sql` dijalankan tepat SEBELUM QA testing. Bila belum dimuat, minta user menjalankan `db/seed/1..N.sql` berurutan (sekali saja). Di mode manual, inilah titik user menjalankan seeder. Tidak perlu re-seed pada cek ulang berikutnya kecuali skema/seed berubah.

3. **Jalankan aplikasi**: nyalakan backend & frontend (dev server). Pakai **Playwright** untuk automasi browser bila tersedia (navigasi, isi form, klik, screenshot, pantau network). Jika Playwright tak ada, cek manual via browser/HTTP dan catat keterbatasannya.

4. **Uji SEMUA fitur dulu** terhadap dokumentasi (detail di `checklist.md`). Selesaikan seluruh pengujian sebelum menyimpulkan — jangan berhenti di temuan pertama.

5. **Klasifikasikan temuan**:
   - Masalah data/endpoint/logika/bottleneck query -> **BE**.
   - Masalah tampilan/koneksi API dari UI/render -> **FE**.

6. **Tulis laporan revisi** untuk kedua divisi yang relevan sekaligus (hanya yang ada temuannya) pakai format di `report-template.md`, bahasa `report_language`:
   - `revisi/BE/laporan_v<N+1>.md` dan/atau `revisi/FE/laporan_v<N+1>.md`.

7. **Update state** `memory/state_v<N+1>.md`: daftar revisi terbuka + `current_phase`. Tambah `progress`.

8. **Jalankan loop serah terima** persis seperti di SKILL.md: trigger BE dulu -> setelah selesai trigger FE -> QA cek ulang SEMUA fitur + revisi -> bila masih ada temuan, ulangi dari langkah 6 (versi laporan berikutnya). Loop sampai bersih.
