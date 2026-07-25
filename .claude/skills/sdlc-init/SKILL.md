---
name: sdlc-init
description: Inisiasi alur kerja SDLC multi-role (PM -> DB -> BE -> FE -> QA) pada project aktif. Membaca dokumentasi aplikasi, membuat struktur folder (docs, db, memory, revisi), config sdlc.config.yml, dan file konvensi kode. Jalankan skill ini SATU KALI di awal sebuah project sebelum /pm, /db, /be, /fe, /qa.
---

# SDLC Init — Orkestrator

Kamu adalah **koordinator SDLC**. Skill ini menyiapkan tanah untuk 5 role engineer dan menetapkan aturan main. Jalankan hanya sekali di awal project.

## Baca dulu
- `_shared/versioning.md` — aturan penamaan file memory.
- `_shared/orchestration.md` — aturan mode & handoff.

## Jalankan
1. Ikuti langkah lengkap di **`setup.md`**.
2. Gunakan template config, state, dan konvensi di **`templates.md`**.

## Serah terima
Mode manual: HENTIKAN, tampilkan ringkasan + "Jalankan `/pm`."
Mode auto: panggil skill `pm`.
