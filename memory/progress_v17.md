# Progress (v17)

## 2026-09-25 — QA ronde 4

Uji ulang menyeluruh F1–F19 setelah revisi BE dan FE ronde 3. Container `ledgerin-db` ditemukan hidup tapi datanya dari seeding dua hari lalu, jadi di-seed ulang lebih dulu — sekaligus menguji blocker seeder pada tanggal 25 (hari ≥ 22, kondisi yang dulu menggagalkan). Jalan tuntas.

**Temuan ronde 3 terbukti sembuh.** `balances` diverifikasi dengan cara yang sama seperti waktu diminta: nilainya dicocokkan dengan `GET /outlets/1/funding-sources` setelah tiap operasi, dan keenam kasus cocok persis — termasuk `paid → pending` yang memulihkan saldo. `total_salary` benar di `POST` dan `PUT /payrolls`. KPI Total Pengurangan terbukti punya hint di bundel produksi, dan angkanya naik persis 203.000 untuk ambil saldo 200.000 + admin 3.000, cocok dengan mutasi ledger.

**Satu temuan baru, minor: dropdown pegawai tidak pernah memuat owner/supervisor.**

Ketahuan lewat pemeriksaan yang memang dirancang untuk itu — menjumlahkan hasil filter tiap pegawai lalu membandingkannya dengan total "Semua pegawai". Lamongan meleset satu transaksi. Penelusuran menunjukkan penyebabnya transaksi yang saya buat sendiri sebagai owner dalam uji sebelumnya, jadi awalnya tampak seperti kotoran data penguji. Tapi justru itu yang menyingkap masalah sebenarnya: owner punya `outlet_id = NULL`, sementara `staffByOutlet` dan `GET /outlets/{id}/users` menyaring `outlet_id = <outlet>`. Owner tidak akan pernah muncul di dropdown mana pun.

Filter BE-nya sendiri benar — `user_id=9` mengembalikan tepat 1 dari 193 transaksi. Yang kurang hanya daftar pilihan yang ditawarkan ke pengguna. Ini nyata dan bukan kasus buatan: `plan_v2.md` §2 menyebut owner sebagai "default user pemindah saldo", jadi owner memang dirancang mencatat dokumen. Seeder kebetulan tidak menghasilkannya, tapi itu sifat data contoh.

Ada juga inkonsistensi internal yang menguatkan: opsi "Semua pegawai" memasukkan transaksi owner, tetapi tidak ada opsi individual yang bisa menampilkannya — bagian dan totalnya tidak pernah bertemu. Kelas masalahnya sama persis dengan temuan KPI ronde lalu: angka yang benar tapi tidak bisa direkonsiliasi pengguna.

Dilaporkan ke BE karena sumber datanya di sana, dengan catatan batas perubahan: `GET /outlets/{id}/users` juga dipakai halaman Kelola User, jadi daftar untuk filter sebaiknya dipisah dari daftar untuk manajemen supaya halaman manajemen tidak ikut terkotori.

**Yang lulus tanpa temuan** mencakup seluruh rumus `gross_profit` beserta arah mutasi dan `cash_direction`, edit dan hapus presisi, ketiga penanggung biaya pindah saldo, balancing, CRUD sumber dana termasuk urutan drag, pengeluaran, penggajian, hutang & pelanggan, struk, master bank, admin otomatis, tiga export dengan header periode tepat, pratinjau WA, isolasi tenant 12 endpoint semua 404, batas antar-outlet empat role, seluruh permission tulis 403, permission baca nol bocor di empat titik, mode supervisor dua arah, onboarding tenant baru dari nol, 26 endpoint GET tanpa 500, delapan input ngawur ditolak 4xx, rotasi refresh token, dan penolakan login user nonaktif.

**Integritas ledger setelah 22 dokumen uji:** nol di semua invarian. **Performa** 10–39 ms dengan ~8.600 transaksi, waktu datar di semua ukuran halaman. **Profit bersih bulan berjalan +Rp 5.451.000.**

**Keterbatasan yang makin perlu ditutup.** Chrome MCP masih terputus, jadi UI belum diuji interaktif selama tiga ronde berturut-turut. Verifikasi FE terbatas pada rute yang dimuat dan isi bundel produksi. Kontras teks, perilaku modal, admin otomatis yang mengisi sendiri, pratinjau struk thermal, dan responsif layar kecil semuanya masih bersandar pada hasil ronde 2 — sudah tiga ronde lalu. Ini dicatat tegas di `state_v17.md`: ronde khusus dengan alat browser sangat disarankan sebelum produk dinyatakan siap.

**Catatan teknik pengujian.** Heredoc Python inline sempat gagal karena quoting shell pecah pada `%d` dan `(!!)`. Skrip uji panjang sebaiknya ditulis ke file `.py` lalu dijalankan.

Database dikembalikan ke kondisi seed bersih setelah pengujian.
