# SDLC State (v14)

current_phase: revisi BE → FE (dipicu QA ronde 3)
mode: manual

| fase | status | catatan |
|------|--------|---------|
| pm   | done | acuan: `plan_v2.md` |
| db   | done | tidak ada temuan baru di ronde 3. Acuan: `memory/schema_v2.md` |
| be   | **revisi** | 1 temuan **minor** → `revisi/BE/laporan_v5.md` |
| fe   | **revisi** | 1 temuan **minor** → `revisi/FE/laporan_v5.md` |
| qa   | ronde 3 selesai | seluruh temuan ronde 2 terbukti sembuh |

## Revisi terbuka — keduanya minor, tidak ada yang blocker

**BE** (`revisi/BE/laporan_v5.md`)
1. minor — `POST /expenses`, `POST /debts`, dan `PATCH /payrolls/{id}/status` hanya mengembalikan `{id}`, padahal `plan_v2.md` §7 mewajibkan mengembalikan saldo terbaru platform terdampak. `POST`/`PUT /payrolls` juga tidak menyertakan `total_salary` (nilainya sendiri benar). Bukan salah hitung — biayanya satu request refetch tambahan tiap simpan.

**FE** (`revisi/FE/laporan_v5.md`)
1. minor — KPI "Total Pengurangan" di `/ambil-saldo` menjumlahkan nominal + admin, sementara kolom Nominal di tabel hanya menampilkan nominal. Angkanya **benar** dan sesuai dokumentasi; yang kurang hanya `hint` penjelas seperti yang sudah dipakai kartu Balancing.

Keduanya boleh ditutup dengan alasan tertulis bila divisi terkait menilai perilaku sekarang sudah tepat.

## Hasil QA ronde 3

**Seluruh temuan ronde 2 terbukti sembuh.** DB: seeder jalan penuh pada tanggal 23 (hari yang dulu bikin gagal), periode gaji Agustus-paid / September-pending tanpa bentrok, keterangan dokumen benar, profit bersih bulan berjalan **+Rp 3.513.500**, semua bank dan server pulsa terpakai merata. BE: kebocoran permission baca tertutup total (0 field bocor setelah izin dicabut), nominal dokumen non-transaksi benar, `cash_direction` tepat di ketujuh jenis, omset tanpa operasional, penggajian owner+supervisor. FE: fallback tebakan nominal hilang dari bundel, menu penggajian digerbangi, penjaga akses terpasang.

**Yang lulus tanpa temuan:** rumus `gross_profit` ketujuh jenis + arah mutasi; edit (id berubah, dokumen lama ter-void, koreksi tepat) & hapus (selisih nol); ketiga penanggung biaya pindah saldo; balancing; CRUD sumber dana termasuk urutan drag; pengeluaran; penggajian; hutang & pelanggan; struk (`total_paid` benar); master bank; admin otomatis termasuk tolak-beririsan; 3 export dengan header periode tepat; pratinjau WA; isolasi tenant 12 endpoint semua 404; batas antar-outlet 4 role; mode supervisor `central` ⇄ `per_outlet`; onboarding tenant baru dari nol; filter pegawai pada kartu cabang (jumlah per pegawai = total, diuji di 3 outlet); 26 endpoint GET semua 200 tanpa 500; 8 input ngawur ditolak 4xx; rotasi refresh token; user nonaktif tidak bisa login.

**Integritas ledger setelah 23 dokumen uji dibuat & di-void:** 0 saldo negatif, 0 entry rusak, 0 selisih cache vs ledger, 0 dokumen tanpa mutasi, 0 pelanggaran constraint. **Performa** 8–44 ms di seluruh endpoint, export 1 bulan 110 ms, tidak ada N+1 (waktu datar di `per_page` 10/15/25/50).

## PENTING — keterbatasan pengujian ronde 3

Server Chrome MCP terputus, jadi **UI tidak diuji secara interaktif**. Verifikasi FE bertumpu pada rute yang dimuat, isi bundel produksi, dan data dari API. Yang **belum terverifikasi ulang** dan masih bersandar pada hasil ronde 2:
- kontras teks di seluruh halaman (pernah jadi keluhan langsung user)
- perilaku modal tambah/edit di semua halaman
- admin otomatis terisi sendiri saat mengetik nominal (dievaluasi di browser)
- pratinjau struk thermal 80mm & unggah logo
- responsif layar kecil dan scroll horizontal tabel

Ronde berikutnya sebaiknya dijalankan setelah alat browser tersedia, khusus untuk menutup daftar ini.

## Cara menjalankan
```
docker compose up -d
bash db/apply.sh --reset --seed
cd backend && PORT=8080 DATABASE_URL="postgres://postgres:postgres@127.0.0.1:55432/ledgerin?sslmode=disable" go run ./cmd/api
cd frontend && NEXT_PUBLIC_API_URL=http://localhost:8080/api npm run build && npx next start -p 3000
```
Login demo: `budi@agenjaya.id` / `password123`. Seeding ~25–50 detik.

Bila Docker Desktop mati, nyalakan dulu `C:\Program Files\Docker\Docker\Docker Desktop.exe` dan tunggu engine siap. Pastikan port 8080 dan 3000 bebas sebelum menjalankan API/FE — proses lama yang masih hidup membuat `go run` gagal diam-diam sementara request dilayani binary lama.

## Catatan
- Database dalam kondisi seed bersih: 0 saldo negatif, 0 dokumen void, 0 entry rusak, ~8.600 transaksi.
- Saat menulis skrip uji, hindari `docker exec -i` tanpa `< /dev/null` — ia menelan stdin skrip dan membuat perintah berikutnya gagal diam-diam (sempat memunculkan hasil `000` palsu di ronde ini).
- `docs/sdlc.config.yml` masih menulis `fe_theme: neumorphism+modern-gradient+glassmorphism+fintech-style`, sudah tidak sesuai arahan terakhir user. Masih menunggu keputusan user.
