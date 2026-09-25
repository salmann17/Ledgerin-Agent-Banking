# SDLC State (v16)

current_phase: qa (uji ulang ronde 4)
mode: manual

| fase | status | catatan |
|------|--------|---------|
| pm   | done | acuan: `plan_v2.md` |
| db   | done | tidak ada temuan sejak ronde 2. Acuan: `memory/schema_v2.md` |
| be   | done | 1 temuan ronde 3 selesai → `revisi/BE/laporan_v6.md`. Kontrak: **`memory/api_v4.md`** |
| fe   | done | 1 temuan ronde 3 selesai → `revisi/FE/laporan_v6.md`. Acuan: **`memory/ui_v4.md`** |
| qa   | **menunggu** | uji ulang **seluruh** F1–F19 |

## Revisi terbuka
Tidak ada. Seluruh temuan QA ronde 3 berstatus `resolved`.

## Yang berubah sejak QA ronde 3

**BE** (`revisi/BE/laporan_v6.md`)
- Endpoint yang memotong saldo kini mengembalikan **`balances`** (saldo berjalan platform terdampak): `POST`/`PUT /expenses`, `POST /debts`, `POST /debts/{id}/payment`, `PATCH /payrolls/{id}/status` (kedua arah). Memenuhi `plan_v2.md` §7.
- `POST`/`PUT /payrolls` kini menyertakan `total_salary`.
- Dipilih `balances` dan **bukan** `entries` karena `ledger.Void` menulis mutasi pembalik ke dokumen yang sama — untuk pembatalan, `entries` berisi mutasi asli dan pembaliknya sekaligus sehingga FE harus menebak mana yang terbaru. `POST /transactions` tidak diubah.
- `fundingSnapshots` mengembalikan array kosong (bukan `500`) bila query saldo gagal, karena penulisan sudah ter-commit dan error akan memicu pengguna menyimpan ulang → pengeluaran tercatat dua kali.

**FE** (`revisi/FE/laporan_v6.md`)
- KPI **Total Pengurangan** di `/ambil-saldo` diberi `hint="Nominal + biaya admin"`. Diverifikasi: KPI naik persis 203.000 untuk ambil saldo nominal 200.000 + admin 3.000, cocok dengan mutasi ledger −203.000.
- Kartu **Total Penambahan** sengaja tanpa hint — tambah saldo tidak memakai admin dan BE menolak bila diisi.
- **`balances` diperiksa dan diputuskan tidak dipakai** karena tidak menghemat satu request pun: halaman Pengeluaran butuh daftar **lengkap** sumber dana untuk dropdown, sedangkan halaman Catat Hutang & Penggajian memanggilnya lazy saat modal dibuka sehingga memang tidak pernah refetch setelah simpan. Field tetap tersedia di kontrak bila nanti dibutuhkan.

## Titik uji yang perlu perhatian ekstra di ronde 4

- **`balances` pada lima endpoint BE** — cocokkan nilainya dengan `GET /outlets/{id}/funding-sources` setelah tiap operasi, termasuk arah pembatalan (`paid → pending`) yang harus memulihkan saldo.
- **`total_salary`** pada respons `POST`/`PUT /payrolls`.
- **KPI Total Pengurangan** di `/ambil-saldo` — pastikan hint tampil dan angkanya = Nominal + Admin dari tabel.
- Seluruh F1–F19 tetap wajib diuji ulang menyeluruh, bukan hanya area terdampak.

## PENTING — keterbatasan pengujian yang masih terbuka

Server Chrome MCP terputus sejak QA ronde 3, jadi **UI belum diuji interaktif** selama dua ronde. Yang masih bersandar pada hasil ronde 2:
- kontras teks di seluruh halaman (pernah jadi keluhan langsung user)
- perilaku modal tambah/edit di semua halaman
- admin otomatis terisi sendiri saat mengetik nominal (dievaluasi di browser, tidak bisa diuji lewat HTTP)
- pratinjau struk thermal 80mm & unggah logo
- responsif layar kecil dan scroll horizontal tabel

Begitu alat browser tersedia, ronde khusus untuk menutup daftar ini sangat disarankan sebelum produk dinyatakan siap.

## Cara menjalankan
```
docker compose up -d
bash db/apply.sh --reset --seed
cd backend && PORT=8080 DATABASE_URL="postgres://postgres:postgres@127.0.0.1:55432/ledgerin?sslmode=disable" go run ./cmd/api
cd frontend && NEXT_PUBLIC_API_URL=http://localhost:8080/api npm run build && npx next start -p 3000
```
Login demo: `budi@agenjaya.id` / `password123`. Seeding ~25–50 detik.

Catatan lingkungan yang sudah beberapa kali memakan waktu:
- Docker Desktop bisa mati sendiri; nyalakan `C:\Program Files\Docker\Docker\Docker Desktop.exe` lalu tunggu engine siap. Container `ledgerin-db` juga bisa berstatus `Exited` — jalankan `docker compose up -d`.
- Pastikan port 8080 dan 3000 bebas sebelum menjalankan API/FE. Proses lama yang masih hidup membuat `go run` / `next start` gagal diam-diam sementara request dilayani binary lama.
- Beri `< /dev/null` pada `docker exec -i` di dalam skrip; tanpa itu ia menelan stdin skrip dan perintah berikutnya gagal diam-diam.
- Seluruh tanggal seeder relatif terhadap waktu seeding. Bila database di-seed beberapa hari lalu, filter "hari ini" akan kosong — seed ulang sebelum menguji filter tanggal.

## Catatan
- Proses latar (API & FE) sempat dimatikan sistem karena memori kritis saat sesi idle. Itu bukan kegagalan produk; verifikasi kedua fase sudah selesai sebelum kejadian.
- `docs/sdlc.config.yml` masih menulis `fe_theme: neumorphism+modern-gradient+glassmorphism+fintech-style`, sudah tidak sesuai arahan terakhir user (fintech dominan, gradasi minimal). Masih menunggu keputusan user.
