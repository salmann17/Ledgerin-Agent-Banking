# Ledgerin — Agent Banking

SaaS multi-tenant untuk agen keuangan / laku pandai: mencatat transaksi, mengunci saldo tiap platform, dan menutup selisih kas.

## Menjalankan secara lokal

### 1. Database (Docker)

```bash
docker compose up -d              # PostgreSQL 16 di localhost:55432
bash db/apply.sh --seed           # struktur + data demo
```

Opsi `db/apply.sh`:

| Perintah | Efek |
|---|---|
| `bash db/apply.sh` | jalankan `db/script/` saja (struktur) |
| `bash db/apply.sh --seed` | struktur + `db/seed/` (data demo) |
| `bash db/apply.sh --reset --seed` | drop schema `public`, buat ulang, isi ulang |

Port host bisa diubah lewat `LEDGERIN_DB_PORT` bila 55432 bentrok.

### 2. Backend

```bash
cd backend
PORT=8080 \
DATABASE_URL="postgres://postgres:postgres@127.0.0.1:55432/ledgerin?sslmode=disable" \
JWT_SECRET="ganti-dengan-secret-acak" \
go run ./cmd/api
```

### 3. Frontend

```bash
cd frontend
npm install
NEXT_PUBLIC_API_URL=http://localhost:8080/api npm run build
npx next start -p 3000
```

`NEXT_PUBLIC_*` di-inline saat build, jadi variabel ini harus diisi **sebelum** `npm run build`, bukan saat start.

## Akun demo

Seluruh user seeder memakai password `password123`.

| Email | Peran |
|---|---|
| `budi@agenjaya.id` | owner |
| `eko@agenjaya.id` | staff |

Data seeder tersebar pada ± 44 hari terakhir relatif terhadap hari dijalankan.

## Struktur

```
db/script/   struktur tabel, satu file per tabel, dijalankan berurutan
db/seed/     data demo, satu file per tabel
backend/     Go 1.25 + chi + pgx/v5
frontend/    Next.js 16 App Router + Tailwind v4
docs/        dokumentasi produk & contoh export .xlsx
memory/      catatan SDLC (plan, decisions, schema, api, ui, state, progress)
revisi/      laporan revisi QA untuk BE / FE
```
