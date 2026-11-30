# State v25 — setelah QA ronde 8
Tanggal: 2026-09-25

## Status fase

| Fase | Status |
|---|---|
| DB | done |
| BE | **revisi terbuka** — `revisi/BE/laporan_v11.md` (2 temuan major) |
| FE | **revisi terbuka** — `revisi/FE/laporan_v10.md` (1 temuan major) |
| QA | **belum passed** |

Perintah berikutnya: **`/be`**, lalu `/fe`, lalu `/qa`.

## Hasil ronde 8

Perbaikan ronde 7 dari BE (menghapus perambatan penggerbangan) dan FE (pembersihan cache SWR) **keduanya terbukti sembuh** dan tidak menimbulkan regresi.

Ronde ini menemukan **tiga temuan baru yang saling berhubungan**, semuanya berakar pada satu fakta: `transactions.amount` sengaja bernilai 0 untuk `pulsa`, `digital_payment`, dan `transfer_service` — nominalnya ada di `sell_price` / `admin_counter` — tetapi tiga tempat tetap membacanya sebagai nominal.

Akibatnya satu transaksi menampilkan **tiga angka berbeda**:

| tempat | `TRX-008364` (pembayaran digital) |
|---|---:|
| yang dibayar pelanggan | 163.500 |
| tabel aplikasi | 0 |
| export Excel | 160.000 |

Dan omset kehilangan **Rp 116.620.000 (10,3%)** pada September 2026 untuk Agen Jaya Makmur; 1.300 dari 5.250 transaksi menyumbang Rp 0.

Ini kelas cacat yang paling berbahaya untuk aplikasi rekap uang: tidak ada error, angkanya hanya salah diam-diam, dan baru ketahuan saat pemilik mencocokkan dengan catatan manual.

## Kenapa bukan keputusan desain

`docs/ledgerin.md` baris 284 mendefinisikan omset sebagai *total nominal (throughput) transaksi layanan — nilai uang yang diputar*. Pulsa dan pembayaran digital adalah layanan, dan dokumen yang sama mencantumkan keduanya di rincian profit kotor. Seluruh `memory/` dan `revisi/` sudah ditelusuri: tidak pernah ada keputusan PM yang mengecualikan pulsa dari omset.

Penguat: `agent_fee` — yang murni fee, bukan throughput — justru **dihitung** sebagai omset. Sistem memasukkan yang bukan throughput sambil membuang throughput sungguhan.

## Area yang lolos bersih ronde ini

Alur uang 7 jenis (profit, arah mutasi, `cash_direction`), edit/hapus dengan selisih nol, 3 penanggung biaya pindah saldo, isolasi tenant, batas outlet, penggerbangan izin (0 bocor saat semua dicabut), mode supervisor `central` ⇄ `per_outlet` termasuk penyempitan cakupan sungguhan, onboarding tenant baru, 31 endpoint GET, input ngawur & SQL injection, paginasi, performa (0,013–0,034 dtk, tidak ada N+1), integritas ledger (5 invarian nol), 27 rute FE, dan seluruh regresi ronde 5–7 di bundel produksi.

## Yang WAJIB diketahui ronde berikutnya

**`passed` tetap tidak boleh diberikan** walau temuan di atas sembuh, selama daftar verifikasi browser belum ditutup manusia. Alat browser masih tidak tersedia (dikonfirmasi ulang ronde ini). Daftar lengkapnya ada di `revisi/FE/laporan_v10.md` bagian akhir; yang paling penting adalah pergantian akun lintas tenant di tab yang sama.

Pelajaran ronde ini untuk QA sendiri: sapuan pertama sempat melaporkan 8 endpoint "gagal" dan 2 pelanggaran integritas yang **semuanya salah dari sisi penguji** — path dikarang sendiri, dan invarian `sum(delta) = 0` tidak berlaku karena `ledger_entries` hanya mencatat mutasi sumber dana. Verifikasi path ke `router.go` dan invarian ke skema sebelum melapor.

## Kondisi lingkungan

Database sudah dikembalikan ke seed bersih (`bash db/apply.sh --reset --seed`): 2 tenant, 4 outlet, 12 user, 8.928 dokumen, 8.640 transaksi, 13 pelanggan, 2 penugasan supervisor. Baseline pemilik: gross 32.186.000 · profit 27.504.000 · net 5.679.000.

API di port 8080 dan FE di port 3000 masih berjalan sebagai proses latar. Kalau perlu restart, hentikan dulu prosesnya — `go run` dan `next start` gagal diam-diam saat portnya masih dipakai binary lama.

`docs/sdlc.config.yml` masih menulis `fe_theme: neumorphism+modern-gradient+glassmorphism+fintech-style`, yang tidak lagi cocok dengan arah visual user (fintech dominan, gradasi minimal). Belum diubah karena itu kontrak format dengan user — menunggu keputusan user.
