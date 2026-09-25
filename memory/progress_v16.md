# Progress (v16)

## 2026-09-25 — Revisi FE (balasan atas QA ronde 3)

Menangani satu temuan minor `revisi/FE/laporan_v5.md` dan mengevaluasi tawaran opsional dari `revisi/BE/laporan_v6.md`. File yang diubah: `src/app/(app)/ambil-saldo/[outletId]/page.tsx`, satu baris.

**Temuan — KPI "Total Pengurangan" tidak bisa dicocokkan dengan kolom Nominal.** Ditambahkan `hint`, memakai prop yang sudah tersedia di `KpiTile` dan sudah dipakai kartu Balancing di sebelahnya sejak awal. QA menyarankan teks "Termasuk biaya admin"; saya pilih **"Nominal + biaya admin"** karena ia menyebut kedua kolom yang benar-benar tampak di tabel, jadi pembaca langsung tahu apa yang harus dijumlahkan alih-alih sekadar diberi tahu ada komponen tersembunyi.

Kartu "Total Penambahan" sengaja dibiarkan tanpa hint — tambah saldo memang tidak memakai admin dan BE menolak bila diisi, jadi memberi hint di sana malah menyiratkan komponen yang tidak ada.

Diverifikasi dengan membuat satu ambil saldo nominal 200.000 + admin 3.000: KPI naik dari 4.269.500 ke 4.472.500, persis 203.000, cocok dengan hint dan dengan mutasi ledger −203.000.

**Field `balances` dari BE — diperiksa, diputuskan tidak dipakai.** BE menawarkannya sebagai cara opsional menghemat satu request refetch tiap simpan. Setelah menelusuri ketiga halaman yang relevan, ternyata **tidak ada satu request pun yang bisa dihemat**:

- Halaman Pengeluaran memanggil `/outlets/{id}/balances` untuk mendapat **daftar lengkap** sumber dana yang mengisi dropdown form. `balances` hanya berisi satu platform terdampak, jadi menambalnya sebagian akan membuat saldo platform lain basi di dropdown yang sama — refetch tetap diperlukan.
- Halaman Catat Hutang dan Penggajian memanggilnya **lazy** (`useData(target ? ... : null)`), hanya saat modal dibuka. Setelah simpan, modal ditutup dan hook kembali `null` — memang tidak pernah ada refetch setelah simpan.

Jadi mengadopsinya hanya menambah jalur kode baru, termasuk penanganan bila array datang kosong seperti diperingatkan BE, tanpa mengurangi beban apa pun. Field-nya tetap ada di kontrak dan dicatat di `memory/ui_v4.md` sebagai pilihan yang tepat bila nanti muncul layar yang perlu menampilkan saldo satu platform tanpa menutup modal.

Ini keputusan yang sengaja diambil dan ditulis alasannya, bukan sekadar melewatkan tawaran BE.

**Aturan baru yang dicatat di `ui_v4.md`:** setiap KPI yang duduk di atas tabel harus bisa direkonsiliasi dari kolom tabel itu; kalau tidak bisa, beri `hint` yang menyebut kolom mana saja yang dijumlahkan.

**Regresi.** `tsc --noEmit` dan `next build` bersih. 20 rute dimuat 200. Perubahan ronde sebelumnya masih utuh di bundel produksi: kolom Nominal tanpa tebakan `Math.abs`, menu Penggajian ber-`roles:["owner","supervisor"]`, penjaga akses halaman penggajian.

**Catatan lingkungan.** Container `ledgerin-db` ditemukan berstatus `Exited` di awal fase dan harus dinyalakan ulang dengan `docker compose up -d`. Data seeder tetap utuh (8.607 transaksi, 0 saldo negatif), tapi tanggalnya dari seeding dua hari lalu — QA sebaiknya seed ulang sebelum menguji filter tanggal, karena seluruh tanggal seeder relatif terhadap waktu seeding.

**Keterbatasan yang masih berlaku.** Server Chrome MCP masih terputus, jadi UI belum diuji interaktif selama dua ronde. Untuk perbaikan ronde ini dampak visualnya sangat kecil — satu baris teks kecil di bawah angka KPI memakai komponen dan prop yang sudah ada — jadi risiko regresi tampilannya mendekati nol. Tapi daftar yang lebih besar (kontras, modal, admin otomatis, struk thermal, responsif) tetap terbuka dan dicatat di `state_v16.md`.
