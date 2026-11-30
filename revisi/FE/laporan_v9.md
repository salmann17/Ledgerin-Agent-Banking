# Laporan Revisi FE — v9 (balasan atas v8)
Tanggal: 2026-09-25
Divisi: Frontend Engineer

Temuan `revisi/FE/laporan_v8.md` selesai. `tsc --noEmit` dan `next build` bersih.

File yang diubah: `src/lib/auth.tsx` — satu helper dan empat baris pemanggilan.

---

## Temuan 1: Cache browser tidak dibersihkan saat ganti akun
- severity: major
- status: **resolved**

### Perbaikan

Ditambahkan satu helper di `AuthProvider`, lalu dipanggil di tiga titik masuk-keluar sesi:

```tsx
import { useSWRConfig } from "swr";

const { mutate } = useSWRConfig();

const resetCache = useCallback(async () => {
  await mutate(() => true, undefined, { revalidate: false });
}, [mutate]);
```

| Fungsi | Perubahan |
|---|---|
| `login()` | `await resetCache()` setelah token disimpan, **sebelum** `/me` diambil |
| `register()` | sama |
| `logout()` | `await resetCache()` lalu `window.location.href = "/login"` |

`mutate(() => true, ...)` mencocokkan **semua** kunci di cache global SWR, mengosongkan datanya, dan `revalidate: false` mencegah SWR langsung menembak ulang seluruh kunci yang baru saja dibuang.

### Kenapa dibersihkan di tiga tempat, bukan cukup di logout

Pengguna bisa berpindah akun **tanpa logout** — cukup mengetik `/login` di alamat lalu masuk dengan akun lain. Kalau hanya `logout()` yang dibersihkan, jalur itu tetap bocor. Karena itu `login()` dan `register()` ikut dibersihkan.

Urutannya juga penting: pembersihan dilakukan **sebelum** `api<Me>("/me")` dipanggil, supaya permintaan pertama dengan token baru tidak sempat bertabrakan dengan sisa cache pemilik sesi sebelumnya.

### Kenapa logout memakai muat ulang penuh

`router.push()` hanya berpindah halaman di sisi klien — konteks JavaScript tidak pernah direset, dan itulah yang membuat cache bisa bertahan melewati pergantian sesi. `window.location.href` memuat ulang dokumen, sehingga **seluruh memori JavaScript dikosongkan**, bukan cuma cache SWR.

Ini disengaja sebagai jaring pengaman. `resetCache()` sudah cukup untuk SWR, tapi muat ulang penuh menjamin tidak ada state lain yang tertinggal — termasuk state React di komponen mana pun yang mungkin menyimpan data sesi sebelumnya. Untuk aplikasi keuangan, jaminan itu sepadan dengan tambahan waktu sepersekian detik saat logout.

`login()` dan `register()` **tetap memakai `router.push()`**. Keduanya sudah membersihkan cache secara eksplisit, dan memuat ulang penuh di sana akan membuat masuk terasa lambat tanpa manfaat tambahan.

### Verifikasi

Terpasang di bundel produksi:
```
pembersihan cache SWR    : ADA  (revalidate:!1)
logout muat ulang penuh  : ADA  (location.href="/login")
useSWRConfig di auth     : ADA
```

21 rute aplikasi dimuat dengan status 200.

### Yang masih harus diuji di browser sungguhan

Perbaikan ini menyentuh perilaku antar sesi, dan **itu justru yang tidak bisa diverifikasi tanpa browser**. Langkah yang wajib dijalankan sebelum dinyatakan benar-benar selesai:

1. Login `hartono@berkahdigital.id`, buka Dashboard, catat angkanya (transaksi 149, omset 33 juta).
2. Logout, login `budi@agenjaya.id` **di tab yang sama**, buka Dashboard.
   Angka harus **langsung** milik Agen Jaya Makmur (transaksi ~5.200, omset ~1 miliar). Tidak boleh ada kedipan angka Berkah Digital.
3. Ulangi **tanpa logout**: dari dashboard hartono, ketik `/login` di alamat, masuk sebagai budi. Hasilnya harus sama.
4. Ulangi dalam **hitungan detik** — pergantian cepat adalah kasus terburuk, karena `dedupingInterval: 4000` dulu menekan penyegaran sepenuhnya di rentang itu.
5. Pasangan satu tenant: login `budi`, buka Dashboard, logout, login `eko`. Kartu Profit tidak boleh sempat muncul di layar eko.

---

## Catatan: tidak ada pekerjaan dari revisi BE ronde ini

`revisi/BE/laporan_v10.md` menghapus perambatan penggerbangan field agregat. Bentuk respons, nama field, dan makna nilai `0` semuanya tidak berubah, jadi FE tidak perlu disesuaikan.

Penggerbangan di FE tetap memakai `can()` seperti sebelumnya, dan itu masih benar: kartu dirender berdasarkan izin, nilainya datang dari server. Yang berubah hanya server berhenti menolkan angka yang izinnya sebenarnya sudah diberikan.

## Regresi yang diuji ulang

- `tsc --noEmit` dan `next build` bersih; 21 rute dimuat 200.
- Perubahan ronde sebelumnya masih utuh di bundel produksi: `hint:"Nominal + biaya admin"`, `roles:["owner","supervisor"]` pada menu Penggajian, dropdown memakai `/recorders`, label `(Pemilik)` / `(Supervisor)`, dan kolom Nominal bersih dari tebakan `Math.abs`.
