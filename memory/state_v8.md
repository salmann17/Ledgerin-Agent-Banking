# SDLC State (v8)

current_phase: revisi FE
mode: manual

| fase | status  | catatan |
|------|---------|---------|
| pm   | done    | acuan: `plan_v2.md` |
| db   | done    | 23 struktur + 21 seeder, jalan lewat `docker compose` + `db/apply.sh`. Acuan: `schema_v1.md` |
| be   | done    | 7 temuan QA ronde 1 selesai → `revisi/BE/laporan_v2.md`. Kontrak baru: **`memory/api_v2.md`** |
| fe   | revisi  | 5 temuan terbuka → `revisi/FE/laporan_v1.md`, **plus** penyesuaian base path dari BE |
| qa   | menunggu | uji ulang seluruh F1–F19 setelah FE selesai |

## Revisi terbuka

**BE** — tidak ada. Semua `resolved` di `revisi/BE/laporan_v2.md`.

**FE — `revisi/FE/laporan_v1.md`**
1. (blocker) tenant baru tidak bisa membuat toko pertama dari UI
2. (major) dashboard tenant tanpa toko kosong melompong tanpa empty state
3. (major) kartu per cabang membocorkan profit/pengeluaran ke pegawai yang izinnya dicabut
4. (major) modal tembus pandang, tulisan bertumpuk dengan isi halaman
5. (major) aksi "Edit" hilang di transaksi, pengeluaran, sumber dana, penggajian

## WAJIB dikerjakan FE — akibat perubahan kontrak BE

**Base path API sekarang `/api`, bukan `/api/v1`.** Sampai ini disesuaikan, FE tidak bisa menghubungi API sama sekali. Yang harus diubah:
- `frontend/src/lib/api.ts` baris 1 — default `NEXT_PUBLIC_API_URL` → `http://localhost:8080/api`
- `frontend/src/app/(app)/struk/pengaturan/page.tsx` baris 64 — `API_URL.replace("/api/v1", "")` → `API_URL.replace("/api", "")`
- `frontend/.env.example`
- build ulang dengan `NEXT_PUBLIC_API_URL=http://localhost:8080/api` (variabel ini di-inline saat build, bukan saat start)

**`GET /dashboard/outlets` kini selalu objek**, termasuk saat kosong: `{period_from, period_to, outlets: []}` — sebelumnya array telanjang pada kasus kosong. `GET /dashboard/summary` juga selalu `{period_from, period_to, outlet_count, summary}`. Ini menyelesaikan sebagian Temuan FE 2.

Perubahan kontrak lain yang perlu ditangani UI-nya:
- `POST/PUT /transactions` bisa menolak `400` "sumber dana dan tujuan dana tidak boleh sama" — tampilkan pesannya, atau cegah di form.
- `POST/PUT /auto-admin-rules` bisa menolak `422` "rentang nominal beririsan dengan aturan aktif lain untuk jenis transaksi yang sama" — tampilkan pesannya di form aturan.

## Cara menjalankan
```
docker compose up -d
bash db/apply.sh --reset --seed
cd backend && PORT=8080 DATABASE_URL="postgres://postgres:postgres@127.0.0.1:55432/ledgerin?sslmode=disable" go run ./cmd/api
cd frontend && NEXT_PUBLIC_API_URL=http://localhost:8080/api npm run build && npx next start -p 3000
```
Login demo: `budi@agenjaya.id` / `password123`. Semua user seeder memakai password sama.

## Catatan
- Data uji regresi BE (beberapa TRX/PDS/ADJ/EXP baru, pelanggan "Regresi", tenant `Uji Bentuk Respons`) masih ada di database. Jalankan `bash db/apply.sh --reset --seed` sebelum QA ronde 2.
- Temuan realisme data seeder dari fase FE (profit bersih bulanan negatif karena volume transaksi seeder terlalu rendah dibanding beban gaji) masih terbuka untuk siklus revisi DB — di luar cakupan ronde ini.
- `docs/sdlc.config.yml` masih menulis `fe_theme: neumorphism+modern-gradient+glassmorphism+fintech-style`, sudah tidak sesuai arahan terakhir user. Menunggu keputusan user sebelum diubah.
