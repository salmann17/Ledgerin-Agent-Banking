# Progress (v11)

## 2026-09-22 — Revisi DB (balasan atas QA ronde 2)

Menangani `revisi/DB/laporan_v1.md`. Struktur tabel tidak disentuh sama sekali — seluruh perbaikan di `db/seed/`. File yang berubah: `10_ledger_documents.sql`, `12_transactions.sql`, `13_balance_transfers.sql`, `14_balance_adjustments.sql`, `18_payrolls.sql`.

**Temuan 1 (blocker) — seeder gagal tiap tanggal ≥ 22.** Tanggal bayar gaji dibuat deterministik: tanggal 5 bulan berjalan pukul 10:00, mundur ke tanggal 5 bulan lalu bila belum lewat. Periode gaji diturunkan dari satu bulan sebelum tanggal bayar, bukan dari bulan tanggal bayar itu sendiri. Logikanya disimulasikan terhadap 455 hari berturut-turut (Jan 2026 – Mar 2027): nol bentrok periode, nol tanggal bayar di masa depan. Seeder juga benar-benar dijalankan hari ini — tanggal 22, hari yang dulu gagal — sampai tuntas.

**Temuan 2 — keterangan dokumen gaji menyebut bulan masa depan.** Keterangan kini memakai sumber tanggal yang sama dengan periodenya.

**Temuan 3 — profit bersih selalu negatif.** Akar masalahnya ternyata bukan cuma volume. Dengan `n % 7`, jenis `operational` mendapat porsi 1/7 ≈ 14% dari seluruh transaksi — padahal itu biaya internal toko, bukan layanan pelanggan. Nominalnya saja sudah melampaui total profit kotor, jadi menaikkan volume tanpa membereskan komposisi justru memperbesar kerugian. Perbaikannya: komposisi realistis lewat `n % 101` (operasional turun ke 1/101), volume 210 transaksi/hari untuk 3 outlet selama 40 hari, potongan bank diturunkan ke tingkat nyata (transfer 2.500 → 1.000, tarik tunai 1.000 → 500), dan admin loket dibuat bervariasi. Hasil bulan berjalan: profit bersih **+Rp 2.824.500**.

**Dua temuan mandiri yang ditemukan saat perbaikan:**

1. *(major)* Setiap outlet ber-3-bank terkunci ke satu bank. Ketahuan karena saldo akhir BCA Gresik Kota masih persis sama dengan saldo awalnya setelah ribuan transaksi. Penyebabnya outlet dipilih `n % 3` sementara bank dipilih `n % bank.total`; untuk outlet ber-3-bank keduanya bergantung pada `n mod 3` yang sama. Lamongan lolos hanya karena kebetulan punya 2 bank. Bug ini sudah ada sejak seeder pertama, tidak terlihat saat volume masih 120 baris. Kelas kesalahannya persis sama dengan jebakan `% 6` yang diperingatkan QA. Diperbaiki jadi `(n / 3) % total`, diterapkan juga ke server pulsa dan e-wallet — Digipos yang dulu tidak pernah dipakai kini ikut terpakai.

2. *(major)* Server pulsa dan e-wallet hanya pernah berkurang, tidak pernah bertambah. Pada volume 120 drain-nya kecil; pada volume realistis saldo pasti minus. Inilah sebab percobaan menaikkan volume sebelumnya gagal. Ditambahkan 200 dokumen top up dari laci cash, nominalnya dihitung dari `SUM(cost_price)` transaksi terkait plus margin 8% — jadi otomatis menyesuaikan bila volume diubah lagi, tidak perlu hitung ulang manual.

**Verifikasi akhir.** 0 saldo akhir negatif, 0 saldo antara negatif (`balance_after < 0`), 0 entry rusak, 0 selisih cache vs ledger. Distribusi jenis transaksi merata di ketiga outlet tanpa sel kosong; bank terbagi hampir persis sama rata. Diuji juga terhadap API hidup: dashboard konsisten, dan performa tidak turun meski data 70× lebih banyak — tabel transaksi 11–14 ms, halaman ke-100 33 ms, `dashboard/outlets` 13 ms.

**Keputusan yang dicatat.** Aturan anti-korelasi seeder ditulis eksplisit di `memory/schema_v2.md` supaya jebakan yang sama tidak terulang ketiga kalinya: outlet dipilih `n % 3`, jadi setiap pembagian lain wajib koprima terhadap 3 atau memakai `n / 3`.

Profitabilitas sengaja dibuat tipis (+2,8 juta), bukan besar — margin agen laku pandai memang tipis, dan QA tetap perlu melihat angka merah di sebagian cabang/periode.
