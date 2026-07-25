# Aturan Orkestrasi (dirujuk semua role)

## Baca konteks dulu (hemat token)
Sebelum bekerja, baca HANYA yang perlu:
- `docs/sdlc.config.yml` — sumber kebenaran alur.
- `memory/state_v<tertinggi>.md` — status fase terkini.
- File memory relevan untuk role-mu (plan/schema/api/ui) versi tertinggi.
- Dokumentasi di `docs_path`.
Jangan baca ulang seluruh history atau versi lama tanpa alasan.

## Mode alur (field `mode` di config)
- **manual**: setelah role selesai, HENTIKAN. Beri tahu user perintah berikutnya (`/db`, `/be`, dst).
- **auto**: setelah role selesai, langsung panggil skill fase berikutnya.
- **Pengecualian mutlak**: fase DB SELALU berhenti menunggu user menjalankan `db/script.sql` manual, walau mode `auto`.

## Urutan fase
`sdlc-init` -> `pm` -> `db` (stop manual) -> `be` -> `fe` -> `qa` -> (loop revisi bila perlu)

## Loop revisi (detail lengkap di qa/SKILL.md)
- QA cek SEMUA fitur dulu, baru menulis temuan ke `revisi/BE/` dan/atau `revisi/FE/` sekaligus.
- Urutan eksekusi: **BE dulu sampai resolved -> lalu FE -> QA cek ulang SEMUA fitur + revisi**.
- Jika masih ada temuan, ulangi dari pembuatan laporan revisi versi berikutnya. Loop sampai bersih.
- Trigger: auto -> panggil skill divisi/qa; manual -> minta user jalankan `/be`, `/fe`, `/qa`.

## Reiterate check (wajib tiap role sebelum serah terima)
Baca ulang dokumentasi + plan yang relevan, bandingkan dengan hasil kerjamu. Pastikan tidak ada requirement yang terlewat. Perbaiki bila ada gap sebelum lanjut.
