# Laporan Revisi FE — v1
Tanggal: 2026-08-01
Penguji: QA

Lingkungan uji: FE Next.js production build port 3000 · API port 8080 · PostgreSQL 16 (docker, seeder penuh). Diperiksa di Chrome sebagai owner (`budi@agenjaya.id`), pegawai (`eko@agenjaya.id`, Gresik Pusat), dan owner tenant baru hasil registrasi.

Catatan: seluruh 22 halaman dibuka dan dibandingkan dengan `docs/ledgerin.md`. Tata letak, isi tabel, filter, empty state, bahasa Indonesia, penguncian menu per role, dan pola request (tanpa duplikasi/N+1) **lolos**. Temuan di bawah adalah sisa celah.

---

## Temuan 1: Tenant baru terkunci — tidak ada cara membuat toko pertama dari UI
- severity: blocker
- status: open
- langkah reproduksi:
  1. Buka `/register`, daftarkan usaha baru (mis. `qa.owner@barunih.id`).
  2. Masuk sebagai owner baru tersebut.
  3. Buka menu apa pun yang butuh toko, mis. **Transaksi**.
  4. Ikuti petunjuk yang muncul: buka **Pengaturan → Manajemen Toko & User**.
- ekspektasi: ada tombol **+ Tambah toko** di Manajemen Toko & User (endpoint `POST /outlets` sudah tersedia dan berfungsi), atau wizard onboarding sesuai user journey 1 di `plan_v2.md`: "daftar → tenant + owner dibuat → wizard singkat: buat outlet pertama + sumber dana awal".
- aktual: halaman Manajemen Toko & User hanya menampilkan pemilih metode supervisor dan kotak **"Belum ada toko"** — tanpa tombol tambah apa pun. Empty state di `/transaksi` berbunyi *"Tambahkan toko terlebih dahulu di menu Pengaturan → Manajemen Toko & User"*, yaitu menyuruh user melakukan sesuatu yang tidak bisa dilakukan UI. Tenant baru tidak bisa memakai produk sama sekali.
- bukti: `frontend/src/app/(app)/pengaturan/user/page.tsx` tidak pernah memanggil `POST /outlets`, `PUT /outlets/{id}`, maupun `DELETE /outlets/{id}`; satu-satunya `method: "POST"` di berkas itu adalah penugasan supervisor (baris 158). Screenshot: dashboard tenant baru kosong, `/transaksi` menampilkan pesan pengalihan, `/pengaturan/user` menampilkan "Belum ada toko" tanpa aksi.
- saran: tambahkan tombol **+ Tambah toko** (nama, alamat, switch 24 jam) di Manajemen Toko & User, plus aksi **Perbarui** dan **Hapus** per baris toko sesuai `docs/ledgerin.md` baris 179 ("aksi **Kelola** (→ detail user) & **perbarui**").

## Temuan 2: Dashboard tenant tanpa toko tampil kosong melompong tanpa penjelasan
- severity: major
- status: open
- langkah reproduksi: masuk sebagai owner tenant yang belum punya toko, buka `/dashboard`.
- ekspektasi: empty state yang menjelaskan keadaan dan mengarahkan ke pembuatan toko pertama — seperti yang sudah dilakukan halaman `/transaksi`.
- aktual: hanya judul "Dashboard", filter periode, lalu judul "RINCIAN PER CABANG" di atas ruang kosong. Tidak ada kartu KPI, tidak ada pesan, tidak ada tombol.
- catatan: sebagian penyebabnya di BE (lihat Temuan 6 laporan BE v1 — bentuk respons `/dashboard/summary` berbeda saat belum ada outlet sehingga `data.summary` menjadi `undefined`). FE tetap perlu menangani daftar outlet kosong secara eksplisit.

## Temuan 3: Kartu per cabang di dashboard membocorkan angka yang izinnya dicabut
- severity: major
- status: open
- langkah reproduksi:
  1. Masuk sebagai `eko@agenjaya.id` (role `staff`).
  2. Buka `/dashboard`.
  3. Bandingkan barisan kartu KPI atas dengan kartu "Rincian per cabang" di bawahnya.
- ekspektasi: baris **Profit kotor**, **Pot bank + ops**, **Pengeluaran**, dan **Profit bersih** ikut disembunyikan, sama seperti kartu KPI atas yang sudah benar menyembunyikan Profit Kantor / Pengeluaran / Profit Bersih.
- aktual: kartu cabang menampilkan `Profit kotor Rp -36.500`, `Pot bank + ops Rp 34.000`, `Pengeluaran Rp 200.000`, `Profit bersih Rp -270.500` kepada pegawai yang izinnya `false`.
- bukti: `GET /me` untuk user tersebut mengembalikan `dashboard.view_profit: false` dan `dashboard.view_bank_fee: false`. Di `frontend/src/app/(app)/dashboard/page.tsx`, komponen `OutletCard` menyusun array `rows` tanpa satu pun pemeriksaan `can(...)`, padahal blok KPI di atasnya memakainya.
- saran: saring `rows` dengan `can()` memakai key yang sama dengan kartu KPI (`dashboard.view_gross_profit`, `dashboard.view_bank_fee`, `dashboard.view_expense`, `dashboard.view_net_profit`, `dashboard.view_omset`, `dashboard.view_total_asset`).

## Temuan 4: Modal tembus pandang — isi halaman terlihat menembus form dan tulisan bertumpuk
- severity: major
- status: open
- langkah reproduksi:
  1. Buka `/transaksi/3`.
  2. Klik **+ Tambah transaksi**.
- ekspektasi: panel modal cukup pekat sehingga form terbaca jelas; kontras teks tetap tinggi (syarat wajib di `themes/theme-selection.md` dan peringatan eksplisit di `themes/glassmorphism.md`: "Kontras teks rendah di atas kaca — beri layer gelap tipis di belakang teks").
- aktual: kartu KPI dan panel "Saldo per platform" di belakang terlihat menembus badan modal. Label **Sumber dana** bertumpuk dengan kartu KPI, dan area **Nominal / Terima dana** tercampur dengan angka "49" dari kartu Jumlah Transaksi serta teks "Saldo: 17.907.000". Form jadi sulit dibaca dan terkesan rusak.
- bukti: komponen `Modal` di `frontend/src/components/ui.tsx` memakai kelas `glass` (latar `rgba(255,255,255,.055)` + `backdrop-filter: blur(20px)`) untuk badan dialog di atas overlay `bg-black/70 backdrop-blur-sm`. Screenshot terlampir di sesi uji.
- saran: beri badan modal latar pekat (mis. `--color-surface` dengan opasitas tinggi) dan sisakan efek kaca hanya pada tepinya, atau naikkan opasitas overlay + tambahkan lapisan gelap di belakang konten modal.

## Temuan 5: Aksi "Edit" tidak ada di empat tempat, padahal endpoint & permission-nya sudah tersedia
- severity: major
- status: open
- langkah reproduksi & ekspektasi per kasus:
  1. **Transaksi** — `/transaksi/3`, kolom Aksi hanya berisi **Batalkan**. `docs/ledgerin.md` baris 69 menyebut kolom "aksi (**edit**, hapus)", permission `transaction.edit` ada di katalog, dan `PUT /transactions/{documentID}` sudah diuji berfungsi (menghasilkan dokumen pengganti sesuai D27).
  2. **Pengeluaran Toko** — `/pengeluaran/3`, kolom Aksi hanya **Hapus**. Permission `expense.edit` ada, `PUT /expenses/{id}` berfungsi.
  3. **Saldo Awal / Sumber Dana** — `/sumber-dana/3`, tiap kartu hanya punya **Hapus**. Permission `funding_source.edit` ("Edit data") ada dan `docs/ledgerin.md` baris 210 mencantumkan "Saldo awal (tambah data, **edit data**)". `PUT /funding-sources/{id}` berfungsi.
  4. **Penggajian** — `/penggajian`, aksi hanya **Bayar/Pending** dan **Hapus**. `PUT /payrolls/{id}` tersedia.
- aktual: keempat endpoint `PUT` tersebut tidak pernah dipanggil FE. Satu-satunya cara memperbaiki salah ketik adalah hapus lalu buat ulang — yang untuk transaksi berarti kehilangan jejak koreksi yang sebenarnya sudah dirancang lewat `replaces_document_id`.
- bukti: pencarian `method: "PUT"` per halaman → `sumber-dana` 0, `pengeluaran` 0, `transaksi` 0, `penggajian` 0 (bandingkan `pelanggan` 1, `struk/master-bank` 1, `pengaturan/user/[outletId]` 1).
- saran: kerjakan minimal kasus 1–3 (yang tertulis eksplisit di dokumentasi). Untuk transaksi, modal `TransactionForm` sudah bisa dipakai ulang dengan nilai awal dari baris yang dipilih..
