# Laporan Revisi FE — v7
Tanggal: 2026-09-25
Divisi: Frontend Engineer

Tidak ada laporan QA yang terbuka untuk FE. Pekerjaan ronde ini datang dari penyesuaian kontrak di `revisi/BE/laporan_v8.md` / `memory/api_v5.md`. `tsc --noEmit` dan `next build` bersih.

File yang diubah: `src/lib/format.ts`, `src/lib/types.ts`, `src/app/(app)/layout.tsx`, `src/app/(app)/transaksi/[outletId]/page.tsx`, `src/app/(app)/dashboard/page.tsx`, `src/app/(app)/laporan/[outletId]/page.tsx`.

---

## Penyesuaian 1: Dropdown pencatat memakai `/outlets/{id}/recorders`
- status: **resolved**
- BE meminta satu baris: ganti sumber dropdown "Pegawai" di halaman transaksi. Dikerjakan.
- Kartu cabang dashboard memang tidak perlu ganti sumber — BE mempertahankan kunci `staff` dan hanya melebarkan isinya, jadi dropdown-nya sembuh sendiri.

## Penyesuaian 2: Label untuk pencatat non-pegawai
- status: **resolved**
- Tanpa ini, pemilik usaha muncul di daftar berjudul "Pegawai" tanpa penjelasan.
- `roleLabel` sebelumnya berupa fungsi privat di `layout.tsx`. Dipindahkan ke `src/lib/format.ts` dan diekspor, ditambah helper baru:
  ```ts
  export function namaPencatat(nama: string, role: string) {
    return role === "owner" || role === "supervisor" ? `${nama} (${roleLabel(role)})` : nama;
  }
  ```
  `layout.tsx` kini mengimpor `roleLabel` dari sana — tidak ada lagi dua salinan pemetaan role di codebase.
- Hanya `owner` dan `supervisor` yang diberi akhiran. `staff` dan `admin` memang pegawai outlet tersebut, jadi memberi akhiran pada mereka hanya menambah keriuhan tanpa menjelaskan apa pun.
- hasil yang tampil di kedua dropdown:
  ```
  Gilang Ramadhan
  Hesti Puspita
  Budi Santoso (Pemilik)
  Siti Rahmawati (Supervisor)
  ```
- **label "Semua pegawai" sengaja dipertahankan.** BE menawarkan alternatif mengubahnya jadi "Semua". Saya tidak ambil: `docs/ledgerin.md` baris 47 menyebut opsi itu dengan nama tersebut, dan akhiran role sudah cukup menjelaskan bahwa daftarnya memuat pencatat di luar pegawai. Mengubah label yang sudah ditetapkan dokumentasi hanya untuk ketelitian kata bukan pertukaran yang sepadan.

---

## Temuan yang ditemukan sendiri: halaman Laporan Digital punya cacat yang sama

- severity: minor
- status: **resolved**
- cara ketemu: setelah mengganti sumber dropdown di halaman transaksi, saya telusuri siapa lagi yang memakai `/outlets/{id}/users`. Ternyata ada dua lagi, dan salah satunya bermasalah:

  | halaman | pemakaian | benar? |
  |---|---|---|
  | `laporan/[outletId]` | filter "Pilih pegawai" yang ikut jadi parameter `user_id` pada export | **tidak** — cacat yang sama |
  | `penggajian` | memilih pegawai yang akan digaji | benar, harus tetap `/users` |
  | `pengaturan/user/[outletId]` | Kelola User | benar, harus tetap `/users` |

- kenapa ini penting: filter itu tidak sekadar mengubah tampilan, ia masuk ke parameter export. Transaksi yang dicatat pemilik usaha tidak akan pernah bisa diekspor secara terpisah — padahal file Excel itu keluaran yang dipegang dan dicocokkan orang di luar aplikasi. QA tidak menemukan ini karena pengujiannya menembak endpoint export langsung dengan `user_id`, bukan lewat dropdown.
- perbaikan: sumbernya diganti `/recorders` dan opsinya memakai `namaPencatat`, sama seperti halaman transaksi.
- **penggajian sengaja tidak diubah.** Dropdown di sana menjawab pertanyaan "siapa yang digaji", bukan "siapa yang mencatat". Pemilik usaha tidak digaji lewat modul penggajian, jadi memasukkannya ke daftar itu justru salah. Ini contoh kenapa penggantian sumber tidak boleh dilakukan serentak tanpa melihat maksud tiap dropdown.

---

## Pembagian endpoint setelah revisi ini

```
/outlets/{id}/recorders  -> transaksi/[outletId], laporan/[outletId]      (filter pencatat)
/outlets/{id}/users      -> penggajian, pengaturan/user/[outletId]        (daftar pegawai outlet)
```

Aturannya: **filter "siapa yang mencatat" memakai `/recorders`; daftar "siapa pegawai outlet ini" memakai `/users`.** Dicatat juga di `memory/ui_v5.md`.

## Regresi yang diuji ulang

- `tsc --noEmit` dan `next build` bersih; 21 rute dimuat 200.
- Perubahan ronde sebelumnya masih utuh di bundel produksi: `hint:"Nominal + biaya admin"`, `roles:["owner","supervisor"]` pada menu Penggajian, dan kolom Nominal bersih dari tebakan `Math.abs`.
- Halaman Kelola User dan Penggajian terbukti masih memakai `/users` — tidak ikut terbawa.

## Keterbatasan yang masih berlaku

Server Chrome MCP masih terputus, jadi **UI belum diuji interaktif sejak QA ronde 3**. Verifikasi ronde ini bertumpu pada rute yang dimuat, isi bundel produksi, dan data yang diterima UI dari API (daftar opsi dropdown sudah dicocokkan dengan respons `/recorders` dan `staff[]`).

Belum terverifikasi ulang dan masih bersandar pada hasil ronde 2: kontras teks seluruh halaman, perilaku modal tambah/edit, admin otomatis yang terisi sendiri saat mengetik nominal, pratinjau struk thermal 80mm, dan responsif layar kecil.
