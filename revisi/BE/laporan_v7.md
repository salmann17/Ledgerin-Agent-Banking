# Laporan Revisi BE — v7
Tanggal: 2026-09-25
Penguji: QA

Ronde 4. Seluruh F1–F19 diuji ulang dari nol dengan seed baru pada tanggal 25.

**Temuan ronde 3 terbukti sembuh:**
- `balances` hadir dan akurat di kelima endpoint pemotong saldo. Nilainya dicocokkan dengan `GET /outlets/1/funding-sources` setelah tiap operasi — keenam kasus cocok persis, termasuk `paid → pending` yang memulihkan saldo ke 19.254.000.
- `total_salary` benar di `POST` (3.300.000) dan `PUT /payrolls` (3.750.000).
- `POST /transactions` tidak berubah, tetap mengembalikan `entries`.

**Yang lulus tanpa temuan:** rumus `gross_profit` ketujuh jenis beserta arah mutasi dan `cash_direction`; edit (id berubah, dokumen lama ter-void, koreksi tepat) dan hapus (selisih nol); ketiga penanggung biaya pindah saldo; balancing; CRUD sumber dana termasuk urutan drag dan tolak-hapus-saat-bersaldo; pengeluaran; penggajian; hutang & pelanggan; struk (`total_paid` 507.500); master bank; admin otomatis termasuk penolakan rentang beririsan; 3 export dengan header periode tepat; pratinjau WA; isolasi tenant 12 endpoint semua 404; batas antar-outlet 4 role; penegakan seluruh permission tulis; permission baca (0 bocor di 4 titik setelah izin supervisor dicabut); mode supervisor `central` ⇄ `per_outlet`; onboarding tenant baru dari nol; 26 endpoint GET semua 200; 8 input ngawur ditolak 4xx; rotasi refresh token; user nonaktif ditolak login. Performa 10–39 ms, tidak ada N+1. Integritas ledger bersih setelah 22 dokumen uji.

Satu temuan, severity **minor**.

---

## Temuan 1: Dropdown pegawai tidak memuat owner/supervisor, sehingga filter per pegawai tidak pernah menjumlah utuh
- severity: minor
- status: open
- langkah reproduksi:
  1. Sebagai owner, catat satu transaksi di outlet 1 (misalnya `POST /transactions` jenis `agent_fee`).
  2. `GET /outlets/1/users` — sumber dropdown "Pegawai" di halaman transaksi.
  3. `GET /dashboard/outlets` — perhatikan `staff[]` tiap kartu cabang.
  4. Bandingkan total transaksi dengan jumlah hasil filter tiap opsi dropdown.
- ekspektasi: pilihan yang tersedia di filter pegawai bisa menjelaskan seluruh angka "Semua pegawai". Kalau tidak, pengguna menemukan selisih yang tidak bisa ditelusuri dari UI.
- aktual: owner dan supervisor punya `outlet_id = NULL`, sedangkan kedua sumber dropdown menyaring `outlet_id = <outlet>`:
  ```sql
  -- staffByOutlet (dashboard.go:280) dan /outlets/{id}/users
  WHERE tenant_id = $1 AND outlet_id = ANY($2) AND deleted_at IS NULL
  ```
  Jadi keduanya hanya berisi staff/admin outlet. Bukti terukur:
  ```
  /outlets/1/users              -> [Hesti Puspita (staff), Gilang Ramadhan (staff)]
  total agent_fee outlet 1      -> 193
    user_id=1  Hesti (staff)    ->   0
    user_id=2  Gilang (staff)   -> 192
    user_id=9  Budi (owner)     ->   1   <-- benar, tapi tidak ada di dropdown
  ```
  Pada kartu cabang dashboard gejalanya sama: jumlah per pegawai 1736 sementara total 1737.
- **filter BE-nya sendiri BENAR.** `user_id=9` mengembalikan 1, persis sesuai data. Yang kurang hanya daftar pilihan yang ditawarkan ke pengguna — jadi ini soal kelengkapan sumber dropdown, bukan salah hitung.
- kenapa ini nyata dan bukan kasus buatan: `plan_v2.md` §2 menyebut owner sebagai **"default 'user pemindah' saldo"**, jadi owner memang dirancang untuk mencatat dokumen. Seeder kebetulan tidak menghasilkan transaksi milik owner, tapi itu sifat data contoh — bukan bukti bahwa di lapangan tidak terjadi. Begitu pemilik usaha ikut melayani di loket, selisihnya langsung muncul.
- ada juga inkonsistensi internal: opsi "Semua pegawai" **memasukkan** transaksi owner, tetapi tidak ada satu pun opsi individual yang bisa menampilkannya. Bagian dan totalnya tidak pernah bertemu.
- saran perbaikan, dua pilihan:
  1. **Sertakan aktor lintas outlet yang punya aktivitas di outlet itu.** Tambahkan ke `staff[]` dan sumber dropdown transaksi user ber-`outlet_id NULL` yang pernah menjadi `created_by` dokumen di outlet tersebut. Paling akurat, dan daftarnya tetap ringkas karena hanya yang benar-benar punya transaksi.
  2. **Selalu sertakan owner dan supervisor** yang berhak atas outlet itu, walau belum punya transaksi.
- **catatan penting soal batas perubahan:** `GET /outlets/{id}/users` juga dipakai halaman **Kelola User** untuk mendaftar pegawai outlet. Menambahkan owner ke endpoint itu akan mengotori halaman manajemen user. Jadi sebaiknya daftar untuk **filter** dipisahkan dari daftar untuk **manajemen** — misalnya field baru pada respons dashboard, dan endpoint atau parameter tersendiri untuk dropdown halaman transaksi. FE hanya perlu mengganti sumber datanya setelah BE menyediakan.
- bila BE menilai owner memang tidak seharusnya muncul di filter "Pegawai", alternatif yang sah adalah mengubah label opsi agregat dari "Semua pegawai" menjadi "Semua" dan menambahkan opsi eksplisit untuk pencatat non-pegawai. Tuliskan pilihannya di laporan balasan; yang penting bagian dan totalnya bisa dipertemukan.
