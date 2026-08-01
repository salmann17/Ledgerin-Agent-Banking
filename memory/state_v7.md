# SDLC State (v7)

current_phase: revisi (BE → FE → QA cek ulang)
mode: manual

| fase | status  | catatan |
|------|---------|---------|
| pm   | done    | acuan: `plan_v2.md` |
| db   | done    | 23 struktur + 21 seeder, jalan lewat `docker compose` + `db/apply.sh`. Acuan: `schema_v1.md` |
| be   | revisi  | 7 temuan terbuka → `revisi/BE/laporan_v1.md` |
| fe   | revisi  | 5 temuan terbuka → `revisi/FE/laporan_v1.md` |
| qa   | ronde 1 selesai | seluruh F1–F19 diuji; menunggu perbaikan BE lalu FE |

## Revisi terbuka

**BE — `revisi/BE/laporan_v1.md`**
1. (major) transaksi dengan sumber dana = tujuan dana diterima → nominal fiktif di buku
2. (major) aturan admin otomatis boleh tumpang tindih/duplikat → nominal admin tidak deterministik
3. (minor) header periode export transaksi/cashflow & pratinjau WA hanya menampilkan tanggal awal
4. (minor) nama bulan berbahasa Inggris di export laporan digital
5. (minor) preflight CORS berulang tiap request (tak ada `Access-Control-Max-Age`)
6. (minor) bentuk respons `/dashboard/summary` berbeda saat tenant belum punya outlet
7. (permintaan user) base path `/api/v1` → `/api`

**FE — `revisi/FE/laporan_v1.md`**
1. (blocker) tenant baru tidak bisa membuat toko pertama dari UI — produk tak terpakai untuk user baru
2. (major) dashboard tenant tanpa toko kosong melompong tanpa empty state
3. (major) kartu per cabang membocorkan profit/pengeluaran ke pegawai yang izinnya dicabut
4. (major) modal tembus pandang, tulisan bertumpuk dengan isi halaman di belakangnya
5. (major) aksi "Edit" hilang di transaksi, pengeluaran, sumber dana, penggajian

## Urutan kerja berikutnya
1. `/be` — perbaiki 7 temuan, tulis `revisi/BE/laporan_v2.md` dengan `status: resolved`.
2. `/fe` — perbaiki 5 temuan **setelah BE selesai** (Temuan FE 2 bergantung pada BE Temuan 6; base path baru `/api` dari BE Temuan 7 juga harus diikuti FE), tulis `revisi/FE/laporan_v2.md`.
3. `/qa` — uji ulang **seluruh** F1–F19, bukan hanya area terdampak.

## Yang sudah terbukti benar (tidak perlu diuji ulang dari nol, tapi tetap masuk regresi)
- Arah mutasi seluruh 7 jenis transaksi cocok dengan kontrak D28, dicek silang ke SQL.
- Void mengembalikan saldo persis; edit menghasilkan dokumen baru (D27); dokumen `void` tidak muncul di daftar.
- Pindah saldo internal & lintas cabang, penanggung operasional sender/receiver/none (D7).
- Pengeluaran, hutang, dan penggajian semuanya bermuara ke tabel `expenses` (D16) — saldo kembali saat hutang lunas / gaji dikembalikan ke pending.
- Rumus dashboard (omset, profit kotor, pot bank+ops, profit, pengeluaran, profit bersih, aset) cocok dengan hitungan SQL manual.
- Isolasi tenant (404), cakupan outlet pegawai (403), cakupan supervisor per_outlet (403), pencabutan permission menutup aksi di BE.
- Tidak ada N+1: 6 endpoint unik per halaman transaksi, `entries` menyatu dalam respons daftar, agregat dashboard satu query `GROUP BY`.
- Pagination `per_page` adalah whitelist 10/15/25/50 — cocok dengan pilihan di UI, bukan bug.

## Cara menjalankan
```
docker compose up -d
bash db/apply.sh --reset --seed
cd backend && PORT=8080 DATABASE_URL="postgres://postgres:postgres@127.0.0.1:55432/ledgerin?sslmode=disable" go run ./cmd/api
cd frontend && NEXT_PUBLIC_API_URL=http://localhost:8080/api/v1 npm run build && npx next start -p 3000
```
Login demo: `budi@agenjaya.id` / `password123`. Semua user seeder memakai password sama.

## Catatan
- Data uji QA (outlet "QA Outlet Uji", user `qa.pegawai@…`, tenant `QA Usaha Baru`, beberapa transaksi TRX-000121…132) masih ada di database. Jalankan `bash db/apply.sh --reset --seed` sebelum ronde uji berikutnya.
- Temuan realisme data seeder dari fase FE (profit bersih bulanan negatif) masih terbuka dan diserahkan ke siklus revisi DB — bukan bagian ronde ini.
