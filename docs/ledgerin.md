# Ledgerin — Dokumentasi Produk

> Dokumentasi ini diturunkan PM dari `BRILINK _PROJECT.txt` (dijadikan produk **general/SaaS**, bukan khusus satu merek). Struktur mengikuti kontrak template SDLC (12 bagian). Data input disebutkan per fitur; PM & DB Engineer yang menurunkan skema. **Nama produk: Ledgerin. Repo: `Ledgerin-Agent-Banking`.**
>
> **Contoh output export ada di folder `/docs`** (file `.xlsx` nyata) — BE/FE **wajib membacanya sendiri** saat mengembangkan fitur export agar format kolom & layout persis. Lihat daftar di Bagian 9.

---

## 1. Identitas Produk (wajib)

- **Nama produk:** **Ledgerin** — platform SaaS manajemen kas, saldo, & transaksi untuk **agen keuangan / laku pandai (branchless banking) multi-outlet**. General: dipakai agen jaringan mana pun (BRILink, Agen46, Agen Mandiri, agen e-wallet, konter pulsa, dll) — nama platform, jenis transaksi, dan sumber dana bersifat **konfigurable per tenant**.
- **Ringkasan 1 paragraf:** Aplikasi web (multi-tenant SaaS) untuk mengelola operasional banyak outlet agen keuangan di bawah tiap pemilik usaha. Mencatat seluruh transaksi keuangan (tarik tunai, transfer, mode pulsa, fee agen, pembayaran digital, operasional), mengelola saldo tiap sumber dana (laci cash, bank, e-wallet, server pulsa), memindah/menambah/mengambil saldo antar platform maupun antar outlet, mencatat utang-piutang pelanggan, pengeluaran & penggajian pegawai, mencetak struk transfer, mengatur hak akses pegawai/supervisor, serta menyajikan dashboard ringkasan aset & profit per outlet/pegawai dan laporan digital.
- **Model bisnis:** **SaaS multi-tenant** — banyak pemilik usaha (tenant) berlangganan; tiap tenant terisolasi penuh (data, outlet, user, konfigurasi). Satu tenant memiliki banyak outlet & pegawai.
- **Tujuan bisnis / metrik sukses:** Menyatukan pembukuan banyak outlet yang tadinya manual/terpisah menjadi satu sistem akurat untuk setiap tenant; memastikan saldo tiap platform selalu balance, profit tiap outlet/pegawai terukur, dan tidak ada selisih kas. Metrik: seluruh transaksi harian tercatat dengan saldo awal→akhir konsisten; laporan per outlet/pegawai bisa ditarik kapan saja; tenant bisa onboard mandiri.
- **Target pengguna:** Pemilik usaha agen keuangan yang punya beberapa outlet (tenant/ADMIN), supervisor, admin outlet, dan pegawai/kasir harian.

---

## 2. Aktor & Role (wajib)

| Role | Deskripsi | Hak akses utama |
|------|-----------|-----------------|
| **ADMIN** (akun utama = pemilik tenant) | Pemilik usaha & pemegang tertinggi **dalam satu tenant** — akun utama yang mendaftar/berlangganan | Akses penuh seluruh outlet miliknya: dashboard gabungan, kelola user & supervisor, atur hak akses, seluruh data keuangan; default "user pemindah" saldo. Tidak bisa melihat data tenant lain |
| Supervisor | Pengawas — bisa **satu supervisor pusat untuk semua cabang** atau **satu supervisor per cabang** | Akses sesuai checklist Hak Akses Supervisor (dashboard, transaksi, kelola data, utang piutang) |
| Admin toko | Pegawai senior pengelola satu toko (**sub-role `admin`** di tabel user) | Kelola transaksi & data toko yang dipegang; di manajemen user hanya bisa di-edit |
| Pegawai / kasir | Operator harian per toko (**sub-role `user`** di tabel user) | Input transaksi sesuai checklist Hak Akses Pegawai; bisa diaktif/nonaktifkan |

> **Catatan penamaan (keputusan):** Akun utama tiap tenant bernama **ADMIN** (pemilik, di atas supervisor). Ini BEDA dari **sub-role `admin`** pada tabel user tiap outlet (fitur 7a) — yang itu adalah pegawai senior di satu outlet. Untuk menghindari rancu, dokumen menyebut yang pertama "ADMIN (akun utama)" dan yang kedua "admin outlet".

> **Isolasi tenant (SaaS):** Semua data (outlet, user, transaksi, saldo, dll) **wajib terikat `tenant_id`** dan tidak pernah bocor antar tenant. Registrasi tenant baru otomatis membuat ruang data terisolasi. Ada juga **Platform Super-Admin** (operator Ledgerin) untuk kelola langganan/tenant — detail panel operator di luar scope fase ini, cukup disiapkan `tenant_id` & mekanisme isolasinya di data & API.

---

## 3. Daftar Fitur (wajib)

Prefix URL admin: `/admin-brilink/...`. Banyak fitur "kelola data" berpola **dua langkah**: halaman pilih toko (list/card toko) → halaman detail toko (`.../{id_toko}`) dengan dropdown "pindah toko".

> **Catatan URL (keputusan user):** URL di bawah adalah acuan dari `.txt`, **tidak wajib sama persis**. FE/BE boleh menyesuaikan path agar rapi & konsisten dengan konvensi framework (mis. Laravel resource routes), asalkan **pola & maksud fitur** (pilih toko → detail per `{id_toko}`, dsb) tetap sama.

### Fitur: Dashboard
- **Prioritas:** must
- **URL:** `/admin-brilink/dashboard`
- **Deskripsi:** Ringkasan keuangan seluruh outlet + rincian per cabang & per pegawai.
- **Isi:**
  - Filter periode: tahun, bulan, tanggal.
  - Ringkasan gabungan semua outlet: aset cash, aset saldo, profit kantor, pengeluaran, **total aset (cash + saldo)**, **profit bersih (profit − pengeluaran)**, total transaksi seluruh cabang.
  - Card per cabang berisi: dropdown pilih pegawai (termasuk opsi **"semua pegawai"** = agregat). Saat pegawai dipilih, field menampilkan: total transaksi, omset, profit kotor, pot bank+ops, pengeluaran, profit bersih, aset cash, aset saldo, total aset. Toggle tampilan **tahunan / bulanan**. Di bawah card ada tombol **"mode transaksi"** → redirect ke halaman transaksi cabang tsb.
- **Data yang diinput:** tidak ada (read-only, hasil agregasi transaksi).
- **Acceptance criteria:**
  - [ ] Angka ringkasan gabungan = penjumlahan konsisten dari seluruh cabang pada periode terpilih.
  - [ ] "Semua pegawai" pada card = total seluruh pegawai cabang itu.
  - [ ] Total aset = aset cash + aset saldo; profit bersih = profit − pengeluaran.

### Fitur: Transaksi — pilih toko
- **Prioritas:** must
- **URL:** `/admin-brilink/transaksi-store`
- **Deskripsi:** Daftar toko milik user dalam bentuk card (icon toko + nama toko + teks "pilih untuk mengelola kasir toko ini"). Klik card → masuk ke transaksi toko tsb.

### Fitur: Transaksi — kelola kasir toko
- **Prioritas:** must
- **URL:** `/admin-brilink/transaksi/{id_toko}`
- **Deskripsi:** Pusat input & daftar transaksi satu toko.
- **Isi:**
  - Dropdown pilih toko + tombol **pindah** (pindah konteks toko).
  - Ringkasan atas (Rp): transfer, tarik tunai, omset, adm bank, operasional, profit, total aset. Di bawahnya rincian saldo per platform: laci cash, BRI, Mandiri, BCA, QRIS, radar pulsa, Digipos.
  - Toolbar tabel: dropdown jumlah baris (10/15/25/50), **export Excel (laporan transaksi)**, **kirim ke WA**, **export sebagai struk** (→ `/admin-brilink/struk/cetak`), **export cashflow (Excel)**.
  - Filter: dropdown **jenis** (produk fisik, produk digital, tarik tunai, transfer, mode pulsa, fee brilink, pembayaran digital, operasional, pindah saldo, ambil saldo, hutang pelanggan), dropdown **bank/platform** (laci cash, BRI, Mandiri, BCA, QRIS, radar pulsa, Digipos), dropdown **pegawai**, filter **tanggal**.
  - Tombol **tambah transaksi** → popup dinamis: field berubah sesuai jenis transaksi (detail di Bagian 5 Aturan Bisnis).
  - Tabel: no, tanggal (+ nama pegawai, mis. "Budi, Sabtu 09/09/2026 jam…"), no transaksi, sumber dana, jenis, tipe transaksi, **saldo awal** (per platform terdampak), nominal, admin dalam, admin luar, adm bank, **saldo akhir** (per platform terdampak), keterangan, aksi (edit, hapus). Paging di bawah.
- **Data yang diinput:** transaksi (lihat jenis-jenisnya di Bagian 5).
- **Acceptance criteria:**
  - [ ] Setiap transaksi meng-update saldo platform terkait; saldo akhir = saldo awal ± nominal/admin sesuai jenis.
  - [ ] Ringkasan atas ter-update sesuai filter aktif.
  - [ ] Popup menampilkan field yang benar per jenis transaksi.

### Fitur: Kelola Data → Pindah Saldo
- **Prioritas:** must
- **URL:** pilih toko `/admin-brilink/store-pindah-saldo` → detail `/admin-brilink/pindah-saldo/{id_toko}`
- **Deskripsi:** Memindahkan saldo antar platform dalam satu toko (internal) atau antar toko (lintas cabang).
- **Isi detail:** dropdown pindah toko + keterangan toko aktif; filter tanggal awal–akhir + tombol cari & reset; total akumulasi pindah saldo; tabel pindah saldo.
  - Tombol **pemindahan internal** → popup: dari (platform: laci, BRI, Mandiri, Digipos, QRIS, dll), tujuan (platform), user pemindah (default akun utama/boss), nominal, operasional (pengirim / penerima / tidak ada), admin, keterangan.
  - Tombol **pemindahan lintas cabang** → popup sama + tambahan **toko pengirim** & **toko penerima**.
  - Tabel: no, user pemindah (+ tanggal/waktu), lintas transaksi atau bukan (dari mana ke mana), platform (mis. BRI→BRI), saldo pengirim (mis. 40k→38k), saldo penerima (mis. 11k→13k), nominal, operasional, keterangan, aksi (hapus).
- **Data yang diinput:** pemindahan saldo internal & lintas cabang.
- **Acceptance criteria:**
  - [ ] Saldo platform sumber berkurang & tujuan bertambah sesuai nominal (dan biaya operasional/admin bila ada).
  - [ ] Pemindahan lintas cabang memengaruhi saldo dua toko sekaligus dan konsisten.

### Fitur: Kelola Data → Ambil & Tambah Saldo
- **Prioritas:** must
- **URL:** pilih toko `/admin-brilink/ambil-saldo-store` → detail `/admin-brilink/ambil-saldo/{id_toko}`
- **Deskripsi:** Mencatat penambahan (setor) dan pengurangan (ambil) saldo pada satu platform.
- **Isi detail:** dropdown pindah toko + keterangan toko aktif; filter tanggal awal–akhir + cari & reset; total penambahan, total pengurangan, **balancing (penambahan − pengurangan)**; tabel.
  - Tombol **ambil saldo** → popup: dari (platform), nominal, admin, keterangan.
  - Tombol **tambah saldo** → popup: dari (platform), nominal, keterangan.
  - Tabel: no, user pemindah, sumber dana, saldo awal, nominal, admin, saldo akhir, keterangan, status, aksi.
- **Data yang diinput:** ambil saldo, tambah saldo.
- **Acceptance criteria:**
  - [ ] Tambah saldo menaikkan saldo platform; ambil saldo menurunkan (+ admin bila ada).
  - [ ] Balancing = total penambahan − total pengurangan pada rentang filter.

### Fitur: Kelola Data → Saldo Awal / Sumber Dana
- **Prioritas:** must
- **URL:** pilih toko `/admin-brilink/store-sumber-dana` → detail `/admin-brilink/sumber-dana/{id_toko}`
- **Deskripsi:** Master platform/sumber dana per toko beserta saldo awalnya.
- **Isi detail:** dropdown pindah toko + keterangan toko aktif.
  - Tombol **tambah data** → popup tambah master bank: jenis saldo (bank, e-wallet, dll), nama platform (mis. BRI), saldo, switch **jadikan saldo awal (on/off)**, keterangan.
  - Tombol **atur urutan sumber dana**: urutan platform bisa digeser (drag) di UI (mis. laci cash no.1 → no.3).
  - Filter cari (bank/e-wallet/server pulsa/dll) + tombol cari & clear.
  - Card per platform (laci cash, BRI, Mandiri, BCA, dll): saldo, saldo awal, tanggal update, keterangan.
- **Data yang diinput:** master sumber dana + saldo awal, urutan tampil.
- **Acceptance criteria:**
  - [ ] Platform baru muncul sebagai card & tersedia di dropdown sumber dana transaksi.
  - [ ] Urutan hasil drag tersimpan & konsisten dipakai di seluruh dropdown platform.

### Fitur: Utang Piutang → Catat Hutang
- **Prioritas:** should
- **URL:** `/admin-brilink/piutang`
- **Deskripsi:** Mencatat hutang pelanggan per cabang.
- **Isi:** dropdown pilih cabang + filter status (sudah lunas / belum lunas); tombol **+hutang baru** → popup: tanggal peminjaman, nominal, dropdown pilih pelanggan, deskripsi, centang **"catat sebagai pengeluaran di buku kas?"**; total hutang pelanggan; tabel per cabang: no, status, pelanggan, keterangan, catat pengeluaran, kolom **saldo bank** (dipecah 3 sub-kolom: rekening, saldo awal, saldo akhir), nominal, aksi.
- **Data yang diinput:** hutang pelanggan.
- **Acceptance criteria:**
  - [ ] Hutang tercatat dengan status; bila dicentang, otomatis muncul sebagai pengeluaran di buku kas.
  - [ ] Filter status memfilter tabel dengan benar.

### Fitur: Utang Piutang → Pelanggan
- **Prioritas:** should
- **URL:** `/admin-brilink/pelanggan`
- **Deskripsi:** Master data pelanggan (dipakai saat catat hutang & tagih via WA).
- **Isi:** tombol tambah pelanggan → popup: nama pelanggan, no WhatsApp, alamat; tabel: no, nama lengkap, no WhatsApp, alamat, aksi (edit/hapus).
- **Data yang diinput:** pelanggan.

### Fitur: Cetak Struk → Cetak Struk Transfer
- **Prioritas:** should
- **URL:** `/admin-brilink/struk/cetak`
- **Deskripsi:** Form cetak struk transfer.
- **Isi field:** Data pengirim: pilih dari master bank (isi rekening otomatis, boleh manual), nama bank pengirim (mis. BRI), nama pemilik rekening, no rekening pengirim. Data penerima: nama bank penerima, nama pemilik rekening, no rekening penerima. Detail transaksi: tanggal struk, jam struk, nominal transfer, admin bank, admin loket. Bawah: total bayar, footer text, tombol **cetak struk**.
- **Data yang diinput:** data struk transfer (sekali cetak; catatan apakah disimpan → Bagian 12).

### Fitur: Cetak Struk → Master Bank
- **Prioritas:** should
- **URL:** `/admin-brilink/struk/master-bank`
- **Deskripsi:** Master rekening bank untuk pengisian otomatis form struk.
- **Isi:** tombol tambah bank → popup: nama bank, nama pemilik rekening, no rekening; tabel: no, nama bank, pemilik rekening, no rekening, aksi (edit/delete); filter cari bank/rekening.
- **Data yang diinput:** master bank (rekening).

### Fitur: Cetak Struk → Pengaturan Struk
- **Prioritas:** could
- **URL:** `/admin-brilink/struk/pengaturan`
- **Deskripsi:** Konfigurasi header/footer struk per toko.
- **Isi:** form: nama toko, alamat, text footer (tampil di bawah struk), logo (upload maks 2 MB).
- **Data yang diinput:** pengaturan struk.

### Fitur: Pengeluaran → Pengeluaran Toko
- **Prioritas:** must
- **URL:** pilih toko `/admin-brilink/pengeluaran-store` → detail `/admin-brilink/pengeluaran/{id_toko}`
- **Deskripsi:** Catat pengeluaran operasional per toko.
- **Isi detail:** dropdown pindah toko + keterangan toko aktif; filter bulan & tahun + tombol cari; total pengeluaran toko; tombol **tambah pengeluaran** → popup: tanggal pengeluaran, nominal, keterangan; tabel: no, keterangan | tanggal, nominal, pembuat, aksi.
- **Data yang diinput:** pengeluaran.
- **Acceptance criteria:**
  - [ ] Pengeluaran mengurangi profit bersih & aset sesuai perhitungan dashboard.

### Fitur: Pengeluaran → Penggajian Karyawan
- **Prioritas:** should
- **URL:** `/admin-brilink/penggajian`
- **Deskripsi:** Kelola penggajian pegawai semua cabang.
- **Isi:** ringkasan: total gaji bulan ini (semua cabang), total gaji tahun ini (semua cabang), jumlah pegawai dibayar bulan ini, jumlah pegawai pending bulan ini; data penggajian per toko; tombol **tambah penggajian** → popup: pilih pegawai, periode, gaji pokok, tunjangan, potongan, total gaji, tanggal bayar, status, keterangan; filter bulan/tahun/toko; keterangan total penggajian toko per periode; tabel: no, pegawai, periode, gaji pokok, tunjangan, potongan, total gaji, tanggal bayar, status, aksi.
- **Data yang diinput:** penggajian.
- **Acceptance criteria:**
  - [ ] Total gaji = gaji pokok + tunjangan − potongan.
  - [ ] Ringkasan dibayar vs pending sesuai status baris pada periode terpilih.

### Fitur: Pengaturan → Manajemen Toko & User
- **Prioritas:** must
- **URL:** `/admin-brilink/pengaturan/user` (detail user: `/admin-brilink/detail-user/{id_toko}`)
- **Deskripsi:** Kelola metode supervisor, daftar toko, dan user per toko.
- **Isi:**
  - **Pilih Metode Supervisor:** dropdown — "satu supervisor untuk semua cabang" atau "setiap cabang punya supervisor sendiri" (disertai penjelasan). Keterangan supervisor pusat aktif (mis. "Budi (Toko A)") + tombol ganti & hapus.
  - Tabel toko: no, **24 jam?** (switch aktif/nonaktif), nama toko, total pegawai, aksi **Kelola** (→ detail user) & **perbarui**.
  - **Detail user toko:** tombol tambah user; tabel user: no, nama, nama lengkap, nama depan, nama belakang, username, no WA, role (admin/user), status akun (aktif/tidak), aksi (admin: hanya edit; user: edit + aktif/nonaktif).
- **Data yang diinput:** metode supervisor, toko (status 24 jam), user pegawai.
- **Acceptance criteria:**
  - [ ] Ubah metode supervisor mengubah cara supervisor di-assign (pusat vs per cabang).
  - [ ] User baru bisa login sesuai role & status akun.

### Fitur: Pengaturan → Admin Otomatis
- **Prioritas:** should
- **URL:** `/admin-brilink/pengaturan/admin-otomatis`
- **Deskripsi:** Aturan pengisian otomatis nominal admin berdasarkan range nominal transaksi (dihitung di sisi browser, instan).
- **Isi:** pilih toko + switch status admin otomatis (aktif/nonaktif); form tambah aturan:
  - **Tarik tunai:** nominal dari, nominal sampai, nominal admin, tipe admin (dalam/luar).
  - **Transfer:** tipe transfer (sesama bank / antar bank / e-wallet), nominal dari, nominal sampai, nominal admin, tipe admin loket (dalam/luar).
  - Dua tabel terpisah: aturan tarik tunai (no, nominal dari, nominal sampai, admin, tipe, aksi) & aturan transfer (no, tipe transfer, nominal dari, nominal sampai, admin loket, aksi).
- **Data yang diinput:** aturan admin otomatis.
- **Acceptance criteria:**
  - [ ] Saat input transaksi, admin terisi otomatis sesuai range nominal & aturan aktif toko tsb.

### Fitur: Pengaturan → Hak Akses Pegawai
- **Prioritas:** should
- **URL:** `/admin-brilink/akses`
- **Deskripsi:** Checklist permission per fitur untuk role pegawai. Tombol **simpan perubahan**.
- **Grup permission (checklist):** dashboard (filter tanggal, filter total transaksi, lihat omset, lihat potongan bank, lihat profit, lihat detail chart); transaksi (lihat total aset, lihat profit, hapus transaksi, edit transaksi, laporan excel transaksi, total profit laporan WA); pindah saldo (hapus, tambah); ambil & tambah saldo (ambil saldo tambah, tambah saldo, ambil saldo hapus); saldo awal (tambah saldo kas, edit saldo kas, hapus saldo kas); kasir/produk fisik (lihat modal fisik, edit transaksi fisik, hapus transaksi fisik); data produk/produk fisik (tambah produk, edit produk, kurangi stok, tambah stok).

### Fitur: Pengaturan → Hak Akses Supervisor
- **Prioritas:** should
- **URL:** `/admin-brilink/akses-supervisor`
- **Deskripsi:** Checklist permission per fitur untuk role supervisor, dikelompokkan per section. Tombol **simpan perubahan**.
- **Section & permission:**
  - **Menu Utama:** Dashboard (lihat aset cash, profit kotor, profit bersih, laporan tahunan, lihat saldo, pot bank+operasional, total transaksi, laporan bulanan, total aset, pengeluaran, omset, ringkasan seluruh outlet); Transaksi (tambah transaksi, cetak excel/cashflow, generate laporan WA, hapus transaksi, lihat profit, edit transaksi, lihat total aset); Kasir (kasir).
  - **Kelola Data:** Pindah saldo (tambah pemindahan, hapus pemindahan, pemindahan lintas cabang); Ambil & tambah saldo (ambil saldo, tambah saldo, hapus data); Saldo awal (tambah data, edit data).
  - **Operasional Data:** Pengeluaran (tambah, edit, hapus).
  - **Produk Fisik:** Data produk (tambah produk, lihat harga modal, edit produk, kelola stok/opname, hapus produk, cetak excel); Master kategori; Rekap transaksi; Data transaksi fisik; Riwayat stok.
  - **Utang Piutang:** Pelanggan (tambah, edit, hapus pelanggan); Catatan hutang (tambah hutang baru, update status lunas, tagih via WA).

### Fitur: Laporan Digital → Laporan Transaksi
- **Prioritas:** should
- **URL:** `/admin-brilink/laporan/{id_toko}`
- **Deskripsi:** Export laporan transaksi digital per toko.
- **Isi:** dropdown pindah toko + keterangan toko aktif; filter: pilih pegawai, pilih bank, tanggal awal, jam awal, tanggal akhir, jam akhir; tombol **export Excel**.
- **Data yang diinput:** tidak ada (read-only + export).

---

## 4. Alur Pengguna / User Journey (wajib)

### Alur: Input transaksi harian (inti)
1. Pegawai buka `/admin-brilink/transaksi-store`, pilih card toko yang dikelola.
2. Masuk `/admin-brilink/transaksi/{id_toko}`; sistem menampilkan ringkasan & saldo tiap platform.
3. Klik **tambah transaksi**, pilih **jenis** → form menyesuaikan field.
4. Isi nominal & admin (admin bisa terisi otomatis bila Admin Otomatis aktif dan nominal masuk range).
5. Simpan → sistem menghitung saldo akhir tiap platform terdampak, menambah baris tabel (saldo awal→akhir), dan meng-update ringkasan.
6. Selesai — transaksi tampil di tabel & terhitung di dashboard/laporan.

### Alur: Pindah saldo lintas cabang
1. Buka `/admin-brilink/store-pindah-saldo`, pilih toko.
2. Klik **pemindahan lintas cabang**, isi toko pengirim & penerima, platform asal & tujuan, nominal, operasional, admin, keterangan.
3. Simpan → saldo toko pengirim berkurang, toko penerima bertambah; tercatat di tabel kedua toko.

### Alur: Setor/ambil saldo & balancing
1. Buka `/admin-brilink/ambil-saldo-store`, pilih toko.
2. **Tambah saldo** (setor) atau **ambil saldo**; isi platform, nominal, (admin), keterangan.
3. Sistem update saldo platform & hitung balancing = total tambah − total ambil.

### Alur: Cetak struk transfer
1. Buka `/admin-brilink/struk/cetak` (atau via tombol "export sebagai struk" dari transaksi).
2. Pilih rekening pengirim dari master bank (atau isi manual), isi data penerima & detail transaksi.
3. Klik **cetak struk** → struk siap cetak dengan header/footer dari Pengaturan Struk.

### Alur: Penggajian pegawai
1. Buka `/admin-brilink/penggajian`, klik **tambah penggajian**.
2. Pilih pegawai, periode; isi gaji pokok, tunjangan, potongan → total gaji terhitung; set tanggal bayar & status.
3. Simpan → ringkasan (dibayar/pending) & total per toko ter-update.

### Alur: Atur hak akses
1. Owner buka `/admin-brilink/akses` (pegawai) atau `/admin-brilink/akses-supervisor` (supervisor).
2. Centang permission per fitur/section, klik **simpan perubahan**.
3. Role terkait hanya bisa mengakses fitur yang dicentang.

### Alur: Monitoring dashboard
1. Owner buka `/admin-brilink/dashboard`, set filter tahun/bulan/tanggal.
2. Lihat ringkasan gabungan; pada card cabang pilih pegawai (atau "semua pegawai") & toggle tahunan/bulanan.
3. Klik **mode transaksi** untuk lompat ke transaksi cabang tsb.

---

## 5. Aturan Bisnis (wajib)

**Field popup per jenis transaksi (fitur Transaksi):**
- **Tarik tunai:** sumber dana (laci), terima dana (bank), tipe admin (dalam/luar), nominal, admin dalam, admin luar, keterangan.
- **Transfer:** tipe transaksi (sesama bank, antar bank, e-wallet, BPJS, PDAM, VA, internet, lainnya), sumber dana, terima dana, nominal, admin loket, admin bank, keterangan.
- **Jasa transfer:** terima dana, admin, keterangan.
- **Mode pulsa:** sumber dana, terima dana, harga jual, harga modal, keterangan.
- **Fee agen** (mis. fee BRILink): terima dana, nominal, keterangan.
- **Pembayaran digital:** tipe transaksi, sumber dana, terima dana, nominal modal, nominal jual.
- **Operasional:** rekening operasional, nominal, keterangan.

**Sumber kebenaran saldo — LEDGER MUTASI (keputusan):**
- Saldo tiap platform TIDAK disimpan sebagai angka yang di-overwrite. Saldo dihitung dari **akumulasi mutasi**: setiap transaksi, pindah saldo, ambil/tambah saldo mencatat baris mutasi (platform, delta, saldo awal→akhir, waktu, sumber).
- Alasan: auditable, anti selisih, saldo awal→akhir di tabel selalu bisa direkonstruksi & dicocokkan. Saldo "sekarang" = saldo awal platform + Σ mutasi.
- Konsekuensi teknis (untuk DB/BE): butuh tabel mutasi terpusat + index (platform, waktu) agar perhitungan saldo & dashboard tetap cepat (anti N+1: agregasi via query, bukan loop per platform).

**Perhitungan keuangan (keputusan PM — model standar agen BRILink; bisa disetel di aturan bisnis):**
- **Omset** = total nominal (throughput) transaksi layanan pada periode/filter — nilai uang yang diputar (bukan profit).
- **Profit kotor** = akumulasi margin per transaksi sebelum potongan:
  - Tarik tunai → admin dalam + admin luar (pendapatan admin agen).
  - Transfer → admin loket.
  - Jasa transfer → admin.
  - Mode pulsa → harga jual − harga modal.
  - Fee BRILink → nominal fee.
  - Pembayaran digital → nominal jual − nominal modal.
- **Pot bank + ops** = potongan bank (admin bank / adm bank) + biaya operasional (mis. operasional pada pindah saldo) pada periode.
- **Profit** (profit kotor bersih operasional) = profit kotor − pot bank+ops.
- **Profit bersih** = profit − pengeluaran (termasuk pengeluaran toko & penggajian bila dicatat sebagai pengeluaran).
- **Aset cash** = saldo platform tunai (laci cash). **Aset saldo** = total saldo platform non-tunai (bank/e-wallet/server pulsa). **Total aset** = aset cash + aset saldo.
- **Balancing ambil/tambah saldo** = total penambahan − total pengurangan (pada rentang filter).
- **Admin otomatis:** saat nominal transaksi masuk salah satu range aturan aktif toko, field admin terisi otomatis (dihitung di browser, tanpa loading).

> Rumus di atas ditetapkan PM atas arahan user ("atur enaknya"). Bila pemilik domain ingin membedakan (mis. omset = profit kotor), cukup ubah di sini — struktur ledger tidak berubah.

> **Dikonfirmasi dari contoh export (`docs/laporan_excel_*.xlsx`):** profit/margin per transaksi = **Total Admin = Admin Dalam + Admin Luar (Admin Cash) − Potongan Bank (Adm Bank)**. Contoh: transfer nominal 30.000 → admin dalam 0, admin luar 3.000, potongan bank 1.000 → Total Admin 2.000. Ini sumber "profit kotor" & "pot bank+ops" di dashboard. BE/FE ikuti persis; kolom "Tipe" (Keluar/Masuk) = arah kas, beda dari "tipe transfer" (sesama/antar bank) di popup input.

**Aturan akses & operasional:**
- Hak akses pegawai & supervisor mengikuti checklist permission; user hanya bisa mengakses fitur yang dicentang.
- Metode supervisor: satu pusat untuk semua cabang **atau** satu per cabang (eksklusif).
- User role `admin` di daftar user hanya bisa di-edit; role `user` bisa di-edit + diaktif/nonaktifkan.
- Hutang yang dicentang "catat sebagai pengeluaran" otomatis muncul di buku kas pengeluaran.
- Data selalu terikat konteks **toko** (`{id_toko}`); dropdown "pindah toko" mengganti konteks tanpa kehilangan filter yang wajar.
- Upload logo struk maksimal 2 MB.
- Semua nominal uang dalam Rupiah (integer, tanpa desimal sen); hindari floating point untuk uang.

---

## 6. Catatan Data (user TIDAK merancang database)

PM & DB Engineer menurunkan entitas dari fitur di atas. Entitas inti yang tersirat (referensi awal, bukan skema final):
- **store/toko** (punya flag 24 jam, milik owner) dan **user/pegawai** (role admin/user, status akun, terhubung ke toko) — relasi banyak pegawai per toko.
- **supervisor / metode supervisor** (pusat vs per-cabang).
- **sumber_dana/platform per toko** (jenis: bank/e-wallet/server pulsa/laci cash; saldo, saldo awal, urutan tampil).
- **transaksi** (banyak jenis; terhubung ke toko, pegawai, platform sumber & tujuan; menyimpan nominal, admin dalam/luar/loket/bank, saldo awal & akhir per platform, keterangan, waktu).
- **pindah_saldo** (internal & lintas cabang; platform asal/tujuan, toko asal/tujuan, operasional, admin).
- **ambil_tambah_saldo** (platform, nominal, admin, jenis tambah/ambil, saldo awal/akhir).
- **pengeluaran** (toko, tanggal, nominal, keterangan, pembuat).
- **penggajian** (pegawai, periode, komponen gaji, status bayar).
- **pelanggan** & **hutang** (status lunas, keterkaitan ke pengeluaran opsional).
- **master_bank** (rekening untuk struk) & **pengaturan_struk** per toko.
- **aturan_admin_otomatis** (tarik tunai & transfer, range nominal, per toko).
- **permission/hak_akses** (pegawai & supervisor, per fitur).

- **Estimasi volume (asumsi PM):** transaksi adalah tabel terpanas — bisa ribuan baris/bulan per toko × banyak toko. Butuh index pada (toko, tanggal), (toko, pegawai), (toko, jenis), (toko, platform) untuk filter & dashboard. **Rawan N+1** pada dashboard (agregasi per cabang/pegawai) dan tabel transaksi (join pegawai/platform) → wajib eager loading + agregasi query, bukan loop.
- **Data terhubung antar fitur:** saldo platform diubah oleh transaksi, pindah saldo, ambil/tambah saldo — sumber kebenaran = **tabel mutasi/ledger saldo tunggal** (`mutasi_saldo`: platform, delta, saldo_awal, saldo_akhir, ref transaksi, waktu). Lihat Bagian 5.
- **Multi-tenant (SaaS):** SETIAP tabel domain wajib punya kolom **`tenant_id`** (dan umumnya `store_id`/`outlet_id` di bawahnya). Semua query difilter `tenant_id` — tidak ada data lintas tenant. Index gabungan diawali `tenant_id` (mis. `(tenant_id, outlet_id, waktu)`) agar isolasi + performa terjaga. Entitas tenant: `tenant` (pemilik/langganan) → `outlet` (toko) → `user`.

---

## 7. Kebutuhan Non-Fungsional

- **Performa:** dashboard & tabel transaksi harus responsif meski data besar; hindari N+1 (agregasi di query + index). Admin otomatis dihitung di browser (instan).
- **Keamanan:** autentikasi login (JWT/session); otorisasi berbasis permission per role (pegawai/supervisor/admin); **isolasi multi-tenant wajib** — setiap request tervalidasi `tenant_id`, tidak ada kebocoran data lintas tenant; data sensitif keuangan.
- **Skala:** SaaS multi-tenant — banyak tenant × banyak outlet × banyak transaksi; desain tahan penambahan tenant/outlet & pertumbuhan transaksi (index diawali `tenant_id`, agregasi via query).
- **Target device:** web responsif — **desktop DAN mobile** (keduanya didukung). Pegawai bisa input transaksi di lapangan via HP; tabel padat harus tetap terbaca di layar kecil (scroll horizontal / kartu adaptif).

---

## 8. Preferensi Frontend

- **Arahan desain (keputusan user — WAJIB):** UI **TIDAK boleh terlihat seperti SaaS kebanyakan**. Pakai **perpaduan 4 gaya**: **neumorphism + modern-gradient + glassmorphism + fintech-style**. Target: terlihat premium, modern, khas finansial, dan berbeda.
- **Cara memadukan (panduan FE, jangan asal tumpuk):**
  - **Fondasi = modern-gradient:** latar gelap sinematik dengan mesh/gradient warna kaya (mis. violet→magenta→cyan) sebagai kanvas utama.
  - **Kartu & panel = glassmorphism:** frosted glass (blur + transparansi + border tipis bercahaya) untuk card KPI, popup, panel filter — mengambang di atas gradient.
  - **Kontrol & aksen = neumorphism (halus, selektif):** soft-shadow lembut untuk tombol utama, toggle, switch, segmented control (tahunan/bulanan) agar terasa "tactile" — jangan berlebihan sampai kontras rendah/aksesibilitas turun.
  - **Bahasa data = fintech-style:** angka presisi (tabular/monospaced numerals), KPI tile rapi, sparkline, status pill, warna profit/loss (hijau/merah) yang jelas, hierarki tipografi tegas untuk padat data.
- **Konsistensi:** satu design token (palette, radius, blur, shadow) dipakai lintas halaman; kontras teks tetap aksesibel di atas gradient (perhatikan keterbacaan angka). Dark mode sebagai default; pertimbangkan light mode.
- **Referensi tema katalog terkait:** `modern-gradient`, `glassmorphism`, `neumorphism`, `fintech-style` (FE gabungkan, bukan pilih salah satu). FE boleh konfirmasi ke user bila ada trade-off keterbacaan.
- **Bahasa teks UI:** `id` (Indonesia) → `fe_language: id`.

---

## 9. Integrasi Eksternal

- **WhatsApp:** fase ini **UI saja, tanpa integrasi nyata** — sediakan tombol/aksi "kirim ke WA" + preview isi pesan (laporan transaksi / tagih hutang). Integrasi backend (wa.me atau WA API) ditunda.
- **Export Excel — WAJIB ikuti contoh nyata di `/docs`.** Jangan mengarang format; baca file berikut sebelum membangun tiap export (kolom, ringkasan, layout harus persis):
  - `docs/laporan_transaksi_*.xlsx` — **Laporan Transaksi Harian**: header (tanggal, outlet), blok STATISTIK TRANSAKSI (total transaksi, tarik tunai, transfer, mode pulsa, pembayaran virtual, fee, jasa transfer, profit digital), blok SUMBER DANA (saldo per platform), lalu tabel transaksi (No, Tanggal+pegawai, No Transaksi, Sumber Dana `asal → tujuan`, Jenis, Tipe `Keluar/Masuk`, Saldo Awal, Nominal, Admin Dalam, Admin Luar, Adm Bank, Saldo Akhir, Keterangan, Status).
  - `docs/laporan_excel_*.xlsx` — **Laporan Transaksi Digital**: tabel (No, Transaksi Details, Jenis Transaksi, Sumber Dana, Sumber Dana Tujuan, Nominal, Admin Dalam, Admin Cash, Potongan Bank, **Total Admin**).
  - `docs/cashflow_*.xlsx` — **Laporan Cashflow**: RINGKASAN SALDO PER BANK (Bank, Saldo Awal, Debit, Kredit, Saldo Akhir + TOTAL) & DETAIL TRANSAKSI PER BANK (grid Debit/Kredit/Jasa per platform).
- **Cetak struk:** thermal 80mm (lihat Bagian 12 no.5).
- Tidak ada payment gateway.

---

## 10. Di Luar Lingkup (Out of Scope)

- Tidak ada aplikasi mobile native — cukup web responsif (desktop + mobile).
- Tidak ada integrasi langsung ke sistem bank/jaringan agen (pencatatan manual oleh agen).
- Integrasi WhatsApp nyata **DITUNDA** (fase ini UI saja).
- Fitur **Produk Fisik / Kasir / Stok** (data produk, master kategori, rekap transaksi, data transaksi fisik, riwayat stok) **DITUNDA** — hanya muncul di daftar permission, tidak dibangun fase ini. Checklist permission-nya tetap ditampilkan di UI Hak Akses, tapi fitur di baliknya belum ada.
- **Produk digital** (jenis transaksi) **DITUNDA** — tetap tampil di dropdown jenis, namun field input & logikanya belum dirinci/dibangun fase ini.

---

## 11. Konfigurasi SDLC & Arsitektur Teknis

Diatur di `docs/sdlc.config.yml`. Keputusan stack untuk proyek ini:

- **Frontend:** **Next.js** (App Router, TypeScript) — SSR/CSR, konsumsi REST/JSON API dari backend. Mengeksekusi arahan desain Bagian 8.
- **Backend:** **Golang** (sesuai harapan user). Rekomendasi PM: **Go + router ringan (chi/Fiber) + pgx + sqlc**. Alasan: aplikasi keuangan dengan **ledger mutasi** & agregasi dashboard multi-outlet menuntut throughput & konkurensi tinggi; `sqlc` menghasilkan query type-safe dari SQL mentah (selaras `db/script/`, lean, anti-N+1, tanpa ORM berat). Go dipisah bersih dari Next.js (FE murni UI).
  - _Alternatif yang ditimbang:_ NestJS / Next.js API routes → ditolak karena user berharap Go dan kebutuhan performa ledger lebih pas di Go.
- **Database:** **PostgreSQL** — integritas transaksi keuangan, constraint kuat, agregasi cepat, cocok multi-tenant (index diawali `tenant_id`).
- **Struktur folder (monorepo):**
  ```
  /backend      → Golang API (chi/Fiber + pgx + sqlc)
  /frontend     → Next.js (App Router, TS)
  /db           → db/script/ (struktur) & db/seed/ (seeder) — DDL per tabel
  /docs         → dokumentasi produk (file ini) + sdlc.config.yml
  /memory       → memory SDLC (versioned)
  /revisi       → laporan revisi QA (BE/FE)
  ```
- **Mode SDLC:** `manual` (trigger tiap fase), `report_language: id`, `fe_language: id`.

> Nilai di atas dituangkan ke `docs/sdlc.config.yml` (backend: go, frontend: nextjs, database: postgresql) agar tiap role membaca stack yang benar.

---

## 12. Keputusan (sudah diselesaikan bersama user)

Pertanyaan terbuka PM sudah dijawab + arahan lanjutan user. Ringkasan keputusan yang mengikat fase DB/BE/FE:

1. **Akun utama = ADMIN.** Nama role tertinggi/pemilik adalah **ADMIN** (di atas supervisor). Beda dari sub-role `admin` di tabel user tiap toko ("admin toko"). Lihat Bagian 2.
2. **Produk Fisik / Kasir / Stok → DITUNDA.** Tidak dibangun fase ini; checklist permission-nya tetap tampil di UI. Lihat Bagian 10.
3. **Saldo → LEDGER MUTASI.** Sumber kebenaran saldo dari akumulasi mutasi, bukan angka yang di-overwrite. Lihat Bagian 5 & 6.
4. **Rumus profit/omset/pot bank+ops → ditetapkan PM** (model standar agen keuangan). Lihat Bagian 5; bisa disetel bila pemilik domain minta beda.
5. **Cetak struk → keputusan PM:** form cetak menghasilkan struk **format thermal 80mm** dengan header/footer dari Pengaturan Struk; tiap cetak **disimpan sebagai riwayat** agar bisa dicetak ulang. (Fase ini fokus UI + preview struk.)
6. **WhatsApp → UI saja**, tanpa integrasi nyata (tombol + preview pesan). Lihat Bagian 9 & 10.
7. **Arsitektur → SaaS MULTI-TENANT (revisi).** Produk digeneralkan jadi platform **Ledgerin** untuk banyak pemilik usaha; tiap tenant terisolasi penuh. Semua data domain terikat **`tenant_id`** (→ `outlet_id` → `user`). Lihat Bagian 1, 2, 6, 7.
8. **Produk digital → DITUNDA.** Tetap di dropdown jenis, field & logika belum dibangun fase ini.
9. **Target device → desktop + mobile** (web responsif). Lihat Bagian 7.
10. **Nama produk → "Ledgerin"** (repo: `Ledgerin-Agent-Banking`) — general, bukan spesifik BRILink; jenis transaksi & sumber dana konfigurable per tenant. Lihat Bagian 1.
13. **Format export → ikuti contoh nyata `.xlsx` di `/docs`** (jangan mengarang) — laporan transaksi harian, laporan digital, cashflow. Lihat Bagian 9.
11. **Gaya FE → blend neumorphism + modern-gradient + glassmorphism + fintech-style** (bukan tampilan SaaS biasa). Lihat Bagian 8.
12. **Stack → Next.js (FE) + Golang (BE, chi/Fiber + pgx + sqlc) + PostgreSQL**, monorepo `/backend` `/frontend`. Lihat Bagian 11.

**Catatan URL:** path boleh disesuaikan FE/BE (tidak wajib sama `.txt`), asalkan pola & maksud fitur tetap. Lihat catatan di Bagian 3.
