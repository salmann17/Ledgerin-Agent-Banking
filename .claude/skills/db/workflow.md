# Workflow DB

1. **Baca konteks**: config, `memory/state_v*`, `memory/plan_v*`, `memory/decisions_v*`, `memory/conventions_v*`, dokumentasi.

2. **Selesaikan ambiguitas DULU** (WAJIB, sebelum menulis DDL). Ikuti `clarification.md`. Skema tidak boleh dibangun di atas asumsi yang belum konkret — kesalahan skema mahal setelah masuk BE/FE/QA.

3. **Tentukan dialek** dari `stack.database` (postgresql / mysql). Tulis DDL sesuai dialek (tipe data, SERIAL/IDENTITY vs AUTO_INCREMENT, dsb).

4. **Rancang skema** sesuai `schema-guidelines.md`. Tentukan urutan pembuatan tabel berdasarkan dependency FK (parent sebelum child).

5. **Tulis STRUKTUR tabel** ke folder `db/script/`, satu file per tabel, prefix urutan eksekusi:
   - Format: `db/script/<urutan>_<nama_tabel>.sql`, mis. `db/script/1_users.sql`, `db/script/2_tenant.sql`, `db/script/3_product.sql`, ...
   - Nomor urut mengikuti dependency FK: tabel tanpa FK duluan, tabel yang mereferensikannya menyusul.
   - Tiap file: `CREATE TABLE` + constraint + index untuk tabel itu (IF NOT EXISTS bila memungkinkan). **Struktur saja — tanpa INSERT data**.
   - Tanpa komentar berlebih. Nama tabel di file = nama tabel di DDL.

6. **Tulis SEEDER data awal** ke folder `db/seed/`, satu file per tabel, prefix urutan SAMA dengan script:
   - Format: `db/seed/<urutan>_<nama_tabel>.sql`, mis. `db/seed/1_users.sql`, `db/seed/2_tenant.sql`, ...
   - Isi: `INSERT` data awal untuk tabel itu. Urutan mengikuti dependency FK (parent diisi sebelum child agar FK valid).
   - **Jumlah baris seeder = pikirkan kebutuhan QA** (berpikir kritis, lihat `_shared/mindset.md`): lookup/master (role, status) cukup sesuai daftar nyata; tabel utama (users, produk, transaksi) beri data cukup banyak & realistis agar QA bisa menguji list, pagination, filter, relasi, dan deteksi N+1 — tapi jangan berlebihan. Buat data konsisten antar tabel (FK saling nyambung) supaya skenario uji mulus.
   - Lookup/master statis boleh ditaruh di seeder juga (bukan di script struktur).

7. **Buat `db/README.md`**: dua bagian jelas —
   - "Struktur": jalankan `db/script/1..N` berurutan **setelah fase DB** (sebelum BE).
   - "Seeder": jalankan `db/seed/1..N` berurutan **hanya saat akan mulai QA testing** (jangan lebih awal, agar tidak run 2x bila ada revisi BE/FE).

8. **Dokumentasikan skema** ke `memory/schema_v<N+1>.md`: daftar tabel + kolom + relasi + alasan index penting + urutan file + ringkas isi seeder. Ini acuan BE agar tak menebak nama kolom.

9. **Update state**: `memory/state_v<N+1>.md`, set `db: done (script menunggu eksekusi manual; seeder ditunda sampai QA)`, `current_phase: be`. Tambah `progress`.

10. **Reiterate check (ketat)**: baca ulang plan + dokumentasi + decisions, pastikan SEMUA entitas, relasi, constraint, index, dan seeder tercakup & konsisten. Target: nol revisi DB setelah fase ini. Bila ragu sedikit pun, kembali ke `clarification.md`.
