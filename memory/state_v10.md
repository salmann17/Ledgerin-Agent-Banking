# SDLC State (v10)

current_phase: revisi (DB → BE → FE), dipicu QA ronde 2
mode: manual

| fase | status | catatan |
|------|--------|---------|
| pm   | done   | acuan: `plan_v2.md` |
| db   | **revisi** | 3 temuan → `revisi/DB/laporan_v1.md`. Termasuk 1 **blocker** |
| be   | **revisi** | 5 temuan → `revisi/BE/laporan_v3.md`. Temuan ronde 1 semua masih sembuh |
| fe   | **revisi** | 1 temuan → `revisi/FE/laporan_v3.md`. Menunggu BE selesai dulu |
| qa   | ronde 2 selesai | laporan ditulis, menunggu perbaikan |

## Urutan eksekusi revisi (WAJIB berurutan)
1. `/db` — blocker seeder harus dibereskan lebih dulu, kalau tidak QA ronde 3 tidak bisa menyiapkan lingkungan.
2. `/be` — 5 temuan.
3. `/fe` — 1 temuan, bergantung pada BE Temuan 2.
4. `/qa` — uji ulang **seluruh** F1–F19 lagi.

## Revisi terbuka

**DB** (`revisi/DB/laporan_v1.md`)
1. **blocker** — `18_payrolls.sql` kena duplicate key setiap tanggal ≥ 22, sehingga seeder 19–24 tidak pernah jalan (termasuk `24_ledger_entries.sql`, artinya saldo kosong total)
2. minor — keterangan dokumen gaji menyebut periode masa depan (`now() + 13 hari`)
3. minor — profit bersih bulanan selalu negatif karena volume transaksi seeder terlalu rendah dibanding beban gaji

**BE** (`revisi/BE/laporan_v3.md`)
1. **major** — permission "lihat" tidak ditegakkan di server; `/dashboard/summary`, `/outlets/{id}/transactions/summary`, dan baris tabel tetap mengirim profit/omset/aset walau izinnya dicabut owner
2. **major** — `amount: 0` dan `source_name`/`destination_name: null` untuk semua `doc_type` selain `transaction`
3. **major** — `cash_direction` menandai "keluar" bila ada entry negatif; `pulsa` & `digital_payment` salah label
4. minor — nominal `operational` dihitung sebagai omset sekaligus sebagai biaya
5. minor — staff bisa membaca gaji rekan satu outlet (keputusan diserahkan ke BE, docs tidak punya kunci permission-nya)

**FE** (`revisi/FE/laporan_v3.md`)
1. **major** — kolom Nominal menebak dari `entries[0].delta`; dokumen sama tampil 100.000 di Pindah Saldo dan 105.000 di Transaksi. Perbaiki **setelah** BE Temuan 2.

## Yang sudah terbukti benar di ronde 2 (jangan diutak-atik)
- Rumus `gross_profit` ketujuh jenis transaksi, termasuk D28 (admin dalam ke bank, bukan laci).
- Edit = void + dokumen baru dengan koreksi presisi; hapus mengembalikan saldo persis (selisih nol).
- Alur pengeluaran, penggajian `paid` ⇄ `pending`, hutang (keluar saat dicatat, masuk saat lunas, expense turunan di-void).
- Balancing = Σ deposit − Σ withdrawal.
- Isolasi tenant (15 endpoint, semua 404) dan batas antar-outlet untuk semua role.
- Seluruh aksi tulis ber-permission `false` ditolak 403; endpoint owner-only ditolak 403 untuk supervisor.
- Mode supervisor `central` ⇄ `per_outlet`, termasuk penghapusan assignment saat mode diganti.
- Onboarding tenant baru dari nol sampai transaksi pertama.
- Tidak ada N+1; tidak ada 500 pada 26 endpoint + 10 input ngawur.
- Ketiga export xlsx valid dengan header periode sesuai aturan BE v2.
- Kontras: ketiga URL laporan user bersih, tidak ada teks gelap tersisa.
- Gating permission di UI benar untuk staff dan supervisor.

## Cara menjalankan
```
docker compose up -d
bash db/apply.sh --reset --seed
cd backend && PORT=8080 DATABASE_URL="postgres://postgres:postgres@127.0.0.1:55432/ledgerin?sslmode=disable" go run ./cmd/api
cd frontend && NEXT_PUBLIC_API_URL=http://localhost:8080/api npm run build && npx next start -p 3000
```
Login demo: `budi@agenjaya.id` / `password123`. Semua user seeder memakai password sama.

**Peringatan:** sampai DB Temuan 1 diperbaiki, `bash db/apply.sh --reset --seed` akan gagal di seeder 18 bila dijalankan pada tanggal 22 atau setelahnya.

## Catatan
- Database sudah dikembalikan ke kondisi seed bersih setelah pengujian (0 saldo negatif, 0 entry rusak, 220 dokumen). Seluruh data uji QA sudah hilang.
- `docs/sdlc.config.yml` masih menulis `fe_theme: neumorphism+modern-gradient+glassmorphism+fintech-style`, sudah tidak sesuai arahan terakhir user (fintech dominan, gradasi minimal). Masih menunggu keputusan user sebelum diubah.
