# SDLC State (v17)

current_phase: revisi BE → FE (dipicu QA ronde 4)
mode: manual

| fase | status | catatan |
|------|--------|---------|
| pm   | done | acuan: `plan_v2.md` |
| db   | done | tidak ada temuan sejak ronde 2. Acuan: `memory/schema_v2.md` |
| be   | **revisi** | 1 temuan **minor** → `revisi/BE/laporan_v7.md` |
| fe   | done | tidak ada temuan baru. Acuan: `memory/ui_v4.md` |
| qa   | ronde 4 selesai | seluruh temuan ronde 3 terbukti sembuh |

## Revisi terbuka — satu, minor

**BE** (`revisi/BE/laporan_v7.md`)
1. minor — dropdown pegawai (kartu cabang dashboard `staff[]` dan `GET /outlets/{id}/users`) hanya memuat user ber-`outlet_id` terisi, sehingga owner/supervisor yang mencatat transaksi di suatu outlet tidak pernah bisa dipilih di filter. Akibatnya jumlah per pegawai tidak pernah sama dengan "Semua pegawai". **Filter BE-nya sendiri benar** (`user_id=9` mengembalikan angka yang tepat) — yang kurang hanya daftar pilihan.

   Perlu perhatian: `GET /outlets/{id}/users` juga dipakai halaman Kelola User, jadi daftar untuk **filter** sebaiknya dipisah dari daftar untuk **manajemen**. FE tinggal mengganti sumber data setelah BE menyediakan.

Boleh ditutup dengan alasan tertulis bila BE memilih solusi label (ubah "Semua pegawai" jadi "Semua" + opsi eksplisit untuk pencatat non-pegawai).

## Hasil QA ronde 4

**Temuan ronde 3 terbukti sembuh.** `balances` akurat di kelima endpoint pemotong saldo — dicocokkan dengan saldo aktual, keenam kasus cocok persis termasuk pemulihan saat `paid → pending`. `total_salary` benar di `POST` dan `PUT /payrolls`. `POST /transactions` tidak berubah. KPI **Total Pengurangan** punya `hint="Nominal + biaya admin"` di bundel produksi, dan angkanya terbukti naik persis 203.000 untuk ambil saldo 200.000 + admin 3.000. Kartu Total Penambahan tetap tanpa hint, sesuai keputusan FE.

**Blocker seeder tetap mati** — seed ulang pada tanggal 25 (hari ≥ 22, kondisi yang dulu menggagalkan) jalan tuntas; periode gaji Agustus-paid / September-pending tanpa bentrok.

**Yang lulus tanpa temuan:** rumus `gross_profit` ketujuh jenis + arah mutasi + `cash_direction`; edit & hapus presisi (selisih nol); ketiga penanggung biaya pindah saldo; balancing; CRUD sumber dana termasuk urutan drag; pengeluaran; penggajian; hutang & pelanggan; struk; master bank; admin otomatis; 3 export dengan header periode tepat; pratinjau WA; isolasi tenant 12 endpoint semua 404; batas antar-outlet 4 role; seluruh permission tulis 403; permission baca 0 bocor di 4 titik; mode supervisor `central` ⇄ `per_outlet`; onboarding tenant baru dari nol; 26 endpoint GET semua 200; 8 input ngawur ditolak 4xx; rotasi refresh token; user nonaktif ditolak login.

**Integritas ledger setelah 22 dokumen uji:** 0 saldo negatif, 0 entry rusak, 0 selisih cache vs ledger, 0 dokumen tanpa mutasi, 0 pelanggaran constraint. **Performa** 10–39 ms dengan ~8.600 transaksi; waktu datar di `per_page` 10/15/25/50 — tidak ada N+1.

**Profit bersih bulan berjalan: +Rp 5.451.000.**

## PENTING — keterbatasan pengujian yang masih terbuka

Server Chrome MCP terputus sejak QA ronde 3, jadi **UI belum diuji interaktif selama tiga ronde**. Yang masih bersandar pada hasil ronde 2:
- kontras teks di seluruh halaman (pernah jadi keluhan langsung user)
- perilaku modal tambah/edit di semua halaman
- admin otomatis terisi sendiri saat mengetik nominal (dievaluasi di browser, tidak bisa diuji lewat HTTP)
- pratinjau struk thermal 80mm & unggah logo
- responsif layar kecil dan scroll horizontal tabel

Verifikasi FE ronde ini terbatas pada 20 rute dimuat 200 dan isi bundel produksi di `.next/static/chunks`. **Ronde khusus dengan alat browser sangat disarankan sebelum produk dinyatakan siap.**

## Cara menjalankan
```
docker compose up -d
bash db/apply.sh --reset --seed
cd backend && PORT=8080 DATABASE_URL="postgres://postgres:postgres@127.0.0.1:55432/ledgerin?sslmode=disable" go run ./cmd/api
cd frontend && NEXT_PUBLIC_API_URL=http://localhost:8080/api npm run build && npx next start -p 3000
```
Login demo: `budi@agenjaya.id` / `password123`. Seeding ~25–50 detik.

Catatan lingkungan yang berulang memakan waktu:
- Docker Desktop bisa mati sendiri; container `ledgerin-db` bisa berstatus `Exited`. Nyalakan Docker Desktop lalu `docker compose up -d`.
- Pastikan port 8080 dan 3000 bebas. Proses lama yang masih hidup membuat `go run` / `next start` gagal diam-diam sementara request dilayani binary lama.
- Beri `< /dev/null` pada `docker exec -i` di dalam skrip; tanpa itu ia menelan stdin skrip.
- Seluruh tanggal seeder relatif terhadap waktu seeding — seed ulang sebelum menguji filter tanggal.
- Skrip uji panjang sebaiknya ditulis ke file `.py` lalu dijalankan, bukan heredoc inline; quoting shell mudah pecah pada `%d`, tanda kutip, dan `(!!)`.

## Catatan
- Database dalam kondisi seed bersih: 0 saldo negatif, 0 dokumen void, 0 entry rusak, ~8.600 transaksi.
- `docs/sdlc.config.yml` masih menulis `fe_theme: neumorphism+modern-gradient+glassmorphism+fintech-style`, sudah tidak sesuai arahan terakhir user. Masih menunggu keputusan user.
