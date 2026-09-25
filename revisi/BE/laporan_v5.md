# Laporan Revisi BE — v5
Tanggal: 2026-09-23
Penguji: QA

Ronde 3. Seluruh F1–F19 diuji ulang dari nol dengan seeder baru (~8.600 transaksi), bukan hanya area terdampak.

**Kelima temuan `revisi/BE/laporan_v3.md` terbukti sembuh** dan diverifikasi ulang satu per satu:
1. Permission "lihat" ditegakkan server — izin supervisor dicabut lewat `PUT /permissions/supervisor`, login ulang, lalu dihitung berapa field yang masih berisi angka: **0 bocor** di `/dashboard/summary`, **0** di `/dashboard/outlets`, **0** di `/outlets/{id}/transactions/summary`, dan **0 dari 20 baris** tabel masih membawa `gross_profit`. Untuk staff, `omset` dan aset tetap tampil — benar, karena katalog staff memang tidak punya kuncinya.
2. Seluruh jenis dokumen membawa nominal dan nama platform; dokumen pindah saldo ber-admin tampil **Rp 100.000 di halaman Pindah Saldo maupun Transaksi**.
3. `cash_direction` benar untuk ketujuh jenis — mode pulsa `in`, pembayaran digital `in`, transfer antar bank `null`, diverifikasi terhadap delta laci cash sebenarnya.
4. Omset API `1.623.714.000` persis sama dengan hitungan SQL independen tanpa `operational`.
5. `GET /payrolls` dan `/payrolls/summary` → 403 untuk staff, 200 untuk supervisor & owner.

**Yang lulus tanpa temuan:** rumus `gross_profit` ketujuh jenis beserta arah mutasinya; edit transaksi (id berubah, dokumen lama hilang dari daftar, koreksi saldo tepat) dan hapus (selisih nol); ketiga penanggung biaya pindah saldo; balancing; CRUD sumber dana termasuk urutan drag dan tolak-hapus-saat-bersaldo; pengeluaran; penggajian; hutang & pelanggan; struk (`total_paid` = nominal + adm bank + adm loket, benar); master bank; admin otomatis; ketiga export dengan header periode yang tepat; pratinjau WA; isolasi tenant (12 endpoint, semua 404); batas antar-outlet 4 role; mode supervisor `central` ⇄ `per_outlet`; onboarding tenant baru dari nol; 26 endpoint GET semuanya 200 tanpa satu pun 500; 8 input ngawur ditolak 4xx bersih; rotasi refresh token; login user nonaktif ditolak. Performa 8–44 ms, tidak ada N+1.

Satu temuan tersisa, severity **minor**.

---

## Temuan 1: Endpoint yang memotong saldo tidak mengembalikan saldo terbaru
- severity: minor
- status: open
- langkah reproduksi:
  1. `POST /expenses` dengan body valid → perhatikan isi `data`.
  2. Ulangi untuk `POST /debts` dan `PATCH /payrolls/{payrollID}/status` dengan `{"status":"paid","funding_source_id":5}`.
  3. Bandingkan dengan `POST /transactions`.
- ekspektasi: `plan_v2.md` §7 menyatakan secara eksplisit — "Endpoint yang membuat pengeluaran/hutang/gaji **wajib** mengembalikan saldo terbaru platform terdampak agar FE tidak perlu refetch."
- aktual: ketiganya hanya mengembalikan id.

  | endpoint | isi `data` |
  |---|---|
  | `POST /expenses` | `{id}` |
  | `POST /debts` | `{id}` |
  | `PATCH /payrolls/{id}/status` | `{id, status}` |
  | `POST /transactions` *(pembanding)* | 24 field, termasuk `entries[]` ber-`balance_after` |

  `POST /payrolls` dan `PUT /payrolls/{id}` juga hanya mengembalikan `{id}` sehingga `total_salary` tidak ikut — nilainya sendiri **benar** (saldo bergerak persis −3.300.000 untuk 3jt + 500rb − 200rb, dan `GET /payrolls` menampilkan `total_salary: 3300000`), hanya tidak tersedia di respons penyimpanan.
- dampak: bukan salah hitung dan tidak ada saldo yang meleset — seluruh mutasi terbukti tepat. Biayanya satu request tambahan tiap kali menyimpan, karena FE terpaksa memanggil ulang daftar sumber dana. Pada halaman pengeluaran dan penggajian yang sering dipakai berturut-turut, ini terasa.
- saran perbaikan: kembalikan bentuk yang sama seperti `POST /transactions` — minimal `entries[]` berisi `funding_source_id`, `funding_name`, `delta`, `balance_before`, `balance_after` untuk platform terdampak. Sertakan juga `total_salary` pada respons `POST`/`PUT /payrolls` supaya FE tidak perlu menghitung ulang untuk konfirmasi.
- catatan: bila BE menilai refetch FE sudah cukup dan §7 terlalu ketat, tuliskan alasannya di laporan balasan dan temuan ini ditutup. QA melaporkannya karena itu kata "wajib" di plan, bukan karena menemukan angka yang salah.
