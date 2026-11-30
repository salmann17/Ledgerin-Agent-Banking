# Laporan Revisi FE — v8
Tanggal: 2026-09-25
Penguji: QA
Pemicu: laporan langsung dari user

Ronde 6. Dipicu laporan user: *"login sebagai hartono, di Hak Akses Pegawai saya centang lihat profit, lalu saat login ke akun budi malah profitnya tidak terlihat."*

**Sisi server terbukti bersih.** Seluruh F1–F19 diuji ulang: 27 endpoint GET 200, isolasi tenant 12 endpoint semua 404, permission baca 0 bocor di 4 titik, ketujuh rumus `gross_profit` tepat, edit & hapus presisi (selisih nol), integritas ledger nol di semua invarian.

Satu temuan, severity **major**, ada di frontend.

---

## Temuan 1: Cache browser tidak dibersihkan saat ganti akun, data pengguna sebelumnya ikut terbawa
- severity: major
- status: open

### Yang dilaporkan user vs yang sebenarnya terjadi

User mengira pengaturan hartono berpengaruh ke budi. Itu **tidak terjadi** — dan sudah dibuktikan:

```
SEBELUM hartono mencentang:
  Agen Jaya Makmur | staff | dashboard.view_profit | f
  Berkah Digital   | staff | dashboard.view_profit | t

SESUDAH hartono mencentang (PUT /permissions/staff):
  Agen Jaya Makmur | staff | dashboard.view_profit | f   <-- tidak tersentuh
  Berkah Digital   | staff | dashboard.view_profit | t
```

Server juga mengirim angka profit **lengkap** ke budi, dan `/me` budi mengembalikan `role: owner` dengan 63 izin semuanya `true`. Karena `can()` di FE selalu mengembalikan `true` untuk owner, kartu Profit **pasti dirender** untuk budi.

Jadi yang user lihat bukan kartu yang hilang, melainkan **angka yang salah** — angka milik hartono.

### Langkah reproduksi

1. Login sebagai `hartono@berkahdigital.id`, buka Dashboard. SWR menyimpan hasil `/dashboard/summary?year=2026&month=9`.
2. Logout, lalu login sebagai `budi@agenjaya.id` **di tab yang sama**.
3. Dashboard budi menampilkan angka milik Berkah Digital.

Selisihnya sangat kentara, dan menjelaskan kenapa user merasa profitnya "tidak terlihat":

| field | Hartono (Berkah Digital) | Budi (Agen Jaya Makmur) |
|---|---|---|
| total transaksi | 149 | 5.217 |
| omset | 33.079.000 | 1.010.463.000 |
| profit kotor | 912.500 | 31.936.000 |
| **pengeluaran** | **0** | 21.825.000 |
| profit bersih | 784.500 | 5.481.000 |

Angka hartono kecil dan pengeluarannya nol, sehingga di layar budi tampak seolah datanya kosong.

### Akar masalah

Empat hal bertemu, dan semuanya ada di kode:

1. **Kunci cache SWR hanya berisi URL**, tidak memuat identitas pengguna:
   ```
   hartono -> /dashboard/summary?year=2026&month=9
   budi    -> /dashboard/summary?year=2026&month=9   (kunci identik)
   ```

2. **`logout()` tidak membersihkan cache SWR.** Ia hanya menghapus token dan context:
   ```ts
   clearSession();
   setMe(null);
   router.push("/login");
   ```

3. **`login()` juga tidak membersihkannya.**

4. **Perpindahan halaman memakai `router.push()`, bukan muat ulang penuh.** Artinya konteks JavaScript tidak pernah direset, dan cache SWR — yang berupa Map global di level modul — bertahan hidup melewati logout dan login.

Penyisiran seluruh codebase mengonfirmasi: **tidak ada satu pun pemanggilan `useSWRConfig`, `cache.clear()`, atau `mutate` global.** Cache itu memang tidak pernah dibersihkan sejak aplikasi dibuka.

Dua pengaturan di `src/lib/hooks.ts` memperparah:
- `dedupingInterval: 4000` — bila kunci yang sama diminta lagi dalam 4 detik, SWR **tidak menembak ulang sama sekali**. Ganti akun cepat berarti data lama bertahan tanpa pernah disegarkan.
- `keepPreviousData: true` pada `useList` — sengaja menahan data lama saat kunci berubah.

### Kenapa ini major, bukan minor

1. **Data keuangan usaha lain tampil di layar.** Server-nya benar, tapi yang dilihat pengguna salah. Untuk aplikasi pembukuan, satu kali saja ini terjadi di depan klien, kepercayaannya habis.
2. **Menembus seluruh penggerbangan permission yang dibangun tiga ronde.** Bila owner membuka Dashboard lalu logout dan pegawai login di tab yang sama, pegawai berpeluang melihat angka profit yang baru saja dilihat owner — padahal server sudah benar menolak mengirimkannya untuk pegawai itu.
3. **Menyentuh semua halaman**, bukan cuma Dashboard. Setiap `useData` dan `useList` memakai pola kunci yang sama.

### Saran perbaikan

Bersihkan cache SWR di **dua tempat**: saat `logout()` dan saat `login()`/`register()`. Keduanya perlu, karena pengguna bisa berpindah akun tanpa logout (langsung membuka `/login` lalu masuk dengan akun lain).

```tsx
import { useSWRConfig } from "swr";

const { mutate } = useSWRConfig();

const bersihkanCache = useCallback(() => {
  void mutate(() => true, undefined, { revalidate: false });
}, [mutate]);
```

Panggil `bersihkanCache()` sebelum `router.push(...)` di `login`, `register`, dan `logout`.

**Alternatif yang lebih tegas bila ingin jaminan penuh:** ganti `router.push("/login")` di `logout` menjadi `window.location.href = "/login"`. Muat ulang penuh akan mengosongkan seluruh memori JavaScript, termasuk cache SWR, tanpa perlu bergantung pada API SWR. Sedikit lebih lambat, tapi untuk aplikasi keuangan jaminan itu sepadan.

QA menyarankan **keduanya**: bersihkan cache secara eksplisit (agar pergantian akun tanpa logout juga aman), dan pakai muat ulang penuh saat logout sebagai jaring pengaman.

### Verifikasi yang diminta setelah perbaikan

1. Login hartono, buka Dashboard, catat angkanya.
2. Logout, login budi **di tab yang sama**, buka Dashboard.
3. Angka yang tampil harus **langsung** milik Agen Jaya Makmur — tidak ada kedipan angka Berkah Digital, walaupun pergantiannya dilakukan dalam hitungan detik.
4. Ulangi tanpa logout: dari dashboard hartono, ketik `/login` di alamat, masuk sebagai budi. Hasilnya harus sama.
5. Ulangi untuk pasangan owner -> pegawai satu tenant (`budi` lalu `eko`), dan pastikan kartu Profit tidak pernah sempat muncul di layar eko.

---

## Catatan keterbatasan pengujian

Server Chrome MCP masih terputus, jadi **reproduksi visual tidak bisa dilakukan**. Temuan ini ditegakkan dari tiga sisi yang saling menguatkan:

1. **Bukti server** — dibuktikan bahwa server mengirim data yang benar untuk budi, dan bahwa perubahan hartono tidak menyentuh tenant budi. Ini menyingkirkan kemungkinan bug di backend.
2. **Bukti kode** — tidak ada pembersihan cache SWR di seluruh codebase, dan perpindahan halaman memakai `router.push()` yang tidak mereset konteks JavaScript.
3. **Bukti angka** — selisih data kedua tenant cocok persis dengan gejala yang dilaporkan user.

Ketiganya mengarah ke satu penjelasan. Tapi setelah diperbaiki, **verifikasi di browser sungguhan tetap wajib** sebelum dinyatakan selesai — daftar langkahnya ada di atas.


---

## Koreksi asal laporan (ditambahkan 2026-09-25, ronde 7)

User meralat nama akun: yang dia maksud **eko**, bukan budi. Dengan koreksi itu, gejala yang dia laporkan ternyata punya penjelasan lain yang sudah ditangani di `revisi/BE/laporan_v9.md` — yaitu field `profit` dinolkan server walau izinnya sudah dicentang.

**Temuan cache di laporan ini tetap berlaku dan tetap `open`.** Ia ditegakkan bukan dari skenario user, melainkan dari bukti kode yang berdiri sendiri:

- kunci cache SWR hanya berisi URL, tanpa identitas pengguna
- tidak ada satu pun pemanggilan `useSWRConfig`, `cache.clear()`, atau `mutate` global di seluruh codebase
- perpindahan halaman memakai `router.push()` yang tidak mereset konteks JavaScript
- `dedupingInterval: 4000` dapat menekan penyegaran sepenuhnya bila akun diganti dalam 4 detik

Skenario dengan `eko` justru sama rawannya: bila hartono membuka Dashboard lalu eko login di tab yang sama, eko berpeluang melihat angka Berkah Digital — usaha yang sama sekali bukan tempatnya bekerja.

Yang perlu disesuaikan hanya bagian "Langkah reproduksi": ganti `budi` dengan pasangan akun mana pun yang berbeda tenant, misalnya `hartono` lalu `eko`. Mekanisme dan perbaikannya tidak berubah.
