# SDLC State (v6)

current_phase: qa
mode: manual

| fase | status  | catatan |
|------|---------|---------|
| pm   | done    | acuan: `plan_v2.md` |
| db   | done    | 23 file struktur + 21 seeder. Database dev sekarang berjalan lewat `docker compose` (lihat README). Acuan: `schema_v1.md` |
| be   | done    | Go + chi + pgx, ~70 endpoint. Acuan FE: `api_v1.md` |
| fe   | done    | 22 halaman, tema fintech-dominan + aksen glass. Acuan: `ui_v1.md` |
| qa   | pending | |

## Revisi terbuka
(none)

## Permintaan user yang belum dikerjakan (dijadwalkan SETELAH QA)
- **BE — base path API**: user minta `/api` saja, bukan `/api/v1`. Ubah `r.Route("/api/v1", ...)` di `backend/internal/app/router.go`, `api_v1.md`, `.env.example`, dan `NEXT_PUBLIC_API_URL` di FE. User meminta ini dikerjakan setelah QA selesai, jadi QA masih menguji `/api/v1`.

## Cara menjalankan (untuk QA)
```
docker compose up -d                 # PostgreSQL 16 di localhost:55432
bash db/apply.sh --reset --seed      # struktur + data demo
cd backend && PORT=8080 DATABASE_URL="postgres://postgres:postgres@127.0.0.1:55432/ledgerin?sslmode=disable" go run ./cmd/api
cd frontend && NEXT_PUBLIC_API_URL=http://localhost:8080/api/v1 npm run build && npx next start -p 3000
```
Login demo: `budi@agenjaya.id` / `password123` (owner). Semua user seeder memakai password yang sama.

## Catatan untuk QA
- Data seeder sekarang **relatif terhadap hari ini** (rentang ± 44 hari terakhir), bukan tanggal mati. Konsekuensi: bila QA dijalankan pada tanggal 1–2 sebuah bulan, dashboard default (bulan berjalan) wajar terlihat kosong — pilih bulan sebelumnya untuk melihat data. Ini perilaku benar, bukan bug.
- Perilaku yang disengaja, bukan bug: baris bertanggal mundur bisa tampak tidak urut pada kolom saldo (D17); dokumen `void` tidak muncul di daftar; pengeluaran mengurangi aset cash **dan** profit bersih sekaligus.
- **Temuan realisme data seeder yang perlu diputuskan (bukan cacat kode):** dengan 120 transaksi/44 hari, profit kotor bulanan (± Rp 500 rb) jauh di bawah beban gaji + pengeluaran (± Rp 14 jt), sehingga profit bersih di dashboard tampil negatif. Percobaan menaikkan volume ke 5.500 transaksi menunjukkan model seeder belum berkelanjutan: saldo `pulsa_server` dan `ewallet` hanya pernah berkurang (tidak ada isi ulang proporsional), dan tipe transaksi terkorelasi dengan outlet/bank saat modulus diubah — keduanya membuat saldo minus. Perbaikan yang benar adalah menambah seri `balance_transfer`/`balance_adjustment` proporsional di seeder; diserahkan ke siklus revisi DB.
