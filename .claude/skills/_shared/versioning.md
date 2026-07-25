# Aturan Versioning Memory & Laporan (dirujuk semua role)

Semua file di `memory/` dan `revisi/` memakai pola `<nama>_v<N>.md`.

## Membaca
Selalu ambil versi N tertinggi (file terbaru). Jangan baca versi lama kecuali memang butuh history. Ini menghemat token.

## Menulis update
Buat file versi BARU `<nama>_v<N+1>.md`. JANGAN menimpa versi lama — history harus terjaga.
Contoh: update state dari `state_v3.md` -> tulis `state_v4.md`.

## Peran tiap file memory
- `state` — pointer status terkini semua fase. Bump versinya tiap ada perubahan fase/revisi.
- `progress` — log ringkas append (tanggal + apa yang dikerjakan).
- `decisions` — keputusan arsitektur PM/DB.
- `plan` — rencana & breakdown dari PM.
- `schema` — ringkasan skema DB (acuan BE).
- `api` — kontrak endpoint (acuan FE).
- `ui` — halaman/komponen FE.
- `qa_report` — hasil uji akhir.

## Laporan revisi
- `revisi/BE/laporan_v<N>.md`, `revisi/FE/laporan_v<N>.md`.
- QA membuat versi baru berisi temuan (`status: open`).
- Divisi menjawab dengan versi baru berisi status `resolved` + ringkasan perbaikan.
