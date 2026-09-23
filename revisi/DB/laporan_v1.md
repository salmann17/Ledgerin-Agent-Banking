# Laporan Revisi DB — v1
Tanggal: 2026-09-22
Penguji: QA

Fase DB belum pernah masuk siklus revisi. Temuan di bawah ditemukan saat menyiapkan lingkungan uji ronde 2 dan **memblokir QA sepenuhnya** — bukan sekadar soal realisme data.

---

## Temuan 1: Seeder penggajian gagal setiap tanggal ≥ 22, seeder 19–24 tidak pernah jalan
- severity: blocker
- status: open
- langkah reproduksi:
  1. Pastikan tanggal sistem berada di tanggal 22 atau setelahnya (uji ini dijalankan 2026-09-22).
  2. `docker compose up -d`
  3. `bash db/apply.sh --reset --seed`
- ekspektasi: seluruh 20 seeder jalan, database siap diuji.
- aktual: berhenti di `db/seed/18_payrolls.sql`:
  ```
  ERROR:  duplicate key value violates unique constraint "payrolls_user_period_uidx"
  DETAIL:  Key (tenant_id, user_id, period_year, period_month)=(1, 2, 2026, 9) already exists.
  ```
  Karena `apply.sh` memakai `set -euo pipefail` + `ON_ERROR_STOP=1`, seeder **19–24 tidak pernah dieksekusi**. Yang paling fatal: `24_ledger_entries.sql` tidak jalan, sehingga seluruh `funding_source_balances` kosong/tidak sinkron dan produk tidak bisa diuji sama sekali.
- akar masalah: `10_ledger_documents.sql` baris 229 menaruh dokumen `payroll` di
  `now() - 44 hari + 23 hari = now() - 21 hari`.
  `18_payrolls.sql` memakai bulan dari `occurred_at` itu untuk baris berstatus `paid`, lalu menambahkan baris `pending` untuk bulan `now()`. Bila `now() - 21 hari` masih jatuh di bulan yang sama — yaitu setiap tanggal ≥ 22 — kedua baris memakai `(user_id, year, month)` yang identik dan menabrak unique constraint.
  Bukti aritmetika pada hari uji:
  ```
  sekarang            : 2026-09-22
  occurred_at GAJ     : 2026-09-01
  periode paid        : 2026-09
  periode pending     : 2026-09   <-- bentrok
  ```
- saran perbaikan: turunkan periode baris `paid` dari bulan sebelumnya secara eksplisit, bukan dari `occurred_at`:
  `date_trunc('month', now() AT TIME ZONE 'Asia/Jakarta') - INTERVAL '1 month'`.
  Ini juga lebih benar secara bisnis — gaji bulan lalu memang dibayar di awal bulan ini. QA memakai persis patch ini (di scratchpad, repo tidak disentuh) untuk membuka blokir; setelahnya seluruh seeder jalan dan integritas bersih (0 saldo negatif, 0 selisih cache vs ledger).
- catatan tambahan: pertimbangkan menambahkan pengujian seeder pada beberapa tanggal berbeda, karena seluruh seeder kini relatif terhadap `now()` dan kelas bug ini tidak akan terlihat bila hanya dicoba di awal bulan.

## Temuan 2: Keterangan dokumen penggajian menyebut periode yang salah
- severity: minor
- status: open
- langkah reproduksi: jalankan seeder, lalu `SELECT note FROM ledger_documents WHERE doc_type='payroll' LIMIT 1;`
- ekspektasi: keterangan menyebut periode gaji yang sebenarnya.
- aktual: `10_ledger_documents.sql` menghitung keterangan dengan `(now() - 44 hari) + 57 hari = now() + 13 hari`, sehingga pada hari uji tertulis **"Penggajian periode 2026-10"** — bulan yang belum terjadi — padahal periode sesungguhnya 2026-09.
- saran perbaikan: pakai sumber tanggal yang sama dengan periode gaji hasil perbaikan Temuan 1.

## Temuan 3: Profit bersih bulanan selalu negatif karena volume transaksi seeder terlalu rendah
- severity: minor
- status: open
- langkah reproduksi: login `budi@agenjaya.id` → dashboard → filter bulan berjalan.
- ekspektasi: data contoh memperlihatkan usaha yang wajar sehingga QA dan user bisa menilai tampilan angka positif maupun negatif.
- aktual: profit kotor seluruh tenant Rp 648.000 sementara beban gaji + pengeluaran Rp 22.650.000, sehingga **profit bersih −Rp 22.881.000** dan seluruh kartu profit di dashboard berwarna merah. 120 transaksi layanan untuk 3 outlet lintas beberapa bulan terlalu sedikit dibanding 6 baris gaji.
- catatan: temuan ini sudah tercatat sejak ronde 1 dan sengaja tidak diperbaiki di fase BE/FE karena ranahnya DB. Sekarang dimasukkan resmi ke siklus revisi DB.
- saran perbaikan: naikkan volume transaksi layanan dan tambahkan deret `balance_transfer` / `balance_adjustment` penambah saldo yang proporsional. **Perhatian:** percobaan sebelumnya menaikkan volume sambil mengubah modulus jenis transaksi dari `% 7` ke `% 6` menghasilkan saldo negatif besar, karena `% 6` berkorelasi dengan pembagian outlet (`% 3`) dan bank (`% 2`), dan `pulsa_server`/`ewallet` hanya pernah berkurang tanpa top-up sepadan. Jaga agar jenis transaksi tetap tidak berkorelasi dengan pembagian outlet/bank.
