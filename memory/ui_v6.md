# UI & Tema Frontend (v2)

Acuan: `plan_v2.md` (fitur & alur), **`api_v2.md`** (kontrak endpoint, base path `/api`), `decisions_v3.md` (aturan bisnis).
Stack: Next.js 16.2 App Router, React 19.2, TypeScript strict, Tailwind CSS v4, SWR.

## 1. Keputusan tema

**Tema utama: `fintech-style` (dominan).**
**Aksen: `glassmorphism`** — hanya untuk tabel dan panel sekunder.

Alasan:
- Produk ini dipakai untuk mencocokkan uang fisik dengan catatan. Yang paling penting adalah **angka terbaca cepat dan dipercaya**, bukan ornamen. `fintech-style` tepat: satu warna brand kuat, angka tabular besar, warna semantik hijau/merah.
- User secara eksplisit menolak dominasi gradasi ("buat simple saja jangan terlalu over"), sehingga latar mesh-gradient dari `modern-gradient` **dibuang** dan diganti latar gelap rata + grid tipis nyaris tak terlihat.
- `glassmorphism` tetap dipakai karena user memintanya untuk "table dan beberapa card" — panel kaca bening di atas latar gelap. Dibatasi ke tabel, toolbar filter, modal, dan kartu sekunder agar tidak mengalahkan kartu fintech.
- `neumorphism` **dihapus total** dari versi sebelumnya. `theme-selection.md` melarang mencampur neumorphism dan glassmorphism (bahasa cahaya bertabrakan); karena user minta glass eksplisit, neumorphism yang dikorbankan. Kelas `.neu` dipertahankan namanya tetapi sekarang berarti "kontrol solid" (permukaan rata + border), bukan emboss.

Jumlah gaya dalam produk: 2 (fintech + glass) — di bawah batas maksimal 3.

## 2. Design token (`src/app/globals.css`)

| Token | Nilai | Pemakaian |
|---|---|---|
| `--color-canvas` | `#080d16` | latar halaman |
| `--color-surface` | `#0f1725` | sidebar, header, `<option>` |
| `--color-surface-2` | `#16202f` | kontrol `.neu` |
| `--color-line` | `#23304a` | border kontrol |
| `--color-brand` | `#2f6bff` | satu-satunya warna aksi (tombol utama, fokus, nav aktif) |
| `--color-profit` / `--color-loss` | `#22c55e` / `#f43f5e` | angka positif/negatif |
| `--color-warn` / `--color-info` / `--color-violet` | `#f59e0b` / `#22d3ee` / `#8b5cf6` | pembeda kategori KPI |
| `--radius-card` / `--radius-control` | 18px / 12px | satu skala radius |

**Tipografi diperbesar** (permintaan user: font kurang besar):
`:root { font-size: 17px }` plus skala Tailwind di-override — `text-xs` 0.8125rem (≈13,8px), `text-sm` 0.9375rem (≈15,9px), `text-base` 1.0625rem (≈18px). Seluruh `text-[11px]`/`text-[10px]` yang tersisa dari versi sebelumnya dihapus; isi tabel naik dari `text-xs` ke `text-sm`. Judul halaman `text-2xl`→`text-3xl` bold.

Angka finansial selalu memakai `.num` (`font-variant-numeric: tabular-nums`) supaya kolom rupiah rata secara vertikal.

## 3. Kelas komponen

| Kelas | Bahasa visual | Dipakai di |
|---|---|---|
| `.stat` + `.tone-*` | **fintech** — kartu kontras, wash warna + garis aksen kiri 3px, angka mewarisi warna tone | KPI dashboard & transaksi, kartu pilih outlet |
| `.glass`, `.glass-soft` | **glass** — `rgba(255,255,255,.055)` + `backdrop-blur(20px)` + inner highlight | tabel, toolbar filter, modal, kartu sekunder |
| `.neu` | solid, rata | tombol netral, kartu saldo per platform, segmented |
| `.btn-primary` | brand solid (bukan gradient) | aksi utama |
| `.field` | input, fokus ring brand | semua form |

Tone kontras yang tersedia: `tone-brand` (biru), `tone-profit` (hijau), `tone-loss` (merah), `tone-warn` (amber), `tone-info` (cyan), `tone-violet`, `tone-neutral`. Dashboard menyebar tone ini per metrik sehingga barisan KPI terbaca sebagai palet fintech, bukan blok seragam.

## 4. Gerakan / UX

Semua di-`@media (prefers-reduced-motion: reduce)`-kan menjadi ~0ms.

| Gerakan | Di mana |
|---|---|
| `rise` (fade + naik 10px) | kartu, judul, alert, tabel saat muncul |
| `.stagger` (delay 20–340ms berurutan) | grid KPI, grid outlet, grid saldo platform |
| `pop` | modal |
| `.lift` / `.stat:hover` | kartu terangkat 3px + border menyala saat hover |
| `.row-anim` | baris tabel: latar biru tipis + garis brand 3px di kiri saat hover |
| `.nav-item` | menu sidebar bergeser ke kanan saat hover; item aktif punya bar brand |
| `.skeleton` (shimmer) | 6 baris palsu saat tabel memuat, menggantikan spinner kosong |
| `live-dot` (pulse ring) | logo, indikator toko aktif |
| tombol | `active:scale-[0.985]`, tombol tutup modal berputar 90° |

## 5. Halaman & endpoint

| Rute | Endpoint utama |
|---|---|
| `/login`, `/register` | `POST /auth/login`, `POST /auth/register` |
| `/dashboard` | `GET /dashboard/summary`, `GET /dashboard/outlets` (+ `user_id`) |
| `/transaksi` → `/transaksi/{outletId}` | `GET/POST /outlets/{id}/transactions`, `/transactions/summary`, `/balances`, `/users`, `DELETE /transactions/{id}`, `/reports/{transactions\|digital\|cashflow}.xlsx`, `/reports/whatsapp` |
| `/pindah-saldo/{outletId}` | `GET/POST /outlets/{id}/balance-transfers`, `GET /outlets`, `/balances` |
| `/ambil-saldo/{outletId}` | `GET/POST /outlets/{id}/balance-adjustments`, `/balances` |
| `/sumber-dana/{outletId}` | `GET/POST /outlets/{id}/funding-sources`, `PUT/DELETE /funding-sources/{id}`, `PUT .../reorder` |
| `/pengeluaran/{outletId}` | `GET /outlets/{id}/expenses`, `POST /expenses`, `PUT/DELETE /expenses/{id}` |
| `/penggajian` | `GET /payrolls`, `/payrolls/summary`, `POST /payrolls`, `PUT /payrolls/{id}`, `PUT /payrolls/{id}/status`, `DELETE` |
| `/piutang` | `GET/POST /debts`, `POST /debts/{id}/payment`, `DELETE /debts/{id}`, `GET /customers` |
| `/pelanggan` | `GET/POST /customers`, `PUT/DELETE /customers/{id}` |
| `/struk/cetak` | `GET /outlets/{id}/receipt-settings`, `GET /bank-accounts`, `POST /receipts` |
| `/struk/master-bank` | `GET/POST /bank-accounts`, `PUT/DELETE /bank-accounts/{id}` |
| `/struk/pengaturan` | `GET/PUT /outlets/{id}/receipt-settings`, `POST .../logo` |
| `/laporan/{outletId}` | `GET /outlets/{id}/reports/*.xlsx`, `/balances`, `/users` |
| `/pengaturan/user` | `GET/POST /outlets`, `PUT /outlets/{id}/24h`, `GET/PUT /supervisor-mode`, `GET/POST/DELETE /supervisors` |
| `/pengaturan/user/{outletId}` | `GET /outlets/{id}/users`, `POST /users`, `PUT /users/{id}`, `PUT /users/{id}/status` |
| `/pengaturan/admin-otomatis` | `GET/PUT /outlets/{id}/auto-admin`, `GET/POST/PUT/DELETE .../auto-admin-rules` |
| `/pengaturan/akses`, `/pengaturan/akses-supervisor` | `GET/PUT /permissions/{staff\|supervisor}` |

Rute tanpa `{outletId}` (`/transaksi`, `/pindah-saldo`, `/ambil-saldo`, `/sumber-dana`, `/pengeluaran`, `/laporan`) adalah pemilih outlet (`OutletPicker`).

## 6. Keputusan tampilan

- **Rupiah** diformat `Rp 1.234.567` (titik ribuan, tanpa desimal) di layar; export `.xlsx` mengikuti format contoh asli dan diurus BE.
- **Tanggal** `Jumat, 31/07/2026 · 03:15` — nama hari Indonesia, zona `Asia/Jakarta`.
- **Angka negatif** memakai warna `loss`, positif `profit`; tidak pernah hanya warna — selalu ada tanda minus (aksesibilitas).
- **Saldo awal/akhir per baris transaksi** ditampilkan per sumber dana yang tersentuh, bukan satu angka, karena satu dokumen bisa memutasi dua platform.
- **Menu dan tombol dikunci** dari map `permissions` di `GET /me`; role `owner` melewati seluruh pengecekan.
- **Hak akses & angka tidak dihitung ulang di FE** (D14). Satu-satunya perhitungan lokal: admin otomatis (dari `auto-admin-rules`) dan pratinjau total gaji.
- Dokumen ber-status `void` tidak ditampilkan.
- Semua tabel bisa di-scroll horizontal di dalam kontainernya; body halaman tidak pernah scroll horizontal.


---

## 7. Perubahan v2 (revisi QA ronde 1 + umpan balik user)

### Jebakan token warna Tailwind v4 — JANGAN diulangi
Token `--color-base` di blok `@theme` membuat Tailwind membangun utility **warna** `text-base` yang menimpa arti font-size-nya, sehingga semua `text-base font-bold` jadi teks hampir hitam di atas tema gelap. Token diganti menjadi **`--color-canvas`**.

**Aturan:** jangan pernah memberi nama token `--color-*` yang sama dengan nama pada skala font (`xs`, `sm`, `base`, `lg`, `xl`, `2xl`, …), spacing, atau radius. Tabrakan seperti ini tidak memunculkan error build — hanya teks yang menghilang di layar.

### Modal tidak lagi memakai kaca
Badan `Modal` sekarang solid (`var(--color-surface)` + border + shadow) di atas overlay `bg-black/80 backdrop-blur-md`. Kaca tetap dipakai untuk tabel, toolbar filter, dan kartu sekunder. Alasan: efek kaca pada panel yang berisi form membuat konten halaman di belakang menembus dan tulisan bertumpuk.

### Penggerbangan permission pada kartu cabang dashboard
`OutletCard` menyaring barisnya dengan kunci permission yang sama dengan kartu KPI di atasnya. Baris aset dan total transaksi sengaja tidak digerbangi karena katalog permission pegawai tidak punya kunci aset dan barisan KPI atas juga menampilkannya ke semua role.

### Aksi baru
| Halaman | Aksi baru | Endpoint |
|---|---|---|
| Pengaturan → Manajemen Toko & User | **+ Tambah toko**, **Perbarui**, **Hapus** per baris | `POST /outlets`, `PUT /outlets/{id}`, `DELETE /outlets/{id}` |
| Transaksi | **Edit** per baris transaksi | `PUT /transactions/{id}` |
| Pengeluaran Toko | **Edit** per baris manual | `PUT /expenses/{id}` |
| Saldo Awal | **Edit** per kartu platform (nama/jenis/keterangan saja) | `PUT /funding-sources/{id}` |
| Penggajian | **Edit** untuk baris berstatus pending | `PUT /payrolls/{id}` |

Tombol **+ Tambah toko** diletakkan di `toolbar` `DataTable` karena toolbar tetap dirender walau daftar kosong — inilah yang membuat tenant baru bisa keluar dari kondisi nol toko.

### Empty state dashboard
Saat tenant belum punya outlet, KPI disembunyikan dan bagian "Rincian per cabang" diganti empty state dengan tombol menuju pembuatan toko (khusus owner).

### Tampilan sumber dana transaksi bersisi satu
Kolom Sumber Dana menampilkan satu nama platform bila dokumen hanya menyentuh satu platform, bukan `X → X`.


---

## Perubahan v3 (hasil revisi QA ronde 2)

### Tabel transaksi — berhenti menebak, pakai data BE
BE kini mengisi `amount`, `source_name`, dan `destination_name` untuk **semua** `doc_type`, bukan hanya `transaction`. Karena itu:
- Kolom **Nominal** merender `row.amount` apa adanya. Fallback lama `row.amount || Math.abs(row.entries[0]?.delta ?? 0)` **dihapus** — tebakan itu meleset sebesar admin pada pindah saldo, sehingga satu dokumen tampil 100.000 di halaman Pindah Saldo tapi 105.000 di halaman Transaksi.
- Kolom **Sumber Dana** memakai `source_name`/`destination_name` langsung, tidak lagi menyusun nama dari `entries`. Menampilkan `—` bila dokumen memang hanya punya satu sisi.
- Kolom **Tipe** menampilkan `—` saat `cash_direction` bernilai `null`. BE sengaja mengembalikan `null` untuk dokumen yang tidak menyentuh laci cash (mis. transfer antar bank) — memaksanya berlabel arah adalah mengarang.

**Aturan yang harus dijaga:** jangan menurunkan nominal dari `entries`. `entries` untuk saldo awal/akhir saja. Halaman ambil-saldo dan piutang memakai `entries[0].balance_before/after` — itu sah karena dokumennya bersisi satu, dan bukan nominal.

### Penggajian dibatasi owner + supervisor
`GET /payrolls` kini `403` untuk `staff`. Dua lapis penanganan di FE:
1. Item menu di `layout.tsx` diberi `roles: ["owner", "supervisor"]` sehingga hilang dari sidebar staff.
2. Halaman `/penggajian` punya penjaga di awal render — bila role tidak berhak, tampilkan `EmptyState` penjelas, **tanpa kartu KPI dan tanpa tombol tambah**, dan lewati kedua hook data dengan mengoper `null` ke `useData`/`useList`.

Lapis kedua penting: tanpa itu, staff yang mengetik URL langsung melihat kartu berisi **Rp 0** yang tampak seperti data asli, plus tombol "+ Tambah penggajian" yang tidak akan pernah berhasil.

Pemakaian `me.user.role` di sini disengaja, bukan permission key — katalog permission memang tidak punya kunci penggajian untuk role mana pun.

### Field agregat yang dinolkan BE
BE menutup field yang izinnya dicabut dengan **menolkan** nilainya, bukan menghapusnya, supaya bentuk respons tetap stabil. FE **tidak boleh merender nol itu sebagai data** — penyembunyian tetap dilakukan lewat `can()` seperti yang sudah berjalan sejak ronde 1. Jangan mengganti gating FE dengan pengecekan `=== 0`.

### Tipe yang bertambah
`LedgerRow.admin_amount`, `LedgerEntry.funding_kind`, `LedgerEntry.outlet_id`. Sudah ada di `src/lib/types.ts` sesuai `memory/api_v3.md`, belum dirender di mana pun — tersedia bila nanti dibutuhkan.


---

## Perubahan v4 (hasil revisi QA ronde 3)

### KPI yang memuat komponen tersembunyi wajib punya `hint`

`KpiTile` punya prop `hint` — dipakai untuk menjelaskan angka yang tidak bisa dijumlahkan langsung dari kolom tabel di bawahnya.

Di `/ambil-saldo`, kartu **Total Pengurangan** kini `hint="Nominal + biaya admin"`. Sebelumnya tanpa penjelasan, sementara tabel di bawahnya menampilkan kolom Nominal dan Admin terpisah — pembaca yang menjumlah kolom Nominal menemui selisih tak berpenjelasan. Angkanya sendiri benar (`docs/ledgerin.md` baris 99: ambil saldo menurunkan saldo + admin bila ada).

Kartu **Total Penambahan** sengaja **tanpa** hint: tambah saldo tidak memakai admin, dan BE menolak bila diisi. Memberi hint di sana menyiratkan komponen yang tidak ada.

**Aturan untuk ke depan:** setiap KPI yang duduk di atas tabel harus bisa direkonsiliasi dari kolom tabel itu. Kalau tidak bisa, beri `hint` yang menyebut kolom mana saja yang dijumlahkan — bukan sekadar "termasuk biaya lain".

### Field `balances` dari BE — tersedia, belum dipakai

`memory/api_v4.md` menambahkan `balances` pada respons `POST`/`PUT /expenses`, `POST /debts`, `POST /debts/{id}/payment`, dan `PATCH /payrolls/{id}/status`.

**Diperiksa dan diputuskan tidak dipakai**, karena tidak menghemat satu request pun:
- Halaman Pengeluaran memanggil `/outlets/{id}/balances` untuk **daftar lengkap** sumber dana di dropdown form; `balances` hanya berisi satu platform terdampak, jadi refetch tetap diperlukan agar saldo platform lain tidak basi.
- Halaman Catat Hutang dan Penggajian memanggilnya **lazy** (`useData(target ? ... : null)`), hanya saat modal dibuka. Setelah simpan modal ditutup dan hook kembali `null` — memang tidak ada refetch yang terjadi.

Field-nya tetap ada di kontrak. Pakai bila nanti muncul layar yang perlu menampilkan saldo satu platform tanpa menutup modal. Bila dipakai, **siapkan jalur aman saat array datang kosong** — BE sengaja mengembalikan kosong alih-alih `500` bila query saldo gagal setelah penulisan ter-commit.


---

## Perubahan v5 (penyesuaian kontrak BE v5)

### Dua endpoint berbeda untuk dua pertanyaan berbeda

```
/outlets/{id}/recorders  -> filter "siapa yang MENCATAT"  (transaksi, laporan)
/outlets/{id}/users      -> daftar "siapa PEGAWAI outlet"  (penggajian, kelola user)
```

`recorders` memuat staff/admin outlet **+ owner + supervisor yang mencakup outlet itu**, dengan field `role`. `users` tetap hanya staff/admin outlet, lengkap dengan email/username/whatsapp.

**Jangan tukar keduanya.** Dropdown penggajian menjawab "siapa yang digaji" — memasukkan pemilik usaha ke sana salah, karena owner tidak digaji lewat modul penggajian. Halaman Kelola User juga butuh data kontak yang tidak ada di `recorders`.

Kesalahan yang pernah terjadi: halaman Laporan Digital memakai `/users` untuk filter pegawai yang ikut jadi parameter `user_id` pada export. Akibatnya transaksi yang dicatat pemilik usaha tidak pernah bisa diekspor terpisah — dan file Excel itu keluaran yang dipegang orang di luar aplikasi. Sudah diperbaiki ke `/recorders`.

### Pencatat non-pegawai diberi label

`src/lib/format.ts` mengekspor:
```ts
roleLabel(role)                 // owner -> "Pemilik", supervisor -> "Supervisor", dst
namaPencatat(nama, role)        // menambah "(Pemilik)" / "(Supervisor)" hanya untuk kedua role itu
```

Dipakai di dropdown halaman transaksi, kartu cabang dashboard, dan halaman laporan. Hasilnya:
```
Gilang Ramadhan
Hesti Puspita
Budi Santoso (Pemilik)
Siti Rahmawati (Supervisor)
```

`staff` dan `admin` tidak diberi akhiran — mereka memang pegawai outlet itu, jadi akhiran hanya menambah keriuhan.

`roleLabel` dulu berupa fungsi privat di `layout.tsx`; kini satu sumber di `format.ts`. Jangan buat salinan kedua.

### Label "Semua pegawai" dipertahankan

BE menawarkan alternatif "Semua". Tidak diambil: `docs/ledgerin.md` baris 47 menyebut opsi itu dengan nama tersebut, dan akhiran role sudah menjelaskan bahwa daftarnya memuat pencatat di luar pegawai.

### Kartu cabang dashboard

Kunci `staff` pada `GET /dashboard/outlets` tidak berubah namanya, hanya isinya yang melebar dan tiap opsi kini membawa `role`. `StaffOption` di `src/lib/types.ts` ikut menambah `role`.


---

## Perubahan v6 (hasil revisi QA ronde 6)

### Cache SWR WAJIB dibersihkan setiap pergantian sesi

`AuthProvider` punya helper `resetCache()` yang mengosongkan seluruh cache global SWR:

```tsx
const { mutate } = useSWRConfig();
const resetCache = useCallback(async () => {
  await mutate(() => true, undefined, { revalidate: false });
}, [mutate]);
```

Dipanggil di **tiga** titik: `login()`, `register()`, dan `logout()`.

**Kenapa ketiganya, bukan cukup logout.** Pengguna bisa berpindah akun tanpa logout — cukup mengetik `/login` lalu masuk dengan akun lain. Kalau hanya logout yang dibersihkan, jalur itu tetap bocor.

**Urutannya penting.** Bersihkan **sebelum** `api<Me>("/me")` dipanggil, supaya permintaan pertama dengan token baru tidak bertabrakan dengan sisa cache sesi sebelumnya.

### `logout()` memakai muat ulang penuh

```tsx
window.location.href = "/login";   // bukan router.push
```

`router.push()` hanya berpindah di sisi klien; konteks JavaScript tidak pernah direset — dan itulah yang dulu membuat cache bertahan melewati pergantian sesi. Muat ulang penuh mengosongkan seluruh memori JavaScript, bukan cuma cache SWR.

`login()` dan `register()` tetap `router.push()` — keduanya sudah membersihkan cache, dan muat ulang penuh di sana hanya memperlambat tanpa manfaat.

### Masalah yang dicegah

Sebelum perbaikan: kunci cache SWR hanya berisi URL tanpa identitas pengguna, dan tidak ada pembersihan di mana pun. Akibatnya pengguna berikutnya di tab yang sama bisa melihat data pengguna sebelumnya — **termasuk lintas pemilik usaha**. Diperparah `dedupingInterval: 4000` yang menekan penyegaran sepenuhnya bila akun diganti dalam 4 detik.

**Aturan untuk ke depan:** setiap penambahan state global yang menyimpan data pengguna wajib ikut dibersihkan di `resetCache()`. Jangan pernah berasumsi perpindahan halaman akan mereset apa pun — di Next.js App Router, navigasi klien tidak memuat ulang dokumen.
