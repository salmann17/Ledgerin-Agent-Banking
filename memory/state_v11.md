# SDLC State (v11)

current_phase: revisi BE (DB selesai)
mode: manual

| fase | status | catatan |
|------|--------|---------|
| pm   | done   | acuan: `plan_v2.md` |
| db   | **done** | 3 temuan + 2 temuan mandiri selesai → `revisi/DB/laporan_v2.md`. Acuan: **`memory/schema_v2.md`** |
| be   | **revisi** | 5 temuan → `revisi/BE/laporan_v3.md`. Berikutnya dikerjakan |
| fe   | **revisi** | 1 temuan → `revisi/FE/laporan_v3.md`. Menunggu BE selesai dulu |
| qa   | menunggu | uji ulang **seluruh** F1–F19 setelah BE dan FE beres |

## Urutan eksekusi revisi
1. ~~`/db`~~ — **selesai**, blocker seeder sudah mati.
2. `/be` — 5 temuan. **Ini langkah berikutnya.**
3. `/fe` — 1 temuan, bergantung pada BE Temuan 2.
4. `/qa` — uji ulang seluruh F1–F19.

## Revisi terbuka

**BE** (`revisi/BE/laporan_v3.md`)
1. **major** — permission "lihat" tidak ditegakkan di server; `/dashboard/summary`, `/outlets/{id}/transactions/summary`, dan baris tabel tetap mengirim profit/omset/aset walau izinnya dicabut owner
2. **major** — `amount: 0` dan `source_name`/`destination_name: null` untuk semua `doc_type` selain `transaction`
3. **major** — `cash_direction` menandai "keluar" bila ada entry negatif; `pulsa` & `digital_payment` salah label
4. minor — nominal `operational` dihitung sebagai omset sekaligus sebagai biaya
5. minor — staff bisa membaca gaji rekan satu outlet (keputusan diserahkan ke BE)

**FE** (`revisi/FE/laporan_v3.md`)
1. **major** — kolom Nominal menebak dari `entries[0].delta`; dokumen sama tampil 100.000 di Pindah Saldo dan 105.000 di Transaksi. Perbaiki **setelah** BE Temuan 2.

## Yang berubah di fase DB (revisi ronde ini)

**Struktur tabel TIDAK berubah.** `db/script/*.sql` sama persis; tidak perlu dijalankan ulang kecuali database dibuat dari nol. Seluruh perbaikan ada di `db/seed/`.

1. **Blocker mati** — tanggal bayar gaji kini tanggal 5 bulan berjalan (mundur ke bulan lalu bila belum lewat), periode gaji = satu bulan sebelum tanggal bayar. Diuji pada 455 hari berturut-turut: nol bentrok, nol tanggal masa depan.
2. Keterangan dokumen gaji memakai periode yang benar.
3. **Data jadi realistis dan untung** — komposisi jenis transaksi diperbaiki (operasional turun dari 14% ke 1%), volume 210 transaksi/hari untuk 3 outlet selama 40 hari, potongan bank diturunkan ke tingkat nyata. Profit bersih bulan berjalan **+Rp 2,8 juta**.
4. **(temuan mandiri, major)** Outlet ber-3-bank dulu terkunci ke satu bank — BCA Gresik Kota tidak pernah tersentuh sejak seeder pertama. Penyebabnya outlet dipilih `n % 3` dan bank juga `n % 3`. Diperbaiki jadi `(n / 3) % total`. Digipos yang dulu mati juga ikut terpakai.
5. **(temuan mandiri, major)** Server pulsa & e-wallet hanya pernah berkurang. Ditambahkan 200 dokumen top up dari laci cash yang nominalnya **dihitung dari drain sebenarnya**, jadi otomatis menyesuaikan bila volume diubah lagi.

## Peringatan penting untuk siapa pun yang mengubah seeder

Outlet dipilih dengan `n % 3`. Setiap pembagian lain yang harus merata **wajib koprima terhadap 3**, atau memakai `n / 3` agar lepas dari pembagian outlet. Melanggarnya menghasilkan data yang tampak wajar tapi timpang, dan itu sudah **dua kali** terjadi di proyek ini. Rincian lengkap di `memory/schema_v2.md` bagian "Aturan anti-korelasi".

## Yang sudah terbukti benar di QA ronde 2 (jangan diutak-atik)
- Rumus `gross_profit` ketujuh jenis transaksi, termasuk D28.
- Edit = void + dokumen baru dengan koreksi presisi; hapus mengembalikan saldo persis.
- Alur pengeluaran, penggajian `paid` ⇄ `pending`, hutang (keluar saat dicatat, masuk saat lunas, expense turunan di-void).
- Balancing = Σ deposit − Σ withdrawal.
- Isolasi tenant dan batas antar-outlet untuk semua role.
- Seluruh aksi tulis ber-permission `false` ditolak 403; endpoint owner-only ditolak 403 untuk supervisor.
- Mode supervisor `central` ⇄ `per_outlet`.
- Onboarding tenant baru dari nol sampai transaksi pertama.
- Ketiga export xlsx valid; kontras FE bersih; gating permission di UI benar.

## Cara menjalankan
```
docker compose up -d
bash db/apply.sh --reset --seed
cd backend && PORT=8080 DATABASE_URL="postgres://postgres:postgres@127.0.0.1:55432/ledgerin?sslmode=disable" go run ./cmd/api
cd frontend && NEXT_PUBLIC_API_URL=http://localhost:8080/api npm run build && npx next start -p 3000
```
Login demo: `budi@agenjaya.id` / `password123`. Semua user seeder memakai password sama.
Seeding memakan ~23 detik (data ~8.900 dokumen / ~16.400 mutasi).

## Catatan
- Database sekarang berisi seed baru yang sudah diverifikasi: 0 saldo negatif, 0 saldo antara negatif, 0 entry rusak, 0 selisih cache vs ledger.
- Performa diuji ulang dengan data 70× lebih banyak: tabel transaksi 11–14 ms, halaman ke-100 33 ms, `dashboard/outlets` 13 ms. Tidak ada N+1 baru.
- `docs/sdlc.config.yml` masih menulis `fe_theme: neumorphism+modern-gradient+glassmorphism+fintech-style`, sudah tidak sesuai arahan terakhir user. Masih menunggu keputusan user.
