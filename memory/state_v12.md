# SDLC State (v12)

current_phase: revisi FE (DB & BE selesai)
mode: manual

| fase | status | catatan |
|------|--------|---------|
| pm   | done   | acuan: `plan_v2.md` |
| db   | done   | 3 temuan + 2 temuan mandiri selesai → `revisi/DB/laporan_v2.md`. Acuan: `memory/schema_v2.md` |
| be   | **done** | 5 temuan selesai → `revisi/BE/laporan_v4.md`. Kontrak: **`memory/api_v3.md`** |
| fe   | **revisi** | 1 temuan lama + 3 penyesuaian kontrak baru dari BE. **Ini langkah berikutnya.** |
| qa   | menunggu | uji ulang **seluruh** F1–F19 setelah FE beres |

## Urutan eksekusi revisi
1. ~~`/db`~~ — selesai
2. ~~`/be`~~ — selesai
3. `/fe` — **langkah berikutnya**
4. `/qa` — uji ulang seluruh F1–F19

## Yang harus FE kerjakan

**Dari `revisi/FE/laporan_v3.md` (temuan QA):**
1. **major** — kolom Nominal menebak dari `entries[0].delta`, sehingga dokumen sama tampil 100.000 di Pindah Saldo dan 105.000 di Transaksi. BE sudah memperbaiki sumbernya, jadi tinggal hapus fallback `|| Math.abs(entries[0].delta)` dan render `row.amount` apa adanya. Kolom Sumber Dana juga bisa memakai `source_name`/`destination_name` langsung.

**Penyesuaian kontrak baru dari `revisi/BE/laporan_v4.md`:**
2. **Sembunyikan menu "Penggajian Karyawan" dari sidebar untuk role `staff`.** `GET /payrolls` kini 403 untuk staff; kalau menunya dibiarkan, staff mengklik lalu dapat halaman error. Pakai `me.user.role`, bukan permission key — katalog permission memang tidak punya kunci penggajian.
3. **Kolom Tipe harus menangani `cash_direction: null`** dengan menampilkan "—". Transfer antar bank tidak menyentuh uang tunai, jadi BE sengaja tidak memberinya arah.
4. Field baru yang tersedia bila berguna: `admin_amount` pada baris, serta `funding_kind` dan `outlet_id` pada tiap entri mutasi.

Catatan: BE menutup field agregat dengan **menolkan**, bukan menghapus. Bentuk respons tetap sama. FE tetap menyembunyikan kartunya lewat `can()` seperti sekarang — jangan merender nol sebagai data.

## Yang berubah di fase BE (revisi ronde ini)

1. **Permission "lihat" kini ditegakkan di server.** Helper `gateFields` menutup `omset`, `gross_profit`, `bank_ops_fee`, `profit`, `expense`, `net_profit`, dan aset sesuai kunci permission pemanggil — di `/dashboard/summary`, `/dashboard/outlets`, `/outlets/{id}/transactions/summary`, dan `gross_profit` tiap baris tabel. Bila katalog suatu role tidak punya kuncinya sama sekali, field tetap tampil (supaya tidak bertentangan dengan FE).
2. **Semua jenis dokumen membawa `amount`, `source_name`, `destination_name`.** Dulu hanya `transaction`; sisanya nol dan null.
3. **`cash_direction` kini benar-benar arah kas** — dihitung dari laci cash outlet ybs, dan bernilai `null` bila kas tidak tersentuh. Mode pulsa & pembayaran digital tidak lagi salah berlabel "Keluar".
4. **`omset` tidak lagi memuat nominal `operational`.** `bank_ops_fee` tidak diubah.
5. **Penggajian jadi owner + supervisor** untuk baca, menyamakannya dengan aksi tulis yang memang sudah begitu sejak awal.

## Catatan performa yang perlu dijaga

Menambahkan 6 `LEFT JOIN` tabel detail ke query daftar transaksi awalnya membuat planner memproses **seluruh** riwayat outlet (2.856 baris) dan men-*seq scan* tabel `transactions` sebelum menerapkan `LIMIT` — beban kerja mengikuti panjang riwayat, bukan ukuran halaman. Query disusun ulang: halaman dipotong dulu di CTE `page`, detail di-join ke maksimal 50 baris hasilnya. Setelahnya tiap tingkat join hanya memproses 25 baris.

**Siapa pun yang menambah JOIN ke query daftar transaksi harus menaruhnya di luar CTE `page`, bukan di dalamnya.**

## Yang sudah terbukti benar (jangan diutak-atik)
- Rumus `gross_profit` ketujuh jenis transaksi, termasuk D28.
- Edit = void + dokumen baru dengan koreksi presisi; hapus mengembalikan saldo persis (selisih nol).
- Alur pengeluaran, penggajian `paid` ⇄ `pending`, hutang (keluar saat dicatat, masuk saat lunas, expense turunan di-void).
- Balancing = Σ deposit − Σ withdrawal.
- Isolasi tenant dan batas antar-outlet untuk semua role.
- Seluruh aksi tulis ber-permission `false` ditolak 403; endpoint owner-only ditolak 403 untuk supervisor.
- Mode supervisor `central` ⇄ `per_outlet`; onboarding tenant baru dari nol.
- Ketiga export xlsx valid; kontras FE bersih; gating permission di UI benar.

## Cara menjalankan
```
docker compose up -d
bash db/apply.sh --reset --seed
cd backend && PORT=8080 DATABASE_URL="postgres://postgres:postgres@127.0.0.1:55432/ledgerin?sslmode=disable" go run ./cmd/api
cd frontend && NEXT_PUBLIC_API_URL=http://localhost:8080/api npm run build && npx next start -p 3000
```
Login demo: `budi@agenjaya.id` / `password123`. Semua user seeder memakai password sama.

**Sebelum menjalankan API, pastikan port 8080 benar-benar bebas** (`netstat -ano | grep :8080`). Proses lama yang masih hidup membuat `go run` gagal diam-diam sementara request tetap dilayani binary lama — ini sudah dua kali hampir membuat verifikasi salah.

## Catatan
- Database dalam kondisi seed bersih: 0 saldo negatif, 0 dokumen void, 0 entry rusak, ~8.600 transaksi.
- `docs/sdlc.config.yml` masih menulis `fe_theme: neumorphism+modern-gradient+glassmorphism+fintech-style`, sudah tidak sesuai arahan terakhir user. Masih menunggu keputusan user.
