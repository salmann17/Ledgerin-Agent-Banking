# Progress (v22)

## 2026-09-25 - QA ronde 7 (dipicu laporan user, dengan koreksi nama akun)

User meralat laporan ronde sebelumnya: akun yang dia maksud **eko**, bukan budi. Koreksi itu mengubah seluruh arah penelusuran, dan menghasilkan dua kesimpulan yang terpisah.

**Bagian pertama: bukan bug.** Hartono dan eko bekerja di usaha yang berbeda - hartono memiliki Berkah Digital dengan pegawai joko, sementara eko pegawai Agen Jaya Makmur milik budi. Jadi saat hartono mencentang "lihat profit", yang berubah izin joko, bukan eko. Dibuktikan berurutan: hartono mencentang menghasilkan joko `True` sementara eko tetap `False`; budi mencentang barulah eko `True`; budi mencabut, eko tertutup lagi. Isolasi antar tenant bekerja persis seperti seharusnya.

**Bagian kedua: bug nyata, dan penyebabnya aturan yang QA sendiri minta di ronde 3.**

Saat membuktikan bagian pertama, terlihat kejanggalan di keluaran: eko dengan `view_profit=True` tetap menerima `profit=0`, padahal `net_profit` terisi. Ditelusuri, penyebabnya aturan perambatan yang QA minta di `revisi/BE/laporan_v3.md`: `profit` ikut ditutup bila `gross_profit` atau `bank_ops_fee` ditutup, dengan alasan mencegah nilai dihitung mundur.

Aturan itu salah pada dua hal sekaligus.

Perlindungannya tidak bekerja. Dibuktikan langsung: dari angka yang tetap ditampilkan ke eko, `profit = net_profit + expense = 9.201.500` dan `bank_ops = gross - profit = 1.524.500` - keduanya cocok persis dengan nilai sebenarnya. Aturan itu menutup satu jalan sambil membiarkan jalan lain terbuka lebar.

Dampaknya ke pengguna tidak dipertimbangkan. Katalog izin menampilkan "Lihat profit" dan "Lihat potongan bank" sebagai dua centang terpisah. Pemilik yang mencentang "Lihat profit" jelas bermaksud pegawainya melihat angka profit. Yang muncul justru kartu berisi Rp 0 - lebih buruk daripada kartunya disembunyikan, karena terbaca seolah usahanya tidak untung.

Pola yang sama mengenai supervisor: centang "Lihat profit bersih" tanpa "Lihat pengeluaran" menghasilkan kartu Profit Bersih berisi Rp 0.

Diminta ke BE: hapus perambatannya, gerbangi tiap field hanya dengan kuncinya sendiri.

**Temuan cache SWR dari ronde 6 tetap terbuka.** Ia ditegakkan dari bukti kode yang berdiri sendiri, bukan dari skenario user, jadi koreksi nama akun tidak membatalkannya. Laporannya diberi catatan koreksi asal supaya langkah reproduksinya tidak menyesatkan.

**Sisa pengujian bersih.** 27 endpoint GET 200, isolasi tenant semua 404, batas antar-outlet benar, penggajian 403/200/200, alur uang F3/F4 lulus 15 pemeriksaan, integritas ledger nol di semua invarian.

**Pelajaran yang paling mahal dari ronde ini.** Aturan keamanan yang tidak benar-benar melindungi justru hanya merusak. QA meminta perambatan itu dengan niat baik, tapi tidak membuktikan bahwa jalur hitung mundurnya benar-benar tertutup - padahal jalur lain terbuka lebar lewat `net_profit + expense`. Sebelum menambahkan pembatasan, buktikan dulu pembatasan itu menutup apa yang dimaksud. Kalau tidak, yang tersisa hanya kerusakan tampilan yang dibayar pengguna.

Catatan kedua: dua ronde berturut-turut temuan datang dari user, bukan QA, dan keduanya di area yang hanya terlihat lewat browser. Keterbatasan alat yang selama ini dicatat terbukti berbiaya nyata.

Database dikembalikan ke kondisi seed bersih, izin pegawai dipulihkan ke `view_profit=false`.
