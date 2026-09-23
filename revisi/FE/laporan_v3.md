# Laporan Revisi FE — v3
Tanggal: 2026-09-22
Penguji: QA

Ronde 2. Seluruh halaman dibuka ulang di browser terhadap stack hidup (Postgres docker + API `/api` port 8080 + build produksi FE port 3000), dengan tiga akun: owner `budi`, supervisor `siti`, dan staff `eko`.

**Kelima temuan ronde 1 dan kedua temuan user semuanya masih sembuh:**
- Tenant baru bisa membuat toko pertama dari UI; alur register → dashboard kosong → tambah toko → sumber dana → transaksi pertama terbukti jalan sampai dashboard menampilkan angka.
- Empty state dashboard tampil untuk tenant tanpa toko.
- Kartu cabang menghormati permission.
- Modal solid, tidak tembus pandang.
- Aksi Edit tersedia di transaksi, pengeluaran, sumber dana, dan penggajian.
- **Kontras: ketiga URL yang user laporkan sudah bersih.** `/pindah-saldo/2` menampilkan "Toko aktif **Gresik Kota**" putih terang, nama toko di pemilih `/transaksi` putih, dan nominal "Saldo per platform" di `/transaksi/1` putih. Penyisiran ke seluruh halaman lain tidak menemukan teks gelap di atas tema gelap.
- Transaksi bersisi satu tidak lagi tampil `X → X`.

**Gating permission di UI terbukti benar** dan justru menjadi bukti bahwa Temuan 1 di `revisi/BE/laporan_v3.md` murni masalah server:
- Dashboard staff hanya menampilkan Aset cash, Aset saldo, Total aset, Total transaksi, Omset — kartu Profit kantor, Pengeluaran, dan Profit bersih tidak dirender.
- Halaman `/transaksi/3` milik staff tidak menampilkan kartu **Profit** dan **Total Aset**, tombol **Kirim ke WA** hilang, kolom **Profit** tidak ada di tabel, dan kolom Aksi hanya berisi **Edit** tanpa **Batalkan**.
- Supervisor `per_outlet` hanya melihat cabang yang ditugaskan.

Tema fintech sesuai arahan terakhir user: kartu KPI berwarna kontras (biru, tosca, ungu, merah, emas), efek kaca dipakai pada tabel dan panel, tanpa gradasi berlebihan.

---

## Temuan 1: Kolom Nominal menebak angka dari mutasi pertama, hasilnya meleset
- severity: major
- status: open
- langkah reproduksi:
  1. Sebagai owner, buat pemindahan lintas cabang: nominal **100.000**, admin **5.000**, operasional ditanggung **pengirim**.
  2. Buka `/pindah-saldo/1` → kolom Nominal berbunyi **Rp 100.000**.
  3. Buka `/transaksi/1` → dokumen yang sama, kolom Nominal berbunyi **Rp 105.000**.
- ekspektasi: satu dokumen menampilkan nominal yang sama di semua halaman.
- aktual: dua halaman menyebut angka berbeda untuk dokumen `PDS-000013` yang sama. Selisihnya persis sebesar admin.
- akar masalah: `src/app/(app)/transaksi/[outletId]/page.tsx:131` menambal respons BE yang mengirim `amount: 0` untuk dokumen non-transaksi:

  ```tsx
  { header: "Nominal", align: "right",
    cell: (row) => <span className="num text-sm">{rupiah(row.amount || Math.abs(row.entries[0]?.delta ?? 0))}</span> },
  ```

  `entries[0].delta` untuk sisi pengirim adalah −(nominal + admin), sehingga yang tampil adalah nominal + admin. Untuk dokumen tanpa admin tambalan ini kebetulan benar, jadi cacatnya hanya muncul saat ada admin — yang justru kasus paling sering pada pemindahan lintas cabang.
- **urutan perbaikan**: ini menunggu BE dulu. Temuan 2 di `revisi/BE/laporan_v3.md` meminta BE mengisi `amount`, `source_name`, dan `destination_name` untuk seluruh `doc_type`. Setelah BE selesai, hapus fallback `|| Math.abs(...)` dan render `row.amount` apa adanya, lalu isi kolom Sumber Dana dari `source_name`/`destination_name` alih-alih menurunkannya dari `entries`.
- verifikasi yang diminta setelah perbaikan: dokumen pindah saldo ber-admin harus menampilkan angka identik di `/pindah-saldo/{id}` dan `/transaksi/{id}`, dan baris pengeluaran, gaji, hutang, pelunasan, serta ambil/tambah saldo harus menampilkan nominal aslinya — bukan nol dan bukan hasil tebakan.

## Catatan: satu perilaku yang diperiksa dan dinyatakan BUKAN cacat

Saat otomasi browser mengisi form login memakai `form_input` lalu mengklik tombol Masuk, submit kadang tidak terpicu tanpa pesan error. QA menelusurinya: `document.querySelector('form').requestSubmit()` pada halaman yang sama langsung berhasil login dan mengarahkan ke `/dashboard` dengan token tersimpan, dan login manual biasa juga berhasil. Jadi ini artefak event sintetis dari alat otomasi terhadap input terkontrol React, bukan bug produk. Tidak perlu ada perbaikan; dicatat di sini supaya tidak muncul lagi sebagai temuan palsu di ronde berikutnya.
