# Keputusan Arsitektur & Produk (v3)

Menggantikan `decisions_v2.md`. D1–D17 tetap berlaku apa adanya; di bawah ini **tambahan dari fase DB (D18–D22) dan fase BE (D23–D27)**, plus satu koreksi kontrak (D28) yang mengubah D-sebelumnya.

Ringkasan D1–D17 ada di `decisions_v2.md` — jangan dibaca ulang kecuali butuh alasannya.

---

## Keputusan fase DB

### D18 — Isolasi tenant ditegakkan lewat composite foreign key
**Keputusan:** setiap FK antar tabel domain memakai pasangan `(tenant_id, kolom)` → parent `(tenant_id, id)`, bukan `id` saja.
**Alasan:** PM menandai kebocoran lintas tenant sebagai risiko fatal. Filter `WHERE tenant_id` di aplikasi bisa terlewat satu kali saja dan data tercampur permanen. Dengan composite FK, menunjuk outlet/user/sumber dana milik tenant lain **ditolak PostgreSQL** — sudah diuji dan terbukti gagal dengan `foreign_key_violation`.

### D19 — PK `BIGINT IDENTITY`, enum sebagai `VARCHAR + CHECK`
**Alasan:** URL fitur memakai id numerik (`/transaksi/{id_toko}`), dan isolasi sudah dijaga D18 sehingga UUID tidak memberi tambahan berarti. Enum sebagai VARCHAR dipilih karena produk fisik & produk digital ditunda — nilainya akan bertambah nanti tanpa perlu migrasi tipe.

### D20 — `funding_sources` punya dokumen `opening_balance` sendiri
**Keputusan:** saldo awal platform dicatat sebagai dokumen ledger, bukan angka yang berdiri sendiri.
**Alasan:** menjaga satu aturan tunggal — saldo = akumulasi mutasi, tanpa pengecualian. Rekonsiliasi cache jadi perbandingan sederhana `SUM(delta)` vs `balance`.

### D21 — `counterpart_outlet_id` pada dokumen
**Keputusan:** dokumen menyimpan outlet lawan untuk pindah saldo lintas cabang.
**Alasan:** halaman outlet penerima harus menampilkan transfer masuk. Tanpa kolom ini, query butuh `UNION`/`DISTINCT` atas ledger_entries yang merusak paging. Dengan kolom ini cukup `outlet_id = $x OR counterpart_outlet_id = $x` — dua index, tanpa deduplikasi.

### D22 — Saldo negatif divalidasi BE, bukan constraint DB
**Keputusan:** tidak ada `CHECK (balance >= 0)`.
**Alasan:** constraint akan ikut menolak koreksi dan input bertanggal mundur yang sah, dan pesannya tidak bisa dibaca pengguna. BE menolak dengan pesan "saldo <nama platform> tidak mencukupi".

---

## Keputusan fase BE

### D23 — pgx langsung, bukan sqlc
**Keputusan:** repository memakai `pgx/v5` dengan SQL ditulis tangan; `sqlc` yang direkomendasikan PM tidak dipakai.
**Alasan:** hampir semua daftar di produk ini punya filter opsional (jenis, platform, pegawai, rentang tanggal, paging). sqlc kuat untuk query statis tapi memaksa akal-akalan untuk WHERE dinamis seperti ini. Menyusun predikat sebagai `($3::text IS NULL OR kolom = $3)` memberi satu query yang tetap memakai index, tanpa langkah codegen yang harus dijalankan ulang tiap kali skema berubah. Semangatnya sama dengan alasan PM memilih sqlc — SQL mentah, type-safe di Go, tanpa ORM berat.
**Konsekuensi:** `go build` cukup untuk memverifikasi; tidak ada file generated yang bisa basi.

### D24 — Struktur paket datar `internal/app`
**Keputusan:** satu paket berisi handler + query per domain (satu file per domain), bukan lapisan handler/service/repository terpisah.
**Alasan:** konvensi proyek menuntut lean tanpa abstraksi spekulatif. Dengan ~65 endpoint, tiga lapisan berarti ratusan fungsi penerus yang tidak menambah kejelasan. Logika yang benar-benar rumit (posting ledger) sudah dipisah ke paketnya sendiri.

### D25 — Paket `ledger` sebagai satu-satunya penulis mutasi
**Keputusan:** semua perubahan saldo lewat `ledger.Post` / `ledger.Void`. Handler hanya menyusun daftar `Entry`.
**Alasan:** aturan yang menentukan kebenaran produk — kunci baris urut `funding_source_id` menaik, `balance_before`/`after` berurutan, penolakan saldo minus, penomoran dokumen — hanya ditulis sekali. Delapan jenis dokumen memakai jalur yang sama, jadi tidak mungkin ada satu fitur yang lupa mengunci atau lupa memperbarui cache.

### D26 — Void menulis mutasi pembalik pada dokumen yang sama
**Keputusan:** membatalkan dokumen menambahkan baris mutasi berlawanan **ke dokumen itu sendiri**, lalu menandainya `status = void`. Tidak ada dokumen pembalik terpisah.
**Alasan:** kalau pembalik jadi dokumen baru, ia akan muncul sebagai baris tambahan di tabel transaksi dan membingungkan pengguna ("kenapa ada dua baris?"). Dengan cara ini daftar tetap satu baris per peristiwa, dokumen void disembunyikan oleh filter `status = 'posted'`, dan saldo tetap bisa direkonstruksi dari total mutasi. Terverifikasi: membuat lalu membatalkan transaksi mengembalikan saldo ke angka semula persis.

### D27 — Edit = void + dokumen baru
**Keputusan:** `PUT` pada transaksi/pengeluaran membatalkan dokumen lama lalu membuat dokumen baru yang menunjuk lama lewat `replaces_document_id`. Response berisi **id baru**.
**Alasan:** mengubah nominal di tempat akan membuat `balance_before`/`after` seluruh mutasi setelahnya bohong. FE harus tahu id berubah setelah edit.

---

## Koreksi kontrak

### D28 — Arah mutasi tarik tunai dikoreksi setelah membaca contoh export
**Sebelumnya (salah):** laci `−amount + admin_in + admin_out`, bank `+amount − admin_bank`.
**Sekarang (benar):** laci `−amount + admin_out`, bank `+amount + admin_in − admin_bank`.

**Alasan:** dokumentasi mewajibkan BE membaca sendiri contoh `.xlsx` di `/docs`, dan pembacaan itu mengungkap aturan yang tidak tertulis di mana pun. Pada `laporan_transaksi_*.xlsx` ada tarik tunai bernominal 500.000 dengan admin dalam 5.000; laci berkurang **tepat 500.000**, sementara `cashflow_*.xlsx` menunjukkan MANDIRI menerima **505.000**. Artinya:

- **admin dalam** = admin yang dipungut lewat sistem bank — masuk ke saldo bank agen, tidak menyentuh laci.
- **admin luar** = admin yang dibayar tunai oleh pelanggan — masuk ke laci.

Rancangan lama menambahkan admin dalam ke laci, yang akan membuat kas fisik lebih kecil dari catatan setiap kali ada tarik tunai ber-admin dalam. Terverifikasi setelah koreksi: BRI menerima 505.000 dan laci berkurang 500.000, persis seperti sistem yang di-benchmark.
**Konsekuensi:** `db/seed/24_ledger_entries.sql` dan `memory/schema_v1.md` §1.1 ikut dikoreksi. Skema tabel tidak berubah.

**Catatan turunan:** pada export, kolom "Admin Luar" / "Admin Cash" berisi `admin_out + admin_counter` — admin loket transfer dilaporkan di kolom yang sama dengan admin tunai tarik tunai, sesuai contoh.
