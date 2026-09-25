# SDLC State (v20)

current_phase: selesai
mode: manual

| fase | status |
|------|--------|
| pm   | done |
| db   | done |
| be   | done |
| fe   | done |
| qa   | **passed** |

Laporan akhir: **`memory/qa_report_v1.md`**

## Revisi terbuka
Tidak ada. Seluruh 24 temuan dari lima ronde berstatus `resolved`.

## Acuan terbaru tiap divisi

| divisi | acuan |
|---|---|
| PM | `memory/plan_v2.md` |
| DB | `memory/schema_v2.md` |
| BE | `memory/api_v5.md` |
| FE | `memory/ui_v5.md` |
| QA | `memory/qa_report_v1.md` |

## Ringkasan lima ronde QA

| ronde | temuan |
|---|---|
| 1 | 12 (BE 7, FE 5) |
| 2 | 9 (DB 3 termasuk 1 blocker, BE 5, FE 1) |
| 3 | 2 minor (BE 1, FE 1) |
| 4 | 1 minor (BE 1) |
| 5 | **0** |

Temuan terberat sepanjang proyek:
- **blocker DB** — seeder penggajian bentrok setiap tanggal ≥ 22, membuat seeder 19–24 tidak pernah jalan sehingga saldo kosong total
- **kebocoran permission baca** — owner mencabut izin "lihat profit", UI menurut, tapi API tetap mengirim seluruh angka ke pemegang token mana pun
- **satu dokumen dua angka** — pindah saldo ber-admin tampil 100.000 di halaman Pindah Saldo tapi 105.000 di halaman Transaksi
- **outlet ber-3-bank terkunci ke satu bank** (temuan mandiri DB) — ada sejak seeder pertama, tersembunyi karena volume data rendah

## Satu rekomendasi sebelum rilis

Server Chrome MCP terputus sejak ronde 3, jadi UI tidak diuji interaktif pada ronde 3–5. QA memverifikasi bahwa **ketujuh file yang menentukan area browser byte-identik** dengan commit `6eec4fc` yang diuji di browser pada ronde 2, dan 8 file yang berubah sejak itu tidak menambahkan kelas teks gelap atau perubahan gaya apa pun.

Tetap disarankan **satu ronde asap di browser sebelum rilis ke pengguna nyata**: pandangi kontras, buka tiap modal, cetak satu struk, dan coba admin otomatis mengisi sendiri saat mengetik nominal. Bukan karena ada indikasi masalah — melainkan karena hal-hal itu hanya bisa dinilai mata manusia. Rinciannya di `qa_report_v1.md` bagian 4.

## Menunggu keputusan user

`docs/sdlc.config.yml` masih menulis `fe_theme: neumorphism+modern-gradient+glassmorphism+fintech-style`, sudah tidak sesuai arahan terakhir user (fintech dominan, gradasi minimal, tabel kaca). File itu kontrak format dengan user, jadi tidak diubah sepihak.

## Cara menjalankan
```
docker compose up -d
bash db/apply.sh --reset --seed
cd backend && PORT=8080 DATABASE_URL="postgres://postgres:postgres@127.0.0.1:55432/ledgerin?sslmode=disable" go run ./cmd/api
cd frontend && NEXT_PUBLIC_API_URL=http://localhost:8080/api npm run build && npx next start -p 3000
```
Login demo: `budi@agenjaya.id` / `password123`. Semua user seeder memakai password sama. Seeding ~25–50 detik (~8.600 transaksi).

Catatan lingkungan yang berulang memakan waktu selama proyek:
- Docker Desktop bisa mati sendiri; container `ledgerin-db` bisa berstatus `Exited`. Nyalakan Docker Desktop lalu `docker compose up -d`.
- Pastikan port 8080 dan 3000 bebas sebelum menjalankan API/FE. Proses lama yang masih hidup membuat `go run` / `next start` gagal **diam-diam** sementara request tetap dilayani binary lama — ini dua kali hampir membuat verifikasi salah.
- Beri `< /dev/null` pada `docker exec -i` di dalam skrip; tanpa itu ia menelan stdin skrip.
- Seluruh tanggal seeder relatif terhadap waktu seeding — seed ulang sebelum menguji filter tanggal.
- Skrip uji panjang sebaiknya ditulis ke file `.py` lalu dijalankan, bukan heredoc inline.

## Aturan yang harus dijaga bila proyek dilanjutkan

- **Seeder**: outlet dipilih `n % 3`, jadi setiap pembagian lain wajib koprima terhadap 3 atau memakai `n / 3`. Melanggarnya menghasilkan data yang tampak wajar tapi timpang — sudah dua kali terjadi. Rinciannya di `schema_v2.md`.
- **Query daftar transaksi**: JOIN tabel detail harus di luar CTE `page`, bukan di dalamnya. Kalau di dalam, planner memproses seluruh riwayat outlet sebelum `LIMIT`.
- **Dropdown**: filter "siapa yang mencatat" pakai `/outlets/{id}/recorders`; daftar "siapa pegawai outlet" pakai `/outlets/{id}/users`. Jangan tukar — `/users` tidak digerbangi role dan membawa email/username/whatsapp.
- **Gating angka di FE**: BE menutup field dengan menolkan, bukan menghapus. Jangan mengganti gating `can()` dengan pengecekan `=== 0`; nol juga nilai data yang sah.
