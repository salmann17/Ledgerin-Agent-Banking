# Checklist Uji QA

## Fungsional
- Setiap alur user (user journey) berhasil end-to-end.
- Hasil tiap aksi sesuai ekspektasi dokumentasi.
- CRUD/aksi utama tiap fitur bekerja.

## Kesesuaian
- UI & perilaku sesuai dokumentasi.
- Teks UI sesuai `fe_language`.
- Otorisasi per role benar (user tak boleh akses fitur di luar haknya).

## Performa / Bottleneck (prioritas tinggi)
- Pantau panel network: deteksi request berlebih/duplikat.
- Tanda **N+1**: banyak request sejenis beruntun saat memuat list -> temuan BE.
- Payload besar / response lambat.
- Cek query backend bila bisa (log / EXPLAIN) untuk konfirmasi N+1.
- FE: render/fetch berulang, tidak ada pagination untuk list besar.

## Error / Edge case
- Input invalid ditolak dengan pesan jelas.
- Data kosong (empty state) tampil benar.
- Akses tanpa izin diblokir.
- Kegagalan jaringan/endpoint ditangani (error state).
