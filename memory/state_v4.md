# SDLC State (v4)

current_phase: be
mode: manual

| fase | status  | catatan |
|------|---------|---------|
| pm   | done    | acuan: `plan_v2.md` + `decisions_v2.md` |
| db   | done (script menunggu eksekusi manual; seeder ditunda sampai QA) | 23 file struktur + 21 seeder, sudah diuji penuh di PostgreSQL 16. Acuan BE: `schema_v1.md` |
| be   | pending | mulai setelah user menjalankan `db/script/1..23` di database-nya |
| fe   | pending | |
| qa   | pending | |

## Revisi terbuka
(none)

## Catatan penting untuk fase berikutnya
- Acuan tunggal nama tabel/kolom & arah mutasi: **`memory/schema_v1.md`**. Jangan menebak dari plan.
- `plan_v1.md` & `decisions_v1.md` usang — pakai versi v2.
- Keputusan DB baru yang mengikat BE: login pakai **email** (unik global, keputusan user), PK `BIGINT IDENTITY`, enum sebagai `VARCHAR + CHECK`, isolasi tenant lewat **composite FK** `(tenant_id, id)`, saldo negatif divalidasi BE (bukan constraint).
- `password_hash` seeder masih placeholder — BE menetapkan algoritma hashing lalu mengisi ulang sebelum QA.
- Seeder `ledger_entries` bernomor **24** (bukan 11) karena mutasi hanya bisa diturunkan setelah semua detail dokumen ada.
