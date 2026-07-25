# Keputusan Arsitektur & Produk (v2) — PM

Menggantikan `decisions_v1.md`. Perubahan v1 → v2: **D7 dipertegas**, **D8 dibalik total**, **D9 diperluas**, ditambah **D15–D17**. Dasar perubahan: user menyerahkan keputusan A2/A3/A4 ke PM dengan arahan "putuskan yang realistis dan bermanfaat saat dipakai pengguna" — dokumentasi aslinya murni hasil pengamatan UI web yang di-benchmark, bukan aturan bisnis yang mengikat.

Prinsip yang saya pakai untuk memutuskan ketiganya: **setiap rupiah yang keluar atau masuk secara fisik harus punya baris mutasi.** Kalau tidak, saldo di sistem akan berbeda dari uang nyata di laci, dan seluruh nilai produk ini hilang.

---

### D1 — Pola Document → Ledger Entry sebagai tulang punggung
**Keputusan:** semua peristiwa yang mengubah saldo ditulis sebagai satu baris `ledger_documents` + n baris `ledger_entries` (satu per platform terdampak), lalu detail spesifiknya di tabel masing-masing.
**Alasan:** dropdown filter jenis di halaman transaksi menggabungkan beberapa jenis peristiwa dalam satu tabel. Tanpa tabel induk, list itu jadi `UNION` banyak tabel — paging, sorting, dan filter jadi mahal dan rawan salah. Dengan tabel induk: satu index, satu query, paging benar. Sekaligus memenuhi keputusan user "saldo = ledger mutasi".
**Konsekuensi:** DB memastikan `balance_after = balance_before + delta` lewat constraint; BE menulis dokumen + entries dalam satu transaksi DB.

### D2 — Cache saldo di `funding_source_balances`
**Keputusan:** saldo berjalan tiap platform disimpan di tabel cache satu-baris-per-platform, di-update dalam transaksi DB yang sama dengan penulisan mutasi, dengan `SELECT ... FOR UPDATE`.
**Alasan:** saldo "sekarang" dipakai di hampir setiap halaman. Menghitungnya dengan `SUM` seluruh mutasi tiap kali akan makin lambat seiring data tumbuh. Cache + lock memberi O(1) tanpa mengorbankan auditability — ledger tetap sumber kebenaran dan bisa dipakai merekonsiliasi cache.
**Konsekuensi:** pindah saldo lintas cabang mengunci dua baris → kunci diambil urut `funding_source_id` menaik agar tidak deadlock. Sediakan query rekonsiliasi untuk QA.

### D3 — Registrasi tenant mandiri masuk scope, billing tidak
**Keputusan:** fase ini punya `/login` dan `/register` (buat tenant + owner + wizard outlet & sumber dana pertama). Langganan, pembayaran, dan panel operator Ledgerin di luar scope.
**Alasan:** metrik sukses menyebut "tenant bisa onboard mandiri", sementara Bagian 2 menyatakan panel super-admin di luar scope. Tanpa login, tidak ada fitur yang bisa dipakai.

### D4 — Role enum di `users`, supervisor via tabel assignment
**Keputusan:** `users.role ∈ {owner, supervisor, admin, staff}`; penempatan supervisor di `supervisor_assignments` (`outlet_id NULL` = pusat); mode di `tenants.supervisor_mode`.
**Alasan:** supervisor butuh cakupan yang bisa berubah (pusat ↔ per cabang) tanpa mengubah baris user. Enum + tabel assignment memenuhi keduanya tanpa tabel role-mapping generik yang berlebihan.

### D5 — Hapus = void + mutasi pembalik
**Keputusan:** `DELETE` pada dokumen keuangan apa pun menandai `status = void` dan menulis baris mutasi pembalik; tidak ada penghapusan fisik dan tidak ada penulisan ulang saldo historis.
**Alasan:** setiap baris menyimpan saldo awal→akhir. Menghapus baris di tengah membuat seluruh rantai setelahnya bohong. Void + reversal menjaga rekonstruksi saldo tetap benar dan jejak audit utuh.
**Konsekuensi:** tabel UI menyembunyikan dokumen void secara default; kolom "status" menampilkan `posted`/`void`.

### D6 — Satu tabel `transactions` dengan kolom uang eksplisit
**Keputusan:** semua jenis transaksi layanan di satu tabel dengan kolom uang eksplisit (nullable per jenis) + kolom `gross_profit` tersimpan.
**Alasan:** perbedaan antar jenis hanya di beberapa field uang. Dashboard butuh `SUM` per kolom — JSONB membuat agregasi lambat dan tidak type-safe di sqlc; tabel per jenis mengembalikan masalah `UNION`.

---

### D7 (revisi) — "Operasional" pada pindah saldo = penanggung biaya
**Keputusan:** field "operasional (pengirim/penerima/tidak ada)" dipetakan ke `operational_borne_by`; besarnya biaya diambil dari field `admin` (`admin_amount`). Efek ke saldo:

| `operational_borne_by` | Saldo pengirim | Saldo penerima |
|---|---|---|
| `sender` | − (nominal + admin) | + nominal |
| `receiver` | − nominal | + (nominal − admin) |
| `none` | − nominal | + nominal |

**Validasi:** `none` ⇒ `admin_amount` wajib 0. Biaya dibebankan ke **outlet penanggung** (tidak dibagi) dan masuk komponen "pot bank + ops" outlet tersebut.
**Alasan:** ini satu-satunya pembacaan yang membuat ketiga elemen konsisten (field operasional tanpa nominal, field admin dengan nominal, metrik "pot bank+ops" di dashboard). Secara operasional juga persis kejadian nyata: memindahkan saldo antar bank kena biaya transfer, dan yang menentukan adalah saldo siapa yang tergerus. Tanpa aturan `none ⇒ 0`, akan ada biaya tercatat yang tidak dipotong dari siapa pun — saldo langsung meleset.

### D8 (dibalik dari v1) — Pengeluaran MEMOTONG saldo platform
**Keputusan:** popup pengeluaran ditambah field **sumber dana**, dengan **default otomatis ke laci cash** outlet tersebut. Pengeluaran menjadi dokumen ledger (`doc_type = expense`) dan menghasilkan satu mutasi negatif. "Pengeluaran" dan "gaji" ditambahkan ke dropdown filter jenis di halaman transaksi.
**Alasan:** ini pembalikan dari keputusan v1, dan alasannya menentukan. Pengeluaran nyata di outlet agen — beli ATK, bayar listrik, bensin, konsumsi — uangnya keluar dari laci. Kalau sistem tidak memotong saldo, saldo laci di aplikasi akan selalu **lebih besar** dari uang fisik, dan selisihnya menumpuk tiap hari tanpa bisa ditelusuri. Itu persis kegagalan yang membuat produk ini dibangun ("memastikan tidak ada selisih kas"). Web yang di-benchmark memang hanya meminta tanggal/nominal/keterangan, tapi itu kelemahannya, bukan spesifikasi yang harus ditiru.
**Kenapa tidak memberatkan pegawai:** karena sumber dana sudah terisi default laci cash, pegawai tetap cukup mengisi tanggal, nominal, keterangan — kecepatan input tidak berubah, tapi kasnya jadi benar.
**Kenapa tetap muncul di dropdown jenis:** kalau saldo laci turun tanpa ada baris penjelas di tabel transaksi, pegawai akan mengira sistem salah. Baris pengeluaran membuat penurunan saldo bisa dipertanggungjawabkan.
**Dampak dashboard:** pengeluaran mengurangi **aset cash** (neraca) **dan** profit bersih (laba rugi). Ini dua dimensi berbeda, bukan penghitungan ganda.

### D9 (diperluas) — Hutang pelanggan: keluar saat dicatat, MASUK saat lunas
**Keputusan:**
1. Popup +hutang ditambah field **sumber dana** (default laci cash). Saat hutang dicatat → dokumen ledger `debt`, mutasi **keluar**.
2. Saat status diubah jadi lunas → dokumen ledger `debt_payment`, mutasi **masuk** (default ke sumber dana yang sama, boleh diganti — pelanggan bisa saja bayar via transfer meski ngutangnya tunai).
3. Checkbox "catat sebagai pengeluaran di buku kas" membuat baris `expenses` dengan `source = debt` **tanpa mutasi sendiri** (mutasinya sudah ada di dokumen hutang).
4. Saat hutang lunas, expense turunan itu di-void — uangnya ternyata kembali, jadi tidak boleh terus dihitung sebagai beban.

**Alasan:** poin 2 adalah yang paling penting dan hilang di v1. Tanpa mutasi masuk saat pelunasan, uang yang kembali ke laci tidak pernah tercatat — hutang lunas di layar, tapi saldo sistem selamanya kurang. Poin 3 mencegah potongan ganda: kalau hutang dan expense sama-sama bermutasi, satu kali uang keluar akan memotong saldo dua kali. Poin 4 menjaga profit tetap jujur. Field sumber dana (poin 1) memang sudah dituntut oleh tabelnya sendiri, yang menampilkan rekening + saldo awal + saldo akhir.
**Catatan produk:** hutang yang dicentang "catat sebagai pengeluaran" = pemilik menganggapnya beban (mis. kemungkinan macet); yang tidak dicentang = diperlakukan sebagai piutang yang diharapkan kembali. Keduanya sama-sama memotong saldo, bedanya hanya di pengaruh terhadap profit.

### D15 (baru) — Penggajian yang dibayar juga memotong saldo
**Keputusan:** popup penggajian ditambah checkbox **"catat sebagai pengeluaran"** + field sumber dana (default laci cash), mengikuti pola yang sudah dipakai hutang. Saat status `paid` dan checkbox aktif → dibuat baris `expenses` dengan `source = payroll` + dokumen ledger `payroll` + mutasi keluar. Mengubah status kembali ke `pending` atau menghapus penggajian → void dokumen & expense-nya.
**Alasan:** gaji yang benar-benar dibayar adalah uang keluar. Tanpa ini, tiap tanggal gajian saldo sistem meleset sebesar total gaji — nilai yang besar dan berulang tiap bulan. Dokumentasi sudah menyebut "penggajian bila dicatat sebagai pengeluaran", jadi mekanismenya diambil dari pola checkbox yang sudah ada di fitur hutang, bukan mengarang alur baru.

### D16 (baru) — Total pengeluaran hanya bersumber dari tabel `expenses`
**Keputusan:** semua perhitungan "pengeluaran" (dashboard, profit bersih, buku kas) membaca **hanya** tabel `expenses`. Hutang dan penggajian tidak pernah dijumlahkan langsung ke pengeluaran — keduanya masuk lewat pembuatan baris `expenses` (`source = debt` / `payroll`).
**Alasan:** dengan D9 dan D15, ada tiga pintu masuk menuju "pengeluaran". Kalau tiap pintu dijumlahkan sendiri-sendiri di query yang berbeda, penghitungan ganda hampir pasti terjadi dan angkanya beda-beda antar halaman. Satu tabel sebagai muara membuat semua halaman melaporkan angka yang sama.
**Konsekuensi:** `expenses.source ∈ {manual, debt, payroll}`; hanya `manual` dan `payroll` yang punya dokumen ledger sendiri.

### D17 (baru) — Backdating boleh, tapi rantai saldo mengikuti urutan pencatatan
**Keputusan:** dokumen boleh diberi `occurred_at` mundur (pengeluaran kemarin baru dicatat hari ini). Laporan & filter periode memakai `occurred_at`, sedangkan `balance_before`/`balance_after` merefleksikan **urutan pencatatan**, bukan urutan tanggal. Saldo tidak pernah ditulis ulang ke belakang.
**Alasan:** menulis ulang rantai saldo historis setiap ada input mundur akan mahal, mengunci banyak baris, dan membuat jejak audit berubah setelah fakta. Karena saldo akhir = saldo awal + Σ seluruh delta, hasil akhirnya tetap benar apa pun urutan tanggalnya.
**Konsekuensi (penting untuk QA):** pada baris bertanggal mundur, kolom saldo awal→akhir bisa terlihat "tidak berurutan" terhadap kolom tanggal. Ini perilaku yang disengaja, **bukan bug**.

---

### D10 — "Jasa transfer" ditambahkan ke dropdown jenis
**Alasan:** ada di aturan bisnis dan di blok statistik contoh export, tapi terlewat dari daftar dropdown. Kelalaian penulisan, bukan keputusan.

### D11 — Prefix URL `/app/...`
**Alasan:** produk digeneralkan jadi Ledgerin dan tidak boleh terikat satu merek jaringan agen; dokumentasi Bagian 3 eksplisit membolehkan penyesuaian path selama polanya sama.

### D12 — Cakupan permission: tenant vs outlet
**Keputusan:** hak akses pegawai/supervisor dan master bank per tenant; aturan admin otomatis dan pengaturan struk per outlet. Permission `staff` juga dipakai untuk `admin` outlet; `owner` melewati semua pengecekan.
**Alasan:** mengikuti bentuk URL di dokumentasi — halaman yang punya `{id_toko}` bersifat per outlet, yang tidak punya bersifat tenant-wide.

### D13 — Uang BIGINT rupiah, waktu timestamptz UTC (tampil WIB)
**Alasan:** dokumentasi melarang floating point untuk uang; laporan memakai filter jam awal/akhir sehingga zona waktu harus tegas agar batas periode tidak bergeser.

### D14 — Rumus keuangan dihitung di BE, bukan FE
**Keputusan:** semua agregat dikirim dari BE. FE hanya menghitung auto-admin dan total gaji di form.
**Alasan:** angka yang sama muncul di dashboard, ringkasan transaksi, dan tiga format export. Menghitungnya di beberapa tempat hampir pasti melahirkan selisih. Auto-admin dikecualikan karena dokumentasi menuntut pengisian instan tanpa loading.
