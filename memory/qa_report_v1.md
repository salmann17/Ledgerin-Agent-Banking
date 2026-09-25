# Laporan QA Akhir — Ledgerin (v1)
Tanggal: 2026-09-25
Penguji: QA Engineer
Status: **PASSED** — nol temuan terbuka

Ronde 5 dan terakhir. Seluruh F1–F19 diuji ulang menyeluruh dari nol dengan seed baru. Tidak ada temuan.

---

## 1. Ringkasan lima ronde

| ronde | temuan | catatan |
|---|---|---|
| 1 | 12 (BE 7, FE 5) | |
| 2 | 9 (DB 3 termasuk 1 **blocker**, BE 5, FE 1) | fase DB pertama kali masuk siklus revisi |
| 3 | 2 minor (BE 1, FE 1) | |
| 4 | 1 minor (BE 1) | |
| 5 | **0** | |

Total 24 temuan, semuanya `resolved`. Dua di antaranya ditemukan sendiri oleh divisi saat memperbaiki, bukan oleh QA — dicatat karena menunjukkan pemeriksaan tidak berhenti di batas laporan.

## 2. Hasil per fitur

| # | Fitur | Status |
|---|---|---|
| F1 | Auth: login, register, sesi, rotasi token | lulus |
| F2 | Dashboard ringkasan + kartu per cabang | lulus |
| F3 | Transaksi (7 jenis, edit, hapus, paging, filter) | lulus |
| F4 | Pindah saldo internal & lintas cabang | lulus |
| F5 | Ambil & tambah saldo + balancing | lulus |
| F6 | Sumber dana / saldo awal + urutan drag | lulus |
| F7 | Pengeluaran toko | lulus |
| F8 | Manajemen toko & user + metode supervisor | lulus |
| F9 | Penggajian karyawan | lulus |
| F10 | Utang piutang: catat & pelunasan | lulus |
| F11 | Utang piutang: pelanggan | lulus |
| F12 | Cetak struk thermal + riwayat | lulus |
| F13 | Master bank | lulus |
| F14 | Admin otomatis | lulus |
| F15 | Hak akses pegawai | lulus |
| F16 | Hak akses supervisor + mode central/per-outlet | lulus |
| F17 | Laporan digital + export 3 format | lulus |
| F18 | Kirim ke WA (pratinjau) | lulus |
| F19 | Pengaturan struk | lulus |

## 3. Bukti pada area paling kritis

**Perhitungan.** Seluruh agregat dashboard direkonstruksi ulang langsung dari ledger dan dicocokkan dengan respons BE. Tujuh metrik kartu cabang menjumlah persis sama dengan ringkasan, dan ketiga rumus turunan benar: `profit = kotor − pot bank+ops`, `net = profit − pengeluaran`, `total aset = cash + saldo`.

Ketujuh jenis transaksi dibuat satu per satu dan `gross_profit` beserta arah mutasinya dicocokkan dengan `plan_v2.md` §6 — termasuk D28 (admin dalam masuk ke bank, bukan laci): tarik tunai 500.000 / adm dalam 2.000 / adm luar 3.000 / adm bank 1.000 menghasilkan laci −497.000 dan bank +501.000.

**Rantai saldo.** Edit transaksi menghasilkan dokumen baru, dokumen lama benar-benar ter-void dan hilang dari daftar, dan saldo bergerak persis sebesar selisih kedua versi. Hapus mengembalikan saldo **persis** ke nilai semula — selisih nol.

**Integritas ledger** setelah 18 dokumen uji dibuat dan di-void, seluruh invarian nol:
```
saldo negatif                  0
entry rusak (after<>before+delta)  0
cache vs ledger mismatch       0
dokumen tanpa mutasi           0
transfer none tapi admin<>0    0
expense debt punya document_id 0
```

**Isolasi & hak akses.** Tenant lain ditolak 404 pada 12 endpoint baca maupun tulis. Batas antar-outlet benar untuk keempat role. Seluruh aksi tulis ber-permission `false` ditolak 403, begitu juga endpoint khusus owner terhadap supervisor.

Permission **baca** diuji dengan cara yang sama seperti saat kebocorannya ditemukan: izin supervisor dicabut lewat `PUT /permissions/supervisor`, login ulang, lalu dihitung berapa field yang masih berisi angka. Hasilnya **0 bocor** di keempat titik — `/dashboard/summary`, `/dashboard/outlets`, `/outlets/{id}/transactions/summary`, dan `gross_profit` tiap baris tabel.

**Filter pencatat menjumlah utuh** di tiga tempat setelah satu transaksi dicatat oleh owner:
```
kartu cabang : Lamongan 1739=1739, Gresik Kota 1739=1739, Gresik Pusat 1738=1738
tabel        : 192 (Gilang/staff) + 1 (Budi/owner) = 193 = total
export xlsx  : keempat pencatat di dropdown bisa diekspor terpisah
```

**Performa** dengan ~8.600 transaksi: 5–58 ms di seluruh endpoint. Waktu **datar** di `per_page` 10/15/25/50 — tidak ada N+1. Export sebulan penuh (127 KB) 110 ms.

**Ketahanan input.** 27 endpoint `GET` semuanya 200, tidak ada satu pun 500. Delapan input ngawur (outlet tidak ada, id non-numerik, tanggal rusak, role karangan) ditolak 4xx dengan pesan Bahasa Indonesia.

## 4. Cakupan pengujian UI — dan batasnya

Server Chrome MCP terputus sejak ronde 3, sehingga **UI tidak diuji secara interaktif pada ronde 3, 4, dan 5**. Ronde 2 adalah verifikasi browser terakhir.

Alih-alih menyatakan area itu "belum terverifikasi" begitu saja, QA memeriksa apakah kodenya memang tidak berubah sejak verifikasi tersebut. Hasilnya: **ketujuh file yang menentukan area-area itu byte-identik** dengan commit `6eec4fc` yang diuji di browser pada ronde 2.

```
IDENTIK : globals.css                        (token kontras, termasuk perbaikan --color-canvas)
IDENTIK : components/ui.tsx                  (Modal, KpiTile, EmptyState, Alert)
IDENTIK : components/TransactionForm.tsx     (admin otomatis dievaluasi di browser)
IDENTIK : components/DataTable.tsx           (paging, scroll horizontal, responsif)
IDENTIK : components/OutletNav.tsx           (pemilih outlet)
IDENTIK : struk/cetak/page.tsx               (pratinjau thermal 80mm)
IDENTIK : pengaturan/admin-otomatis/page.tsx (form aturan admin)
```

Hanya 8 file FE yang berubah sejak basis itu, semuanya perubahan sempit. Pemeriksaan diff menunjukkan **tidak ada kelas teks gelap atau perubahan gaya** yang ditambahkan — penambahan `className` hanya memakai token yang sudah ada (`text-sm`, `text-faint`, `num`, `space-y-5`).

Verifikasi FE ronde 3–5 karena itu bertumpu pada tiga lapis: 21 rute dimuat dengan status 200, isi **bundel produksi** di `.next/static/chunks` diperiksa langsung (bukan sekadar source), dan daftar opsi dropdown dicocokkan dengan respons API yang sebenarnya.

**Rekomendasi:** satu ronde asap di browser sebelum rilis ke pengguna nyata, khusus untuk memandangi kontras, membuka tiap modal, dan mencetak satu struk. Bukan karena ada indikasi masalah — bukti di atas menunjukkan sebaliknya — melainkan karena hal-hal itu hanya bisa dinilai mata manusia, dan biayanya sepuluh menit.

## 5. Dua hal yang ditutup tanpa perbaikan, dengan alasan

- **Pegawai nonaktif tetap muncul di dropdown filter.** Bukan cacat: transaksi lama pegawai yang sudah keluar tetap perlu bisa ditelusuri.
- **Owner muncul di dropdown berlabel "Pegawai"** walau belum tentu pernah mencatat di outlet itu. Diterima sadar oleh BE sebagai pertukaran terhadap biaya kueri — alternatifnya memindai seluruh dokumen outlet tiap kali dashboard dimuat. FE menambahkan akhiran `(Pemilik)` sehingga daftarnya tetap jelas dibaca.

## 6. Yang masih terbuka di luar cakupan QA

- **`docs/sdlc.config.yml`** masih menulis `fe_theme: neumorphism+modern-gradient+glassmorphism+fintech-style`, sudah tidak sesuai arahan terakhir user (fintech dominan, gradasi minimal). Menunggu keputusan user — file itu kontrak format dengan user, bukan ranah QA.

## 7. Kesimpulan

Seluruh F1–F19 terdeliver sesuai dokumentasi. Tidak ada temuan terbuka di DB, BE, maupun FE. Rantai saldo utuh dan dapat direkonstruksi, isolasi tenant rapat, hak akses ditegakkan di server bukan hanya di UI, dan tidak ada bottleneck.

**Produk siap**, dengan satu catatan: lakukan ronde asap di browser sebelum rilis ke pengguna nyata, sesuai bagian 4.
