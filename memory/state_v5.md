# SDLC State (v5)

current_phase: fe
mode: manual

| fase | status  | catatan |
|------|---------|---------|
| pm   | done    | acuan: `plan_v2.md` |
| db   | done    | 23 file struktur + 21 seeder, teruji di PostgreSQL 16. Acuan: `schema_v1.md` |
| be   | done    | Go + chi + pgx, ~70 endpoint, build/vet/gofmt bersih, teruji end-to-end terhadap DB ber-seeder. Acuan FE: `api_v1.md` |
| fe   | pending | |
| qa   | pending | |

## Revisi terbuka
(none)

## Catatan untuk fase FE
- Kontrak endpoint & bentuk response: **`memory/api_v1.md`**. Jangan menebak dari plan.
- Keputusan yang mengikat FE: login pakai **email**; `permissions` map dari `GET /me` untuk mengunci menu; admin otomatis dihitung **di browser** dari `GET /outlets/{id}/auto-admin-rules`; edit transaksi menghasilkan **id dokumen baru** (D27); memilih penanggung operasional "tidak ada" mengunci admin ke 0 (D7).
- Angka & rumus ambil dari respons BE (D14). FE hanya menghitung auto-admin dan pratinjau total gaji.
- `decisions_v1/v2` sudah usang untuk hal yang tumpang tindih — pakai `decisions_v3.md`.

## Catatan untuk QA
- Seeder DB belum dijalankan user. Saat QA, jalankan `db/seed/` lalu **isi ulang `password_hash`** semua user demo (masih placeholder) — algoritma yang dipakai BE adalah bcrypt.
- Perilaku yang disengaja, bukan bug: baris bertanggal mundur bisa tampak tidak urut pada kolom saldo (D17); dokumen `void` tidak muncul di daftar; pengeluaran mengurangi aset cash **dan** profit bersih sekaligus.
