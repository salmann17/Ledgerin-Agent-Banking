# SDLC State (v19)

current_phase: qa (uji ulang ronde 5)
mode: manual

| fase | status | catatan |
|------|--------|---------|
| pm   | done | acuan: `plan_v2.md` |
| db   | done | tidak ada temuan sejak ronde 2. Acuan: `memory/schema_v2.md` |
| be   | done | 1 temuan ronde 4 selesai → `revisi/BE/laporan_v8.md`. Kontrak: **`memory/api_v5.md`** |
| fe   | done | penyesuaian kontrak + 1 temuan mandiri → `revisi/FE/laporan_v7.md`. Acuan: **`memory/ui_v5.md`** |
| qa   | **menunggu** | uji ulang **seluruh** F1–F19 |

## Revisi terbuka
Tidak ada.

## Yang berubah sejak QA ronde 4

**BE** (`revisi/BE/laporan_v8.md`)
- Endpoint baru `GET /outlets/{outletID}/recorders` — staff/admin outlet + owner + supervisor yang mencakup outlet itu. Hanya `id`, `full_name`, `role`.
- `staffByOutlet` → `recordersByOutlet`, dipakai `GET /dashboard/outlets`. Kunci `staff` dipertahankan, isinya melebar, tiap opsi menambah `role`.
- `GET /outlets/{id}/users` **tidak disentuh** — tidak digerbangi role dan membawa email/username/whatsapp, jadi melebarkannya akan membocorkan kontak owner ke kasir.

**FE** (`revisi/FE/laporan_v7.md`)
- Dropdown pencatat di halaman transaksi pindah ke `/recorders`.
- `roleLabel` dipindah dari `layout.tsx` ke `src/lib/format.ts` (satu sumber), ditambah `namaPencatat` yang memberi akhiran `(Pemilik)` / `(Supervisor)` hanya untuk kedua role itu.
- **Temuan mandiri:** halaman Laporan Digital juga memakai `/users` untuk filter yang ikut jadi parameter `user_id` pada **export**. Transaksi yang dicatat pemilik usaha tidak pernah bisa diekspor terpisah. Sudah diperbaiki ke `/recorders`.
- Penggajian dan Kelola User sengaja tetap `/users` — pertanyaannya berbeda ("siapa digaji" / "siapa pegawai outlet"), bukan "siapa mencatat".

## Titik uji yang perlu perhatian ekstra di ronde 5

- **Filter pencatat harus menjumlah utuh** di tiga tempat: kartu cabang dashboard, tabel transaksi, dan **export** (`/reports/*.xlsx?user_id=`). Uji dengan mencatat transaksi sebagai owner lebih dulu.
- **`/outlets/{id}/users` tidak boleh ikut melebar** — halaman Kelola User dan dropdown Penggajian harus tetap hanya berisi pegawai outlet.
- Cakupan supervisor pada `/recorders`: mode `central` muncul di semua outlet, `per_outlet` hanya di outlet yang ditugaskan.
- Hak akses `/recorders`: outlet sendiri 200, outlet lain 403, tenant lain 404.
- Seluruh F1–F19 tetap wajib diuji ulang menyeluruh.

## PENTING — keterbatasan pengujian yang masih terbuka

Server Chrome MCP terputus sejak QA ronde 3, jadi **UI belum diuji interaktif selama empat ronde**. Yang masih bersandar pada hasil ronde 2:
- kontras teks di seluruh halaman (pernah jadi keluhan langsung user)
- perilaku modal tambah/edit di semua halaman
- admin otomatis terisi sendiri saat mengetik nominal (dievaluasi di browser, tidak bisa diuji lewat HTTP)
- pratinjau struk thermal 80mm & unggah logo
- responsif layar kecil dan scroll horizontal tabel

Verifikasi FE sementara ini bertumpu pada rute yang dimuat, isi bundel produksi di `.next/static/chunks`, dan data yang diterima UI dari API. **Ronde khusus dengan alat browser sangat disarankan sebelum produk dinyatakan siap.**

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
- Database dalam kondisi seed bersih.
- `docs/sdlc.config.yml` masih menulis `fe_theme: neumorphism+modern-gradient+glassmorphism+fintech-style`, sudah tidak sesuai arahan terakhir user. Masih menunggu keputusan user.
