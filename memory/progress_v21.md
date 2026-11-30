# Progress (v21)

## 2026-09-25 - QA ronde 6 (dipicu laporan user)

User melaporkan gejala setelah mencoba aplikasi sendiri: login sebagai hartono, mencentang "lihat profit" di Hak Akses Pegawai, lalu login sebagai budi dan profitnya tidak terlihat. Dugaannya: pengaturan hartono berpengaruh ke budi.

**Dugaan itu terbukti tidak benar, tapi pengamatannya benar.** Ini perbedaan yang penting.

Langkah pertama adalah menyingkirkan kemungkinan terburuk: apakah `PUT /permissions` milik hartono bisa menulis ke data tenant budi? Kalau iya, itu kebocoran lintas tenant di sisi tulis - jauh lebih parah dari yang dilaporkan. Dibuktikan tidak: sebelum dan sesudah hartono mencentang, baris `dashboard.view_profit` milik Agen Jaya Makmur tetap `f`, tidak tersentuh. Server juga mengirim angka profit lengkap ke budi, dan `/me` budi mengembalikan `role: owner` dengan 63 izin semuanya true.

Karena `can()` di FE selalu true untuk owner, kartu Profit mustahil hilang untuk budi. Artinya yang dilihat user bukan kartu yang hilang, melainkan **angka yang salah**.

**Akar masalahnya: cache SWR tidak pernah dibersihkan saat ganti akun.** Empat hal bertemu: kunci cache hanya berisi URL tanpa identitas pengguna, `logout()` tidak membersihkan cache, `login()` juga tidak, dan perpindahan halaman memakai `router.push()` yang tidak mereset konteks JavaScript. Penyisiran codebase mengonfirmasi tidak ada satu pun pemanggilan `useSWRConfig` atau `cache.clear()` di mana pun.

Diperparah `dedupingInterval: 4000` yang bisa menekan penyegaran sama sekali bila pergantian akun dilakukan dalam 4 detik, dan `keepPreviousData: true` yang sengaja menahan data lama.

Gejalanya cocok persis dengan angka sebenarnya: Berkah Digital punya 149 transaksi dengan pengeluaran nol, sementara Agen Jaya Makmur punya 5.217 transaksi. Layar budi yang menampilkan angka hartono memang akan tampak kosong.

Dinilai **major**, bukan minor, karena tiga alasan: data keuangan usaha lain tampil di layar; penggerbangan permission yang dibangun tiga ronde bisa ditembus bila owner logout lalu pegawai login di tab yang sama; dan pola kunci yang sama dipakai seluruh halaman, bukan cuma Dashboard.

**Sisa pengujian bersih.** Seluruh F1-F19 diuji ulang: 27 endpoint GET 200, isolasi tenant 12 endpoint semua 404, permission baca 0 bocor di 4 titik, ketujuh rumus tepat, edit dan hapus presisi, integritas ledger nol di semua invarian, profit bersih +Rp 5.679.000.

**Pelajaran yang paling layak dicatat.** Temuan ini ditemukan **user, bukan QA** - dan justru di area yang hanya bisa terlihat lewat browser: perilaku antar sesi di tab yang sama. Selama tiga ronde saya mencatat keterbatasan browser sebagai risiko terbuka, dan ronde ini membuktikan risiko itu nyata, bukan kehati-hatian berlebihan.

Konsekuensinya: status `passed` yang ditulis di `qa_report_v1.md` **dicabut**. Produk tidak bisa dinyatakan siap lagi sebelum perbaikan ini selesai dan diverifikasi di browser sungguhan.

Catatan teknis kedua: gejala yang dilaporkan user tidak selalu sama dengan penyebabnya. Laporan user tetap berharga sebagai pengamatan, tapi penjelasan yang dia bawa perlu diuji terpisah - dalam kasus ini dugaan awalnya keliru, sementara masalah yang ditemukan justru lebih serius daripada yang dia kira.

Database dikembalikan ke kondisi seed bersih.
