# SDLC State (v13)

current_phase: qa (uji ulang ronde 3)
mode: manual

| fase | status | catatan |
|------|--------|---------|
| pm   | done | acuan: `plan_v2.md` |
| db   | done | 3 temuan + 2 temuan mandiri selesai → `revisi/DB/laporan_v2.md`. Acuan: `memory/schema_v2.md` |
| be   | done | 5 temuan selesai → `revisi/BE/laporan_v4.md`. Kontrak: **`memory/api_v3.md`** |
| fe   | done | 1 temuan + 3 penyesuaian kontrak + 1 temuan mandiri selesai → `revisi/FE/laporan_v4.md`. Acuan: **`memory/ui_v3.md`** |
| qa   | **menunggu** | uji ulang **seluruh** F1–F19, bukan hanya area terdampak |

## Revisi terbuka
Tidak ada. Seluruh temuan QA ronde 2 berstatus `resolved` di ketiga divisi.

## Yang berubah sejak QA ronde 2

**DB** (`revisi/DB/laporan_v2.md`) — struktur tabel tidak berubah, hanya `db/seed/`
1. **blocker mati** — seeder penggajian tidak lagi bentrok pada tanggal ≥ 22; tanggal bayar jadi tanggal 5 bulan berjalan, periode gaji satu bulan sebelumnya. Diuji pada 455 hari berturut-turut.
2. keterangan dokumen gaji memakai periode yang benar
3. data jadi realistis dan untung: komposisi jenis diperbaiki (operasional 14% → 1%), volume 210 transaksi/hari untuk 3 outlet selama 40 hari, potongan bank diturunkan. Profit bersih bulan berjalan **+Rp 2,8 juta**
4. *(mandiri)* outlet ber-3-bank dulu terkunci ke satu bank — diperbaiki jadi `(n / 3) % total`
5. *(mandiri)* server pulsa & e-wallet dulu hanya berkurang — ditambahkan 200 dokumen top up yang nominalnya dihitung dari drain sebenarnya

**BE** (`revisi/BE/laporan_v4.md`)
1. permission "lihat" kini ditegakkan di server lewat helper `gateFields`
2. semua jenis dokumen membawa `amount`, `source_name`, `destination_name`, plus field baru `admin_amount`
3. `cash_direction` kini benar-benar arah kas (laci cash outlet ybs), bisa `null`
4. `omset` tidak lagi memuat nominal `operational`
5. penggajian jadi owner + supervisor untuk baca

**FE** (`revisi/FE/laporan_v4.md`)
1. kolom Nominal berhenti menebak dari `entries[0].delta`; kolom Sumber Dana pakai nama dari BE
2. menu Penggajian disembunyikan dari sidebar staff
3. *(mandiri)* halaman `/penggajian` diberi penjaga akses — sebelumnya staff yang mengetik URL langsung melihat kartu berisi Rp 0 yang tampak seperti data asli, plus tombol tambah yang tidak akan pernah berhasil
4. kolom Tipe menampilkan `—` untuk `cash_direction: null`
5. tipe `admin_amount`, `funding_kind`, `outlet_id` ditambahkan

## Titik uji yang perlu perhatian ekstra di ronde 3

- **Data seeder benar-benar baru dan jauh lebih besar** (~8.600 transaksi vs 132). Uji ulang paging, filter, dan performa dari nol — jangan berasumsi hasil ronde 2 masih berlaku.
- **Nominal dokumen non-transaksi** di halaman Transaksi harus sama persis dengan halaman asalnya (Pindah Saldo, Pengeluaran, Penggajian, Piutang). Ini cacat yang paling terlihat klien.
- **Kolom Tipe** pada ketujuh jenis transaksi: mode pulsa & pembayaran digital harus **Masuk**, transfer antar bank harus `—`.
- **Penegakan permission sisi baca**: cabut izin lewat `PUT /permissions/{role}`, login ulang, pastikan API benar-benar menutup angkanya — bukan hanya UI.
- **Penggajian**: staff tidak boleh melihat menunya, dan URL langsung harus menampilkan penjaga akses yang bersih, bukan kartu Rp 0.
- Onboarding tenant baru dari nol, edit/hapus transaksi dengan koreksi saldo tepat, dan mode supervisor `per_outlet` — area yang sudah lulus ronde 2 tapi tetap wajib diuji ulang.

## Catatan performa yang perlu dijaga

Query daftar transaksi memotong halaman lebih dulu di CTE `page`, baru men-join tabel detail ke hasilnya. **Siapa pun yang menambah JOIN harus menaruhnya di luar CTE `page`, bukan di dalamnya** — kalau di dalam, planner memproses seluruh riwayat outlet sebelum `LIMIT` dan bebannya mengikuti panjang riwayat, bukan ukuran halaman.

## Cara menjalankan
```
docker compose up -d
bash db/apply.sh --reset --seed
cd backend && PORT=8080 DATABASE_URL="postgres://postgres:postgres@127.0.0.1:55432/ledgerin?sslmode=disable" go run ./cmd/api
cd frontend && NEXT_PUBLIC_API_URL=http://localhost:8080/api npm run build && npx next start -p 3000
```
Login demo: `budi@agenjaya.id` / `password123`. Semua user seeder memakai password sama. Seeding memakan ~23 detik.

**Sebelum menjalankan API atau FE, pastikan port 8080 dan 3000 benar-benar bebas** (`netstat -ano | grep :8080`). Proses lama yang masih hidup membuat `go run` / `next start` gagal diam-diam sementara request tetap dilayani binary lama — ini sudah dua kali hampir membuat verifikasi salah.

## Catatan
- Database dalam kondisi seed bersih: 0 saldo negatif, 0 dokumen void, 0 entry rusak, ~8.600 transaksi.
- `docs/sdlc.config.yml` masih menulis `fe_theme: neumorphism+modern-gradient+glassmorphism+fintech-style`, sudah tidak sesuai arahan terakhir user (fintech dominan, gradasi minimal). Masih menunggu keputusan user sebelum diubah.
