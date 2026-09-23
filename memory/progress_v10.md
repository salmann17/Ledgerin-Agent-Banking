# Progress (v10)

## 2026-09-22 — QA ronde 2

Permintaan user: cek semua endpoint BE dan UI FE, prioritaskan miss logic pada perhitungan dan role tiap user, karena produk dipakai untuk rekap dan salah hitung akan membuat klien marah.

**Lingkungan.** `docker compose up -d` lalu `bash db/apply.sh --reset --seed` gagal di seeder 18 (duplicate key penggajian). Seeder 19–24 tidak pernah jalan sehingga saldo kosong sama sekali. QA membuat salinan seeder yang diperbaiki di scratchpad (repo tidak disentuh) untuk membuka blokir, lalu melaporkannya sebagai `revisi/DB/laporan_v1.md` Temuan 1.

**Yang diuji.**
- Perhitungan: rekonstruksi ulang seluruh agregat dashboard langsung dari ledger lalu dibandingkan dengan respons BE; ketujuh jenis transaksi dibuat satu per satu dan mutasinya dicocokkan dengan rumus di `plan_v2.md` §6; edit & hapus diuji sampai selisih saldo nol; alur pengeluaran, penggajian, hutang, pindah saldo, dan ambil/tambah saldo diuji dengan pengukuran saldo sebelum-sesudah tiap langkah.
- Role: isolasi tenant (15 endpoint), batas antar-outlet 4 role, penegakan tiap permission `false` pada aksi tulis, endpoint owner-only, mode supervisor `central` ⇄ `per_outlet`, dan pembuktian kebocoran sisi baca dengan mencabut izin supervisor lewat API owner lalu memanggil ulang endpointnya.
- UI: semua halaman utama dibuka di browser dengan akun owner dan staff; gating kartu, tombol, dan kolom tabel diverifikasi.
- Lain-lain: paging, filter, input ngawur, N+1, tiga export xlsx, onboarding tenant baru dari nol.

**Hasil.** 9 temuan: 3 DB (1 blocker), 5 BE (3 major, 2 minor), 1 FE (major).

Temuan paling berbobot adalah kebocoran permission sisi baca: owner bisa mencabut izin "lihat profit" untuk staff/supervisor, UI menurutinya dengan benar, tetapi API tetap mengirim seluruh angka profit, omset, pengeluaran, dan aset ke pemegang token mana pun. Pola yang benar sudah ada di codebase (`transaction.wa_total_profit` memang menghasilkan 403), tinggal diterapkan ke field agregat.

Temuan kedua yang berdampak langsung ke mata user: dokumen pindah saldo ber-admin tampil Rp 100.000 di halaman Pindah Saldo tapi Rp 105.000 di halaman Transaksi, karena BE mengirim `amount: 0` untuk semua dokumen non-transaksi dan FE menambalnya dengan menebak dari `entries[0].delta`.

**Keputusan & pertimbangan QA.**
- Selisih pengeluaran 1.400.000 yang awalnya tampak seperti bug BE ternyata **benar**: itu expense turunan hutang yang di-void saat lunas (D9). Query pembanding QA yang kurang filter `status`. Tidak dilaporkan.
- `DELETE /expenses` sempat tampak tidak mengembalikan saldo; ternyata skrip QA menghapus id lama setelah `PUT` (yang memang mengganti id karena void + dokumen baru). Perilaku produk benar. Tidak dilaporkan.
- Gagal submit form login lewat otomasi diverifikasi sebagai artefak event sintetis terhadap input terkontrol React — `requestSubmit()` berhasil login. Tidak dilaporkan sebagai bug, tapi dicatat di laporan FE supaya tidak jadi temuan palsu di ronde berikutnya.
- `cash_direction` dilaporkan sebagai major meski contoh export asli tidak bisa dijadikan acuan (kata "Masuk" tidak pernah muncul di sana). Dasarnya definisi eksplisit dokumentasi baris 300 plus inkonsistensi internal: empat jenis sama-sama menambah laci cash tapi dua di antaranya dilabeli "Keluar".
- Memasukkan `operational` ke `bank_ops_fee` dinyatakan **benar** (sesuai docs baris 291); yang dilaporkan hanya masuknya ke omset.
- Temuan gaji rekan yang terlihat staff sengaja diberi severity minor dan keputusannya diserahkan ke BE, karena katalog permission di docs memang tidak punya kunci untuk modul itu pada role staff — menambahnya berarti memperluas cakupan.

**Database** dikembalikan ke kondisi seed bersih setelah pengujian: 0 saldo negatif, 0 entry rusak, 220 dokumen.
