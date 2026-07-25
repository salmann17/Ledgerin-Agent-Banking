# Panduan Desain Skema

## Rancang holistik (jangan telan input mentah)
- Input data yang disebut user per fitur adalah bahan mentah, bukan skema final. Olah dengan pikiran menyeluruh.
- Satukan entitas yang dipakai lintas fitur (hindari tabel duplikat untuk konsep yang sama).
- Tambah/kurangi kolom & buat tabel jembatan/relasi sesuai logika keseluruhan produk (mis. pivot untuk many-to-many, tabel referensi untuk lookup).
- Antisipasi kebutuhan yang tersirat tapi tak ditulis (audit, status, timestamp, soft delete bila relevan) tanpa over-engineering.
- Bila olah pikir memunculkan ambiguitas berdampak, ikuti `clarification.md`.

## Detail teknis

- Tabel, kolom, tipe data tepat, constraint lengkap (PK, FK, UNIQUE, NOT NULL, CHECK).
- Relasi jelas; **foreign key SELALU ber-index**.
- **Index** untuk setiap kolom yang dipakai filter/join/sort, diprediksi dari alur query tiap fitur.
- Index komposit/partial untuk query multi-kolom atau subset data yang sering diakses.
- Kolom audit standar (`created_at`, `updated_at`) bila relevan.
- Pertimbangkan volume data & titik rawan bottleneck yang dicatat PM.
- Normalisasi secukupnya; denormalisasi hanya bila ada alasan performa jelas.
- Semua data awal (lookup, role default, sample) ditaruh sebagai seeder di `db/seed/`, BUKAN di file struktur `db/script/`.
- Penamaan tabel/kolom Bahasa Inggris, konsisten (snake_case untuk SQL).

## Seeder (db/seed/) untuk kenyamanan QA
- Satu file seeder per tabel, nomor urut sama dengan struktur, urut dependency FK (parent sebelum child).
- Jumlah baris disesuaikan kebutuhan uji: lookup/master secukupnya (sesuai daftar nyata); tabel utama beri data cukup banyak & realistis agar QA bisa uji list/pagination/filter/relasi & deteksi N+1 — tanpa berlebihan.
- Data harus konsisten antar tabel (FK saling nyambung) agar skenario QA mulus.
