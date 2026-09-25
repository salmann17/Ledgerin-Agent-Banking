# SDLC State (v15)

current_phase: revisi FE (BE selesai)
mode: manual

| fase | status | catatan |
|------|--------|---------|
| pm   | done | acuan: `plan_v2.md` |
| db   | done | tidak ada temuan di ronde 3. Acuan: `memory/schema_v2.md` |
| be   | **done** | 1 temuan selesai → `revisi/BE/laporan_v6.md`. Kontrak: **`memory/api_v4.md`** |
| fe   | **revisi** | 1 temuan minor → `revisi/FE/laporan_v5.md`. **Langkah berikutnya.** |
| qa   | menunggu | uji ulang seluruh F1–F19 setelah FE beres |

## Revisi terbuka

**FE** (`revisi/FE/laporan_v5.md`)
1. minor — KPI "Total Pengurangan" di `/ambil-saldo` menjumlahkan nominal + admin, sementara kolom Nominal di tabel hanya nominal. **Angkanya benar** dan sesuai `docs/ledgerin.md` baris 99; yang kurang hanya `hint` penjelas seperti yang sudah dipakai kartu Balancing di sebelahnya. Saran: `hint="Termasuk biaya admin"`.

Boleh ditutup dengan alasan tertulis bila FE menilai label sekarang sudah cukup jelas karena kolom Admin tampil bersebelahan.

**Opsional, bukan temuan** (dari `revisi/BE/laporan_v6.md`): FE boleh memakai field baru `balances` untuk menghemat satu request refetch tiap simpan di halaman pengeluaran, hutang, dan penggajian. Tidak wajib — refetch yang ada tetap berfungsi.

## Yang berubah di fase BE (ronde ini)

Endpoint yang memotong saldo kini mengembalikan **`balances`** berisi saldo berjalan platform terdampak, memenuhi `plan_v2.md` §7: `POST`/`PUT /expenses`, `POST /debts`, `POST /debts/{id}/payment`, dan `PATCH /payrolls/{id}/status` (kedua arah). `POST`/`PUT /payrolls` kini menyertakan `total_salary`.

Keputusan desain yang perlu diingat: dipakai `balances` dan **bukan** `entries` karena `ledger.Void` menulis mutasi pembalik ke dokumen yang sama — untuk pembatalan, `entries` berisi mutasi asli dan pembaliknya sekaligus sehingga FE harus menebak mana yang terbaru. `POST /transactions` tidak diubah.

`fundingSnapshots` mengembalikan array kosong bila query saldonya gagal, bukan `500`. Penulisan sudah ter-commit pada titik itu; membalas error akan membuat pengguna menyimpan ulang dan mencatat pengeluaran dua kali.

## Yang sudah terbukti benar (jangan diutak-atik)
- Seluruh temuan QA ronde 2 sembuh dan diverifikasi ulang di ronde 3: permission baca ditegakkan server (0 bocor), nominal dokumen non-transaksi benar, `cash_direction` tepat di 7 jenis, omset tanpa operasional, penggajian owner+supervisor.
- Rumus `gross_profit` ketujuh jenis + arah mutasi; edit (id berubah, dokumen lama ter-void) & hapus (selisih nol).
- Ketiga penanggung biaya pindah saldo; balancing; CRUD sumber dana termasuk urutan drag.
- Isolasi tenant 12 endpoint semua 404; batas antar-outlet 4 role; mode supervisor `central` ⇄ `per_outlet`.
- Onboarding tenant baru dari nol; filter pegawai pada kartu cabang; 3 export dengan header periode tepat; pratinjau WA.
- 26 endpoint GET semua 200 tanpa 500; input ngawur ditolak 4xx; rotasi refresh token; user nonaktif tidak bisa login.
- Performa 8–44 ms dengan ~8.600 transaksi; tidak ada N+1.

## PENTING — keterbatasan pengujian yang masih terbuka

Server Chrome MCP terputus sejak QA ronde 3, jadi **UI belum diuji interaktif**. Yang masih bersandar pada hasil ronde 2 dan perlu ditutup begitu alat browser tersedia:
- kontras teks di seluruh halaman (pernah jadi keluhan langsung user)
- perilaku modal tambah/edit di semua halaman
- admin otomatis terisi sendiri saat mengetik nominal (dievaluasi di browser)
- pratinjau struk thermal 80mm & unggah logo
- responsif layar kecil dan scroll horizontal tabel

## Cara menjalankan
```
docker compose up -d
bash db/apply.sh --reset --seed
cd backend && PORT=8080 DATABASE_URL="postgres://postgres:postgres@127.0.0.1:55432/ledgerin?sslmode=disable" go run ./cmd/api
cd frontend && NEXT_PUBLIC_API_URL=http://localhost:8080/api npm run build && npx next start -p 3000
```
Login demo: `budi@agenjaya.id` / `password123`. Seeding ~25–50 detik.

Bila Docker Desktop mati, nyalakan `C:\Program Files\Docker\Docker\Docker Desktop.exe` lalu tunggu engine siap. Pastikan port 8080 dan 3000 bebas sebelum menjalankan API/FE. Saat menulis skrip uji, beri `< /dev/null` pada `docker exec -i` — tanpa itu ia menelan stdin skrip dan perintah berikutnya gagal diam-diam.

## Catatan
- Database dalam kondisi seed bersih: 0 saldo negatif, 0 dokumen void, 0 entry rusak.
- `docs/sdlc.config.yml` masih menulis `fe_theme: neumorphism+modern-gradient+glassmorphism+fintech-style`, sudah tidak sesuai arahan terakhir user. Masih menunggu keputusan user.
