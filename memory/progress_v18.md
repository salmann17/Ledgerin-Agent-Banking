# Progress (v18)

## 2026-09-25 — Revisi BE (balasan atas QA ronde 4)

Menangani satu temuan minor `revisi/BE/laporan_v7.md`: dropdown pegawai tidak memuat owner/supervisor, sehingga filter per pegawai tidak pernah menjumlah utuh. File yang berubah: `internal/app/dashboard.go`, `user.go`, `router.go`.

**Dua keputusan desain yang layak dicatat.**

*Pertama, cara menentukan isi daftar.* QA menawarkan dua opsi: hanya pencatat yang punya aktivitas di outlet itu (paling akurat), atau selalu sertakan owner/supervisor yang berhak. Saya ambil yang kedua, alasannya biaya kueri. Opsi pertama menuntut `SELECT DISTINCT created_by FROM ledger_documents WHERE outlet_id = ...` — memindai seluruh dokumen outlet setiap kali dashboard dimuat. Pada ~8.600 dokumen itu masih cepat, tapi bebannya tumbuh seiring riwayat, sementara dropdown ini ikut dirender di tiap pemuatan dashboard. Opsi kedua hanya menyentuh `users` dan `supervisor_assignments` yang keduanya tabel kecil, jadi waktunya konstan berapa pun riwayatnya. Terukur: `/outlets/1/recorders` 17 ms, `/dashboard/outlets` 12 ms.

Konsekuensi yang diterima sadar: owner bisa muncul walau belum pernah mencatat di outlet itu, dan memilihnya menghasilkan nol baris. Itu wajar untuk sebuah filter — Hesti Puspita (staff nonaktif) sudah lama berperilaku begitu.

*Kedua, kenapa endpoint baru dan bukan melebarkan `/outlets/{id}/users`.* QA sudah memperingatkan bahwa endpoint itu dipakai halaman Kelola User. Pemeriksaan menemukan alasan yang lebih kuat: endpoint itu **tidak digerbangi role sama sekali** dan mengembalikan `email`, `username`, serta `whatsapp`. Menambahkan owner ke sana berarti membocorkan kontak pemilik usaha ke setiap kasir yang membuka halaman transaksi. Endpoint baru `GET /outlets/{outletID}/recorders` hanya mengembalikan `id`, `full_name`, `role`.

**Perbaikan.** `staffByOutlet` diganti `recordersByOutlet`: staff/admin outlet + owner + supervisor yang benar-benar mencakup outlet itu (central muncul di semua outlet, `per_outlet` hanya di yang ditugaskan). `userBriefOption` menambah `role` supaya FE bisa memberi label jujur pada opsi non-pegawai.

Kunci `staff` pada `GET /dashboard/outlets` sengaja dipertahankan — hanya isinya yang melebar — sehingga **kartu cabang sembuh tanpa perubahan FE sama sekali**. FE hanya perlu mengganti satu URL untuk dropdown halaman transaksi.

**Verifikasi.** Dibuat satu transaksi sebagai owner di outlet 1, persis kasus pemicu temuan. Ketiga outlet kini menjumlah utuh (1737 = 1737), dan dropdown halaman transaksi menjangkau seluruh 193 transaksi `agent_fee` (192 Gilang + 1 Budi) — sebelumnya hanya 192. Cakupan supervisor juga benar: mode `central` memunculkan Siti di ketiga outlet, mode `per_outlet` hanya di outlet 2 yang ditugaskan. Hak akses endpoint baru rapat: staff outlet sendiri 200, outlet lain 403, tenant lain 404, tanpa token 401.

**Regresi.** 27 endpoint GET semuanya 200. Temuan ronde 2, 3, dan 4 masih sembuh: penggajian 403/200/200, nol field profit bocor ke staff, nominal dokumen non-transaksi benar, `cash_direction` pulsa tetap `in`, `balances` masih hadir. Isolasi tenant 404, permission tulis 403. Integritas ledger bersih. `GET /outlets/{id}/users` terbukti tidak berubah — tetap dua staff Lamongan, halaman Kelola User aman.

Database dikembalikan ke kondisi seed bersih.
