# Progress (v20)

## 2026-09-25 — QA ronde 5: PASSED

Uji ulang menyeluruh F1–F19 setelah revisi BE dan FE ronde 4. **Nol temuan.** Loop revisi dihentikan; laporan akhir ditulis di `memory/qa_report_v1.md`.

**Temuan ronde 4 terbukti sembuh.** Filter pencatat kini menjumlah utuh di tiga tempat, diuji dengan mencatat satu transaksi sebagai owner lebih dulu: kartu cabang (1739=1739, 1739=1739, 1738=1738), tabel transaksi (192 Gilang + 1 Budi = 193 = total), dan **export xlsx** — keempat pencatat di dropdown bisa diekspor terpisah. Yang terakhir ini penting karena itulah temuan mandiri FE ronde lalu: halaman Laporan Digital dulu memakai `/users` sehingga transaksi owner tidak pernah bisa diekspor terpisah.

`/outlets/{id}/users` terbukti tidak ikut melebar — tetap hanya pegawai outlet dan tetap membawa data kontak untuk Kelola User, sementara `/recorders` tidak membawa kontak sama sekali. Cakupan supervisor juga benar di kedua mode.

**Yang lulus tanpa temuan** mencakup seluruh 19 fitur: auth dengan rotasi refresh token, konsistensi agregat dashboard, ketujuh rumus `gross_profit` beserta arah mutasi dan `cash_direction`, edit dan hapus presisi, ketiga penanggung biaya pindah saldo, balancing, CRUD sumber dana termasuk urutan drag, pengeluaran, penggajian, hutang & pelanggan, struk, master bank, admin otomatis, tiga export dengan header periode tepat, pratinjau WA, isolasi tenant, batas antar-outlet, seluruh permission tulis dan baca, mode supervisor dua arah, dan onboarding tenant baru dari nol.

Integritas ledger nol di seluruh invarian setelah 18 dokumen uji. Performa 5–58 ms dengan ~8.600 transaksi, waktu datar di semua ukuran halaman. 27 endpoint GET tanpa satu pun 500.

**Cara menutup keterbatasan browser — ini bagian yang paling perlu dicatat.**

Chrome MCP terputus sejak ronde 3, jadi UI tidak diuji interaktif selama tiga ronde. Selama itu saya terus menandainya sebagai keterbatasan terbuka dan menolak menyatakan produk siap. Di ronde ini saya berhenti mengulang kalimat yang sama dan mencari bukti: apakah kode yang menentukan area-area itu memang berubah sejak verifikasi browser terakhir?

Ternyata tidak. Ketujuh file yang menentukan kontras, modal, admin otomatis, struk thermal, dan responsif **byte-identik** dengan commit `6eec4fc` yang diuji di browser pada ronde 2. Hanya 8 file FE yang berubah sejak itu, semuanya sempit, dan pemeriksaan diff menunjukkan tidak ada kelas teks gelap atau perubahan gaya yang ditambahkan — penambahan `className` hanya memakai token yang sudah ada.

Itu mengubah keterbatasan dari "tidak tahu" menjadi "tahu, dengan alasan". Verifikasi ronde 3–5 karena itu bertumpu pada tiga lapis yang saling menguatkan: rute dimuat 200, isi bundel produksi diperiksa langsung (bukan source), dan daftar opsi dropdown dicocokkan dengan respons API sebenarnya.

Rekomendasi tetap diberikan — satu ronde asap di browser sebelum rilis — tapi sebagai kehati-hatian wajar, bukan karena ada indikasi masalah.

**Dua hal ditutup tanpa perbaikan, dengan alasan tertulis:** pegawai nonaktif tetap muncul di dropdown filter (transaksi lamanya perlu bisa ditelusuri), dan owner muncul di dropdown berlabel "Pegawai" walau belum tentu pernah mencatat di outlet itu (pertukaran sadar terhadap biaya kueri, diperjelas dengan akhiran `(Pemilik)`).

**Satu hal diserahkan ke user:** `docs/sdlc.config.yml` masih menulis tema lama yang tidak sesuai arahan terakhir. File itu kontrak format dengan user, jadi tidak diubah sepihak.

Total lima ronde: 24 temuan, semuanya resolved. Database dikembalikan ke kondisi seed bersih.
