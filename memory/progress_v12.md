# Progress (v12)

## 2026-09-22 — Revisi BE (balasan atas QA ronde 2)

Menangani kelima temuan `revisi/BE/laporan_v3.md`. File yang berubah: `internal/app/app.go`, `dashboard.go`, `transaction.go`, `report.go`, `router.go`. Kontrak diperbarui ke `memory/api_v3.md`.

**Temuan 1 (major) — permission "lihat" tidak ditegakkan di server.** Ditambahkan helper `gateFields` yang mengambil katalog permission role pemanggil plus baris `role_permissions` dalam satu query, lalu memetakan tiap field agregat ke daftar kunci kandidat (mencakup nama kunci staff maupun supervisor). Field yang izinnya dicabut dinolkan — bukan dihapus — supaya bentuk respons tetap sama, syarat yang sudah ditetapkan sendiri di revisi ronde 1.

Satu keputusan desain yang perlu dicatat: bila katalog suatu role **tidak punya kunci sama sekali** untuk field tersebut, field tetap tampil. Katalog `staff` memang tidak punya kunci aset maupun pengeluaran; menggerbanginya akan menyembunyikan angka yang justru dirender FE untuk staff dan membuat dua bagian di halaman yang sama saling bertentangan — persis masalah yang sudah dibahas di `revisi/FE/laporan_v2.md` Temuan 3. `profit` ikut ditutup bila `gross_profit` atau `bank_ops_fee` ditutup, karena nilainya bisa dihitung mundur.

**Temuan 2 (major) — dokumen non-transaksi kehilangan nominal.** Query daftar transaksi kini mengambil nominal dan nama platform dari tabel detail masing-masing (`balance_transfers`, `balance_adjustments`, `expenses`, `payrolls`, `debts`, `debt_payments`), dengan arah uang yang benar: sisi berkurang jadi `source_name`, sisi bertambah jadi `destination_name`. Ditambahkan juga field `admin_amount` sesuai saran QA.

Yang tidak terduga dan paling berharga dari temuan ini: menambahkan 6 `LEFT JOIN` secara naif membuat waktu respons naik dari 12 ms ke 70 ms. `EXPLAIN ANALYZE` menunjukkan penyebabnya bukan sekadar beban tambahan — planner membangun hash dari **seluruh** 2.856 dokumen outlet dan men-*seq scan* seluruh tabel `transactions` sebelum menyortir dan menerapkan `LIMIT`. Artinya bebannya mengikuti panjang riwayat, bukan ukuran halaman; di data produksi itu bom waktu. Query disusun ulang supaya halaman dipotong lebih dulu di CTE `page`, baru tabel detail di-join ke maksimal 50 baris hasilnya. Rencana eksekusi sesudahnya menunjukkan `rows=25` di setiap tingkat join, dan waktu query DB turun dari 5,0 ms ke 2,5 ms.

**Temuan 3 (major) — `cash_direction` bukan arah kas.** Sekarang dihitung dari delta bersih sumber dana ber-`kind = cash_drawer` milik outlet yang sedang dibuka, dan bernilai `null` bila kas tidak tersentuh. Dua field ditambahkan ke `ledgerEntryView` agar ini bisa dihitung: `funding_kind` dan `outlet_id`. Filter outlet wajib karena pindah saldo lintas cabang membawa entri dua outlet dalam satu dokumen — tanpa itu arah kas jadi campur aduk dan salah untuk kedua sisi. Mode pulsa dan pembayaran digital kini benar berlabel "Masuk".

BE setuju dengan penalaran QA soal ambiguitas contoh export: satu hari data yang seluruhnya "Keluar" tidak memberi informasi pembeda, sedangkan definisi dokumentasi baris 300 eksplisit. Yang menentukan adalah inkonsistensi internal — empat jenis sama-sama menambah laci cash, tidak ada pembenaran melabeli dua di antaranya "Keluar".

**Temuan 4 (minor) — operasional dihitung dua kali.** Omset kini mengecualikan `tx_type = 'operational'`. `bank_ops_fee` tidak diubah karena QA sudah benar menilai itu sesuai dokumentasi. `total_transaction` tetap menghitung operasional supaya jumlah baris tabel cocok dengan kartu ringkasan.

**Temuan 5 (minor) — staff bisa baca gaji rekan.** Diputuskan menyamakan gerbang baca dengan gerbang tulis modul yang sama: `GET /payrolls` dan `/payrolls/summary` jadi `requireRole("owner","supervisor")`. Memilih ini alih-alih menambah kunci permission baru karena (a) seluruh aksi tulis penggajian memang sudah owner/supervisor sejak awal — bacanya saja yang lupa digerbangi, (b) katalog permission di docs tidak punya kunci penggajian untuk role mana pun, jadi menambahnya berarti mengarang requirement. `GET /customers` dan `GET /debts` sengaja dibiarkan terbuka: itu data operasional loket, bukan data gaji, dan supervisor punya kunci eksplisit untuknya.

**Catatan proses.** Verifikasi pertama sempat menunjukkan seolah tidak ada perbaikan yang berfungsi — ternyata `go run` gagal diam-diam karena proses API lama masih memegang port 8080, sehingga request dilayani binary lama. Ini kedua kalinya jebakan yang sama terjadi di proyek ini, jadi sudah dicatat di `state_v12.md` sebagai langkah wajib sebelum menjalankan API.

**Regresi.** Rumus `gross_profit` ketujuh jenis tetap tepat; edit dan hapus tetap presisi sampai selisih nol; 26 endpoint GET semuanya 200; filter `kind` dan paging benar; penegakan permission tulis dan isolasi tenant tidak berubah. Integritas ledger bersih, dan database dikembalikan ke kondisi seed bersih setelah verifikasi.
