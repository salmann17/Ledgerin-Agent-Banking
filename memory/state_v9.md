# SDLC State (v9)

current_phase: qa (uji ulang ronde 2)
mode: manual

| fase | status  | catatan |
|------|---------|---------|
| pm   | done    | acuan: `plan_v2.md` |
| db   | done    | 23 struktur + 21 seeder, jalan lewat `docker compose` + `db/apply.sh`. Acuan: `schema_v1.md` |
| be   | done    | 7 temuan QA ronde 1 selesai → `revisi/BE/laporan_v2.md`. Kontrak: **`memory/api_v2.md`** |
| fe   | done    | 5 temuan QA + 2 temuan user selesai → `revisi/FE/laporan_v2.md`. Acuan: **`memory/ui_v2.md`** |
| qa   | menunggu | uji ulang **seluruh** F1–F19, bukan hanya area terdampak |

## Revisi terbuka
Tidak ada. Semua temuan ronde 1 berstatus `resolved`.

## Yang berubah sejak QA ronde 1

**BE** (`revisi/BE/laporan_v2.md`)
1. Transaksi sumber = tujuan ditolak `400` (berlaku juga pada `PUT`)
2. Aturan admin otomatis beririsan ditolak `422` (lingkup outlet + tx_type + transfer_kind, hanya aturan aktif, kecuali dirinya sendiri saat `PUT`)
3. Header periode export & pratinjau WA mengikuti rentang; tiap export tetap persis mengikuti contoh aslinya di `docs/`
4. Nama bulan Indonesia di export laporan digital
5. `Access-Control-Max-Age: 600` — request per perpindahan halaman turun dari 12 ke 6
6. `/dashboard/summary` dan `/dashboard/outlets` selalu berbentuk sama
7. **Base path `/api`** (bukan `/api/v1`)

**FE** (`revisi/FE/laporan_v2.md`)
1. Tambah/Perbarui/Hapus toko di Manajemen Toko & User — tenant baru tidak lagi terkunci
2. Empty state dashboard saat belum ada toko
3. Kartu cabang menghormati permission
4. Modal solid, tidak lagi tembus pandang
5. Aksi Edit di transaksi, pengeluaran, sumber dana, penggajian
6. **Perbaikan kontras** dari laporan user: token `--color-base` bertabrakan dengan utility `text-base` Tailwind v4 sehingga teks jadi hitam di tema gelap → diganti `--color-canvas`
7. Transaksi bersisi satu tidak lagi tampil `X → X`

## Titik uji yang perlu perhatian ekstra di ronde 2
- Alur onboarding tenant baru dari nol: register → dashboard kosong → tambah toko → tambah sumber dana → transaksi pertama.
- Semua halaman dicek ulang kontrasnya — tidak boleh ada teks gelap di tema gelap (lihat catatan jebakan token di `ui_v2.md`).
- Edit transaksi/pengeluaran/gaji: pastikan saldo terkoreksi tepat dan dokumen lama benar-benar di-void.
- Aturan admin otomatis: pastikan pesan `422` tampil di form, bukan gagal diam-diam.
- Regresi permission untuk staff dan supervisor `per_outlet`.

## Cara menjalankan
```
docker compose up -d
bash db/apply.sh --reset --seed
cd backend && PORT=8080 DATABASE_URL="postgres://postgres:postgres@127.0.0.1:55432/ledgerin?sslmode=disable" go run ./cmd/api
cd frontend && NEXT_PUBLIC_API_URL=http://localhost:8080/api npm run build && npx next start -p 3000
```
Login demo: `budi@agenjaya.id` / `password123`. Semua user seeder memakai password sama.

## Catatan
- Database sudah direset bersih setelah verifikasi revisi FE.
- Temuan realisme data seeder (profit bersih bulanan negatif karena volume transaksi seeder rendah dibanding beban gaji) masih terbuka untuk siklus revisi DB — di luar cakupan ronde ini.
- `docs/sdlc.config.yml` masih menulis `fe_theme: neumorphism+modern-gradient+glassmorphism+fintech-style`, sudah tidak sesuai arahan terakhir user. Menunggu keputusan user sebelum diubah.
