# Laporan Revisi FE — v5
Tanggal: 2026-09-23
Penguji: QA

Ronde 3.

**Keterbatasan pengujian yang harus dicatat jujur:** server Chrome MCP terputus di sesi ini, jadi UI **tidak bisa diuji secara interaktif** — tidak ada klik, isi form, atau pemeriksaan kontras visual. Verifikasi FE ronde ini bertumpu pada (a) seluruh rute dimuat, (b) isi **bundel produksi** di `.next/static/chunks` yang benar-benar dikirim ke browser, dan (c) data yang diterima UI dari API. Area yang butuh mata manusia — kontras warna, perilaku modal, responsif di layar kecil — **belum terverifikasi ulang di ronde ini** dan masih bersandar pada hasil ronde 2.

**Temuan `revisi/FE/laporan_v3.md` terbukti sembuh**, diverifikasi langsung di bundel produksi:
- Kolom Nominal: fallback `row.amount || Math.abs(row.entries[0].delta)` **tidak ada lagi** di chunk mana pun. Dokumen pindah saldo ber-admin kini bernilai sama di kedua halaman karena API sudah mengirim `amount` yang benar.
- Menu Penggajian digerbangi: `href:"/penggajian",label:"Penggajian Karyawan",roles:["owner","supervisor"]` — dibandingkan dengan item tanpa gerbang (`href:"/pengeluaran",label:"Pengeluaran Toko"`) yang memang tidak punya `roles`.
- Penjaga akses halaman penggajian hadir di bundel (string "Kamu tidak punya akses ke penggajian" ditemukan).
- 21 rute aplikasi dimuat dengan status 200.

Satu temuan, severity **minor**.

---

## Temuan 1: KPI "Total Pengurangan" tidak bisa dicocokkan dengan kolom Nominal di bawahnya
- severity: minor
- status: open
- langkah reproduksi:
  1. Buka `/ambil-saldo/1`.
  2. Catat satu baris ambil saldo: kolom **Nominal** Rp 200.000, kolom **Admin** Rp 3.000.
  3. Bandingkan dengan kartu KPI **Total Pengurangan** di atas tabel.
- ekspektasi: angka KPI bisa ditelusuri dari kolom yang tampak di tabel, atau labelnya menjelaskan kalau ada komponen lain.
- aktual: KPI menjumlahkan **nominal + admin**. Untuk satu baris di atas, KPI bertambah 203.000 sementara kolom Nominal hanya menunjukkan 200.000. Pengguna yang menjumlah kolom Nominal akan mendapat selisih yang tidak dijelaskan apa pun.
- **angkanya BENAR, ini bukan salah hitung.** Diverifikasi ke ledger: mutasi laci cash memang −203.000, dan `docs/ledgerin.md` baris 99 menyatakan eksplisit "ambil saldo menurunkan (+ admin bila ada)". `balancing = total_deposit − total_withdrawal` juga konsisten. Yang jadi masalah murni keterbacaan label.
- kriteria yang QA tetapkan sendiri (dokumentasi tidak mengaturnya): sebuah KPI yang duduk tepat di atas sebuah tabel harus bisa direkonsiliasi dari kolom tabel itu, atau perbedaannya dijelaskan. Untuk produk rekap, angka yang tidak bisa dicocokkan pengguna adalah angka yang tidak dipercaya — meskipun benar.
- saran perbaikan: tambahkan `hint` pada `KpiTile`, konsisten dengan kartu Balancing di sebelahnya yang sudah memakai pola ini:
  ```tsx
  <KpiTile label="Total Pengurangan" value={rupiah(totalWithdrawal)} hint="Termasuk biaya admin" tone="loss" />
  ```
  Kartu **Total Penambahan** tidak perlu diubah — tambah saldo memang tidak memakai admin, dan BE sudah menolak bila diisi.
- bila FE menilai label sekarang sudah cukup jelas karena kolom Admin tampil bersebelahan, tuliskan alasannya di laporan balasan dan temuan ini ditutup.

---

## Yang belum terverifikasi ulang di ronde ini

Bukan temuan, tapi harus diketahui sebelum produk dinyatakan siap. Hal-hal berikut lulus di ronde 2 dan **tidak bisa diuji ulang** karena alat browser tidak tersedia:

- Kontras teks di seluruh halaman (masalah yang pernah dilaporkan user langsung).
- Perilaku modal: tambah/edit transaksi, pengeluaran, penggajian, hutang, sumber dana.
- Admin otomatis terisi sendiri di form saat nominal masuk rentang aturan (dievaluasi di browser, tidak bisa diuji lewat HTTP).
- Pratinjau struk thermal 80mm dan unggah logo.
- Responsif di layar kecil dan scroll horizontal tabel padat.
- Tampilan visual dashboard staff (gating-nya sudah terbukti benar di sisi API dan di bundel).

Disarankan ronde berikutnya dijalankan setelah alat browser tersedia kembali, khusus untuk menutup daftar ini.
