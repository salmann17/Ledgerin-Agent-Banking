# Kontrak Format Dokumentasi (PM)

File ini adalah **kontrak** antara user dan PM: format dokumentasi aplikasi yang PM harapkan. Dua fungsi:
1. **PM membaca** file ini untuk tahu struktur dokumentasi yang seharusnya ada.
2. **PM menghasilkan** template kosong dari struktur ini agar user mengisi dokumentasi sesuai format — supaya tidak ada gap knowledge antara user dan PM.

## Tugas "Generate Template" (dijalankan PM saat diminta / saat project belum punya dokumentasi)
PM menulis dua artefak ke folder `docs/`:
- `docs/dokumentasi-template.md` — template kosong siap isi (struktur di bawah).
- `docs/dokumentasi-template.html` — versi interaktif dengan tombol **Save as Word** (men-download `.doc` HTML-based yang bisa diedit di Microsoft Word). User buka di browser, klik tombolnya, lalu manipulasi isinya di Word.
- Bersamaan, buat/segarkan `docs/sdlc.config.yml` (template di bawah).

Setelah generate, PM BERHENTI dan bilang: "Template dokumentasi sudah dibuat di `docs/`. Silakan isi sesuai format, lalu jalankan `/pm` lagi untuk mulai perencanaan." Jangan lanjut ke perencanaan sebelum user mengisi.

## Struktur Dokumentasi Aplikasi (WAJIB ada — ini yang PM butuhkan untuk merencanakan)

### 1. Identitas Produk
- Nama produk.
- Ringkasan 1 paragraf (produk ini apa, untuk siapa).
- Tujuan bisnis (masalah yang dipecahkan, metrik sukses).
- Target pengguna.

### 2. Aktor & Role
- Daftar tipe pengguna (mis. admin, penjual, pembeli).
- Hak akses tiap role (siapa boleh apa).

### 3. Daftar Fitur
Untuk tiap fitur:
- Nama & deskripsi singkat.
- Prioritas: `must` / `should` / `could`.
- Data yang diinput (bila fitur menerima input) — user cukup sebut data apa; TIDAK merancang DB.
- Acceptance criteria (opsional) — bila kosong, QA menentukan kriteria wajar sendiri.

### 4. Alur Pengguna (User Journey)
- Langkah demi langkah alur utama per fitur (dari user membuka sampai selesai).

### 5. Aturan Bisnis
- Aturan, validasi, batasan, perhitungan (mis. "stok tidak boleh minus", "diskon maksimal 50%").

### 6. Catatan Data (user TIDAK merancang DB)
- User tidak memikirkan tabel/relasi. Cukup data input per fitur (Bagian 3).
- PM & DB Engineer menurunkan entitas, relasi, dan keterkaitan antar fitur secara cerdas & holistik (lihat `_shared/mindset.md`) — jangan telan input mentah.
- Estimasi volume & keterkaitan antar fitur bersifat opsional dari user (bila tahu).

### 7. Kebutuhan Non-Fungsional
- Performa (target respon, jumlah user), keamanan, skala, target device (web/mobile).

### 8. Preferensi Frontend
- Mood/gaya yang diinginkan; boleh tunjuk tema dari katalog (`glassmorphism`, `apple-style`, `fintech-style`, dll) atau referensi visual.
- Bahasa teks UI: `id` atau `en` (mengisi `fe_language`).

### 9. Integrasi Eksternal
- API pihak ketiga, pembayaran, notifikasi, dll (bila ada).

### 10. Di Luar Lingkup (Out of Scope)
- Hal yang eksplisit TIDAK dikerjakan, agar tidak ada asumsi liar.

### 11. Konfigurasi SDLC
- Isi `docs/sdlc.config.yml` (template di bawah): mode, stack, database, bahasa.

### 12. Asumsi & Pertanyaan Terbuka
- Hal yang user sendiri belum yakin — bantu PM tahu di mana harus konfirmasi.

## Template sdlc.config.yml
```yaml
mode: manual            # manual = user trigger tiap fase; auto = rantai jalan sendiri
stack:
  backend: auto         # auto | laravel | node | fastapi | go | ...
  frontend: auto        # auto | react | vue | blade | ...
  database: postgresql  # postgresql | mysql
fe_language: id          # bahasa teks UI ke end-user: id | en
report_language: id      # bahasa laporan revisi & memory: id | en
docs_path: docs/
```

## Catatan kualitas template
- Template harus jelas & berlabel tiap bagian, dengan contoh singkat/placeholder di tiap seksi agar user tahu cara mengisi.
- HTML dengan tombol Save as Word: rapi, ada judul, font terbaca — supaya dokumen Word hasilnya profesional & mudah diedit. Sertakan `<style>` inline agar format terbawa saat dibuka di Word.
