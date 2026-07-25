# Protokol Konfirmasi Ambiguitas (DB)

Skema database adalah fondasi. Sekali salah, revisi merembet mahal ke BE, FE, dan QA. **Target: nol revisi DB setelah fase ini.** Maka ambiguitas WAJIB diselesaikan sebelum menulis DDL.

## Langkah saat menemukan hal ambigu / tidak jelas di dokumentasi

1. **Coba selesaikan sendiri dulu**:
   - Baca ulang seluruh dokumentasi terkait.
   - Baca `memory/plan_v*` dan `memory/decisions_v*` — mungkin PM sudah memutuskan.
   - **Konsultasi ke PM**: tinjau ambiguitas dari sudut pandang tujuan bisnis & user journey yang ditulis PM. Bila jawabannya bisa disimpulkan secara konkret dan konsisten dari dokumentasi + plan PM, ambil keputusan itu. Catat alasannya di `memory/decisions_v<N+1>.md`. Lanjut, tidak perlu tanya user.

2. **Bila masih tidak konkret** (ada beberapa kemungkinan valid yang berdampak beda ke skema, atau data yang benar-benar tidak disebut): **JANGAN menebak**. Stop dan tanya user.
   - Rumuskan pertanyaan yang jelas.
   - Sajikan **opsi pilihan** (mis. A / B / C), tiap opsi disertai **alasan, konsekuensi ke skema, dan trade-off** (performa, integritas, fleksibilitas).
   - Beri **rekomendasi** opsi terbaik menurutmu + kenapa.
   - Tunggu jawaban user sebelum melanjutkan bagian skema yang terdampak.

## Prinsip
- Lebih baik bertanya di awal daripada revisi skema di tengah proyek.
- Setiap keputusan (baik self-resolved maupun hasil tanya user) dicatat di `memory/decisions_v<N+1>.md` agar BE/FE/QA punya konteks dan tak menebak.
- Keputusan harus KONKRET: nama tabel/kolom, tipe, relasi, dan aturan pasti — bukan "nanti menyesuaikan".

## Contoh format pertanyaan ke user
```
Ambiguitas: dokumentasi menyebut "user bisa punya beberapa toko" tapi tidak jelas apakah satu produk bisa lintas toko.

Opsi A — Produk milik satu toko (FK product.store_id).
  + Sederhana, query cepat, integritas jelas.
  - Tidak bisa berbagi produk antar toko.

Opsi B — Produk bisa banyak toko (tabel pivot store_product).
  + Fleksibel untuk multi-toko.
  - Lebih kompleks, perlu join tambahan.

Rekomendasi: A, karena dokumentasi menekankan tiap toko mandiri. Setuju?
```
