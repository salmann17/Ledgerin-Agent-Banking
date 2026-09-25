# Progress (v14)

## 2026-09-23 — QA ronde 3

Uji ulang menyeluruh F1–F19 setelah revisi DB, BE, dan FE. Dijalankan dari nol: Docker Desktop mati sehingga harus dinyalakan dulu, lalu seed ulang, lalu API dan FE.

**Lingkungan justru jadi uji tambahan yang berharga.** Hari ini tanggal 23 — kondisi yang dulu membuat seeder gagal (blocker DB ronde 2 muncul setiap tanggal ≥ 22). `bash db/apply.sh --reset --seed` kini jalan tuntas sampai seeder 24. Blocker benar-benar mati, bukan cuma lolos di formula.

**Seluruh temuan ronde 2 terbukti sembuh.** Yang paling penting diverifikasi ulang dengan cara yang sama seperti waktu ditemukan: izin supervisor dicabut lewat `PUT /permissions/supervisor`, login ulang, lalu dihitung berapa field yang masih berisi angka — hasilnya 0 bocor di keempat titik (`/dashboard/summary`, `/dashboard/outlets`, `/outlets/{id}/transactions/summary`, dan `gross_profit` di 20 baris tabel). Dokumen pindah saldo ber-admin kini bernilai sama di halaman Pindah Saldo maupun Transaksi. `cash_direction` benar di ketujuh jenis, diverifikasi terhadap delta laci cash sebenarnya.

**Dua temuan baru, keduanya minor.** BE: `POST /expenses`, `POST /debts`, dan `PATCH /payrolls/{id}/status` hanya mengembalikan `{id}`, padahal `plan_v2.md` §7 memakai kata "wajib" untuk mengembalikan saldo terbaru. Bukan salah hitung — seluruh mutasi terbukti tepat; biayanya satu refetch tambahan tiap simpan. FE: KPI "Total Pengurangan" di halaman ambil-saldo menjumlahkan nominal + admin sementara kolom Nominal di tabel hanya nominal, jadi user yang menjumlah kolom akan menemui selisih tak berpenjelasan. Angkanya benar dan sesuai dokumentasi baris 99; yang kurang hanya `hint` penjelas.

**Tiga hal yang sempat tampak seperti bug dan ternyata bukan** — dicatat supaya tidak diulang:
1. Filter pegawai di kartu cabang tampak tidak menyaring (Lamongan: semua pegawai 1596, Gilang saja 1596). Ternyata Gilang memang satu-satunya pegawai aktif di sana — rekannya Hesti berstatus nonaktif sehingga seeder tidak pernah menugaskan transaksi padanya. Diuji ulang di outlet yang pegawainya terbagi: jumlah per pegawai persis sama dengan total di ketiga outlet. Hesti tetap muncul di dropdown filter, dan itu benar — transaksi lama pegawai nonaktif masih perlu bisa ditelusuri.
2. `total` struk mengembalikan `None`. Nama fieldnya `total_paid`, dan nilainya benar 507.500. Kesalahan penguji.
3. Beberapa pemeriksaan mengembalikan HTTP `000` seolah API mati. Penyebabnya `docker exec -i` tanpa `< /dev/null` menelan stdin skrip. API sehat sepanjang pengujian.

**Yang lulus tanpa temuan** mencakup seluruh rumus `gross_profit` beserta arah mutasinya, edit (id berubah, dokumen lama ter-void, koreksi tepat) dan hapus (selisih nol), ketiga penanggung biaya pindah saldo, balancing, CRUD sumber dana termasuk urutan drag, pengeluaran, penggajian, hutang & pelanggan, struk, master bank, admin otomatis termasuk penolakan rentang beririsan, tiga export dengan header periode yang tepat, pratinjau WA, isolasi tenant 12 endpoint semua 404, batas antar-outlet empat role, mode supervisor `central` ⇄ `per_outlet`, onboarding tenant baru dari nol, 26 endpoint GET tanpa satu pun 500, delapan input ngawur ditolak 4xx bersih, rotasi refresh token, dan penolakan login user nonaktif.

**Integritas ledger setelah 23 dokumen uji dibuat lalu di-void:** nol saldo negatif, nol entry rusak, nol selisih cache vs ledger, nol dokumen tanpa mutasi, nol pelanggaran constraint. **Performa** 8–44 ms di seluruh endpoint dengan ~8.600 transaksi, export sebulan 110 ms, dan waktu datar di `per_page` 10/15/25/50 — tidak ada N+1.

**Keterbatasan yang harus diakui.** Server Chrome MCP terputus di sesi ini, jadi UI tidak bisa diuji interaktif. Verifikasi FE bertumpu pada rute yang dimuat, isi bundel produksi di `.next/static/chunks`, dan data dari API. Kontras teks, perilaku modal, admin otomatis yang mengisi sendiri saat mengetik, pratinjau struk thermal, dan responsif layar kecil **belum terverifikasi ulang** dan masih bersandar pada hasil ronde 2. Ini dicatat eksplisit di `revisi/FE/laporan_v5.md` dan `state_v14.md` supaya tidak dianggap sudah lulus.

Database dikembalikan ke kondisi seed bersih setelah pengujian.
