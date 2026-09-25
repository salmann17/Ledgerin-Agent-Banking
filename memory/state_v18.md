# SDLC State (v18)

current_phase: revisi FE (BE selesai)
mode: manual

| fase | status | catatan |
|------|--------|---------|
| pm   | done | acuan: `plan_v2.md` |
| db   | done | tidak ada temuan sejak ronde 2. Acuan: `memory/schema_v2.md` |
| be   | **done** | 1 temuan ronde 4 selesai → `revisi/BE/laporan_v8.md`. Kontrak: **`memory/api_v5.md`** |
| fe   | **revisi** | 1 penyesuaian kontrak (satu baris). **Langkah berikutnya.** |
| qa   | menunggu | uji ulang seluruh F1–F19 setelah FE beres |

## Yang harus FE kerjakan — satu baris

Ganti sumber dropdown "Pegawai" di `src/app/(app)/transaksi/[outletId]/page.tsx`:
```
/outlets/${id}/users   ->   /outlets/${id}/recorders
```

**Opsional tapi disarankan:** pakai field `role` yang kini ada di tiap opsi untuk memberi label pada pencatat non-pegawai — `Budi Santoso (Pemilik)`, `Siti Rahmawati (Supervisor)`. Tanpa itu pemilik usaha muncul di daftar berjudul "Pegawai" tanpa penjelasan. Alternatif yang juga sah: ubah label opsi agregat dari "Semua pegawai" jadi "Semua".

**Kartu cabang dashboard tidak perlu disentuh** — kunci `staff` tetap sama, isinya saja yang melebar. Sudah sembuh otomatis.

## Yang berubah di fase BE (ronde ini)

Endpoint baru **`GET /outlets/{outletID}/recorders`** — daftar orang yang bisa muncul sebagai pencatat di outlet itu: staff/admin outlet + owner + supervisor yang mencakup outlet tersebut. Mengembalikan hanya `id`, `full_name`, `role`.

`staffByOutlet` diganti `recordersByOutlet` dengan cakupan yang sama, dipakai `GET /dashboard/outlets`. `userBriefOption` menambah `role`.

**Dua keputusan yang perlu diingat:**
1. Dipilih pendekatan "selalu sertakan owner + supervisor yang berhak", bukan "hanya yang punya aktivitas". Yang kedua menuntut `SELECT DISTINCT created_by FROM ledger_documents` — memindai seluruh dokumen outlet tiap kali dashboard dimuat, dan bebannya tumbuh seiring riwayat. Pendekatan yang dipilih hanya menyentuh tabel kecil, jadi waktunya konstan. Konsekuensinya owner bisa muncul walau belum pernah mencatat di outlet itu dan menghasilkan nol baris — perilaku wajar untuk filter, sama seperti staff nonaktif yang sudah lama begitu.
2. **`GET /outlets/{id}/users` sengaja TIDAK dilebarkan.** Endpoint itu tidak digerbangi role dan mengembalikan `email`, `username`, `whatsapp` — menambahkan owner ke sana akan membocorkan kontak pemilik usaha ke setiap kasir. Halaman Kelola User juga bergantung padanya.

## Yang sudah terbukti benar (jangan diutak-atik)
- Temuan QA ronde 2, 3, dan 4 semuanya sembuh dan diverifikasi ulang.
- Rumus `gross_profit` ketujuh jenis + arah mutasi + `cash_direction`; edit & hapus presisi (selisih nol).
- `balances` akurat di kelima endpoint pemotong saldo; `total_salary` di `POST`/`PUT /payrolls`.
- Permission baca ditegakkan server (0 bocor di 4 titik); seluruh permission tulis 403.
- Isolasi tenant 12 endpoint semua 404; batas antar-outlet 4 role; mode supervisor dua arah.
- Onboarding tenant baru dari nol; 3 export dengan header periode tepat; pratinjau WA.
- 27 endpoint GET semua 200 tanpa 500; input ngawur ditolak 4xx; rotasi refresh token.
- Performa 4–39 ms dengan ~8.600 transaksi; tidak ada N+1.

## PENTING — keterbatasan pengujian yang masih terbuka

Server Chrome MCP terputus sejak QA ronde 3, jadi **UI belum diuji interaktif selama tiga ronde**. Yang masih bersandar pada hasil ronde 2:
- kontras teks di seluruh halaman (pernah jadi keluhan langsung user)
- perilaku modal tambah/edit di semua halaman
- admin otomatis terisi sendiri saat mengetik nominal (dievaluasi di browser, tidak bisa diuji lewat HTTP)
- pratinjau struk thermal 80mm & unggah logo
- responsif layar kecil dan scroll horizontal tabel

Verifikasi FE sementara ini terbatas pada rute yang dimuat dan isi bundel produksi di `.next/static/chunks`. **Ronde khusus dengan alat browser sangat disarankan sebelum produk dinyatakan siap.**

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
- Beri `< /dev/null` pada `docker exec -i` di dalam skrip.
- Seluruh tanggal seeder relatif terhadap waktu seeding — seed ulang sebelum menguji filter tanggal.
- Skrip uji panjang sebaiknya ditulis ke file `.py` lalu dijalankan, bukan heredoc inline.

## Catatan
- Database dalam kondisi seed bersih: 0 saldo negatif, 0 dokumen void, 0 entry rusak.
- `docs/sdlc.config.yml` masih menulis `fe_theme: neumorphism+modern-gradient+glassmorphism+fintech-style`, sudah tidak sesuai arahan terakhir user. Masih menunggu keputusan user.
