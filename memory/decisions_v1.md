# Keputusan Arsitektur & Produk (v1) — PM

Keputusan yang mengikat fase DB/BE/FE. Yang berasal dari user ada di `docs/ledgerin.md` Bagian 12; di bawah ini keputusan tambahan PM beserta alasannya.

---

### D1 — Pola Document → Ledger Entry sebagai tulang punggung
**Keputusan:** semua peristiwa yang mengubah saldo (transaksi layanan, pindah saldo, ambil/tambah saldo, hutang pelanggan) ditulis sebagai satu baris `ledger_documents` + n baris `ledger_entries` (satu per platform terdampak), lalu detail spesifiknya di tabel masing-masing.
**Alasan:** dropdown filter jenis di halaman transaksi menggabungkan transaksi, pindah saldo, ambil saldo, dan hutang pelanggan dalam satu tabel. Tanpa tabel induk, list itu jadi `UNION` 4 tabel — paging, sorting, dan filter jadi mahal dan rawan salah. Dengan tabel induk: satu index, satu query, paging benar. Sekaligus memenuhi keputusan user "saldo = ledger mutasi".
**Konsekuensi:** DB harus memastikan `balance_after = balance_before + delta` lewat constraint; BE menulis dokumen + entries dalam satu transaksi DB.

### D2 — Cache saldo di `funding_source_balances`
**Keputusan:** saldo berjalan tiap platform disimpan di tabel cache satu-baris-per-platform, di-update dalam transaksi DB yang sama dengan penulisan mutasi, dengan `SELECT ... FOR UPDATE`.
**Alasan:** saldo "sekarang" dipakai di hampir setiap halaman (ringkasan atas, card sumber dana, dashboard). Menghitungnya dengan `SUM` seluruh mutasi tiap kali akan makin lambat seiring data tumbuh. Cache + lock memberi O(1) tanpa mengorbankan auditability — ledger tetap sumber kebenaran dan bisa dipakai merekonsiliasi cache.
**Konsekuensi:** pindah saldo lintas cabang mengunci dua baris → kunci diambil urut `funding_source_id` menaik agar tidak deadlock. Sediakan query rekonsiliasi untuk QA.

### D3 — Registrasi tenant mandiri masuk scope, billing tidak
**Keputusan:** fase ini punya `/login` dan `/register` (buat tenant + owner + wizard outlet & sumber dana pertama). Langganan, pembayaran, dan panel operator Ledgerin di luar scope.
**Alasan:** metrik sukses di dokumentasi menyebut "tenant bisa onboard mandiri", sementara Bagian 2 menyatakan panel super-admin di luar scope. Tanpa login, tidak ada satu pun fitur yang bisa dipakai.

### D4 — Role disimpan sebagai enum di `users`, supervisor via tabel assignment
**Keputusan:** `users.role ∈ {owner, supervisor, admin, staff}`; penempatan supervisor di `supervisor_assignments` (`outlet_id NULL` = pusat); mode di `tenants.supervisor_mode`.
**Alasan:** dokumentasi menyebut 4 role tapi tabel user hanya punya sub-role admin/user. Supervisor butuh cakupan yang bisa berubah (pusat ↔ per cabang) tanpa mengubah baris user. Enum + tabel assignment memenuhi keduanya tanpa tabel role-mapping generik yang berlebihan.

### D5 — Hapus transaksi = void + mutasi pembalik
**Keputusan:** `DELETE` pada transaksi/pindah saldo/ambil saldo menandai dokumen `status = void` dan menulis baris mutasi pembalik; tidak ada penghapusan fisik dan tidak ada penulisan ulang saldo historis.
**Alasan:** setiap baris menyimpan saldo awal→akhir. Menghapus baris di tengah membuat seluruh rantai setelahnya bohong. Void + reversal menjaga rekonstruksi saldo tetap benar dan jejak audit utuh — inti dari alasan user memilih ledger.
**Konsekuensi:** tabel UI menyembunyikan dokumen void secara default; kolom "status" menampilkan `posted`/`void`.

### D6 — Satu tabel `transactions` dengan kolom uang eksplisit
**Keputusan:** semua jenis transaksi layanan di satu tabel dengan kolom uang eksplisit (nullable per jenis) + kolom `gross_profit` tersimpan, bukan JSONB dan bukan tabel per jenis.
**Alasan:** perbedaan antar jenis hanya di beberapa field uang. Dashboard butuh `SUM` per kolom — JSONB membuat agregasi lambat dan tidak type-safe di sqlc; tabel per jenis mengembalikan masalah `UNION`. `gross_profit` tersimpan menghindari pengulangan rumus di banyak query.

### D7 — "Operasional" pada pindah saldo = penanggung biaya
**Keputusan:** field "operasional (pengirim/penerima/tidak ada)" dipetakan ke `operational_borne_by`; nominalnya diambil dari field `admin`. Biaya ini masuk komponen "pot bank + ops".
**Alasan:** popup punya field "operasional" tanpa nominal dan field "admin" dengan nominal, sementara dashboard punya metrik "pot bank+ops". Pembacaan yang membuat ketiganya konsisten adalah: admin = besarnya biaya, operasional = sisi mana yang menanggung. **Perlu konfirmasi user** (tercatat sebagai A2 di plan).

### D8 — Pengeluaran tidak menyentuh ledger saldo
**Keputusan:** `expenses` berdiri sendiri, tidak menghasilkan mutasi platform.
**Alasan:** popup pengeluaran hanya punya tanggal, nominal, keterangan — tidak ada pilihan platform, jadi sistem tidak tahu saldo mana yang dipotong. Dashboard juga memisahkan "total aset" dari "profit bersih = profit − pengeluaran", yang konsisten dengan pengeluaran hanya memengaruhi profit. **Perlu konfirmasi user** (A3); bila harus memotong laci cash, cukup tambah `funding_source_id` dan jadikan dokumen ledger.

### D9 — Popup hutang pelanggan ditambah field sumber dana
**Keputusan:** tambahkan pilihan sumber dana di popup +hutang baru.
**Alasan:** tabel hutang menampilkan kolom rekening + saldo awal + saldo akhir, yang mustahil diisi bila sistem tidak tahu dana hutang diambil dari platform mana. Ini melengkapi gap di dokumentasi, bukan menambah cakupan.

### D10 — "Jasa transfer" ditambahkan ke dropdown jenis
**Keputusan:** dropdown jenis transaksi menyertakan "jasa transfer".
**Alasan:** jenis ini ada di aturan bisnis (Bagian 5) dan di blok statistik contoh export, tapi terlewat dari daftar dropdown di Bagian 3. Kelalaian penulisan, bukan keputusan.

### D11 — Prefix URL `/app/...`
**Keputusan:** ganti `/admin-brilink/...` menjadi `/app/...`, pola pilih outlet → `/app/<fitur>/{outletId}` dipertahankan.
**Alasan:** produk digeneralkan jadi Ledgerin dan tidak boleh terikat satu merek jaringan agen; dokumentasi Bagian 3 secara eksplisit membolehkan penyesuaian path selama polanya sama.

### D12 — Cakupan permission: tenant vs outlet
**Keputusan:** hak akses pegawai/supervisor dan master bank berlaku per tenant; aturan admin otomatis dan pengaturan struk berlaku per outlet.
**Alasan:** mengikuti bentuk URL di dokumentasi — halaman yang punya `{id_toko}` atau pemilih toko bersifat per outlet, yang tidak punya bersifat tenant-wide. Permission `staff` juga dipakai untuk `admin` outlet; `owner` melewati semua pengecekan.

### D13 — Uang BIGINT rupiah, waktu timestamptz UTC (tampil WIB)
**Keputusan:** semua nominal `BIGINT` tanpa desimal; semua waktu `timestamptz` disimpan UTC, ditampilkan `Asia/Jakarta`.
**Alasan:** dokumentasi melarang floating point untuk uang; laporan memakai filter jam awal/akhir sehingga zona waktu harus tegas agar batas periode tidak bergeser.

### D14 — Rumus keuangan dihitung di BE, bukan FE
**Keputusan:** semua agregat (omset, profit kotor, pot bank+ops, profit, profit bersih, aset, balancing) dikirim dari BE. FE hanya menghitung auto-admin dan total gaji di form.
**Alasan:** angka yang sama muncul di dashboard, ringkasan transaksi, dan tiga format export. Menghitungnya di beberapa tempat hampir pasti melahirkan selisih. Auto-admin dikecualikan karena dokumentasi menuntut pengisian instan tanpa loading.
