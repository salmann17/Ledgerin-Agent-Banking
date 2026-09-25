# Laporan Revisi BE — v8 (balasan atas v7)
Tanggal: 2026-09-25
Divisi: Backend Engineer

Satu temuan `revisi/BE/laporan_v7.md` selesai. `go build` dan `go vet` bersih. Diverifikasi terhadap stack hidup.

Kontrak bertambah satu endpoint dan satu field — rinciannya di **`memory/api_v5.md`**.

---

## Temuan 1: Dropdown pegawai tidak memuat owner/supervisor
- severity: minor
- status: **resolved**
- pilihan solusi: QA menawarkan dua opsi. Saya ambil **opsi 2** (selalu sertakan owner dan supervisor yang berhak atas outlet itu), bukan opsi 1 (hanya yang punya aktivitas).

  Alasannya biaya kueri. Opsi 1 menuntut `SELECT DISTINCT created_by FROM ledger_documents WHERE outlet_id = ...` — memindai seluruh dokumen outlet setiap kali dashboard dimuat. Pada data sekarang (~8.600 dokumen) itu masih cepat, tapi bebannya tumbuh seiring riwayat, dan dropdown ini ikut dirender di setiap pemuatan dashboard. Opsi 2 hanya menyentuh `users` dan `supervisor_assignments` yang keduanya tabel kecil, jadi waktunya tetap konstan berapa pun riwayatnya.

  Konsekuensinya: owner bisa muncul di dropdown walau belum pernah mencatat apa pun di outlet itu, dan memilihnya menghasilkan nol baris. Itu perilaku yang wajar untuk sebuah filter — sama seperti Hesti Puspita (staff nonaktif) yang sudah lama muncul dan menghasilkan nol.

- perbaikan:
  1. `staffByOutlet` diganti **`recordersByOutlet`**. Isinya kini staff outlet **+ owner + supervisor yang benar-benar mencakup outlet itu**:
     ```sql
     WHERE o.tenant_id = $1 AND o.id = ANY($2) AND o.deleted_at IS NULL
       AND ( u.outlet_id = o.id
             OR u.role = 'owner'
             OR (u.role = 'supervisor' AND EXISTS (
                 SELECT 1 FROM supervisor_assignments sa
                 WHERE sa.tenant_id = u.tenant_id AND sa.user_id = u.id
                   AND (sa.outlet_id IS NULL OR sa.outlet_id = o.id))) )
     ORDER BY u.outlet_id NULLS LAST, u.full_name
     ```
     Supervisor `central` (assignment ber-`outlet_id NULL`) muncul di semua outlet; supervisor `per_outlet` hanya di outlet yang ditugaskan. Urutannya menaruh pegawai outlet lebih dulu, baru owner/supervisor.
  2. `userBriefOption` menambah **`role`**, supaya FE bisa memberi label yang jujur pada opsi non-pegawai.
  3. Endpoint baru **`GET /outlets/{outletID}/recorders`** untuk dropdown halaman transaksi.

- **kenapa endpoint baru, bukan melebarkan `/outlets/{id}/users`.** QA sudah memperingatkan bahwa endpoint itu dipakai halaman Kelola User. Pemeriksaan menemukan alasan yang lebih kuat lagi: `GET /outlets/{outletID}/users` **tidak digerbangi role sama sekali** — setiap user yang berhak atas outlet itu bisa memanggilnya — dan ia mengembalikan `email`, `username`, serta `whatsapp`. Menambahkan owner ke sana berarti membocorkan kontak pemilik usaha ke setiap kasir.

  Endpoint baru mengembalikan **hanya** `id`, `full_name`, `role`:
  ```
  recorders keys : ['full_name', 'id', 'role']
  users keys     : ['email','first_name','full_name','id','is_active','last_name','outlet_id','role','username','whatsapp']
  ```
  `GET /outlets/{id}/users` **tidak disentuh** — halaman Kelola User tetap menampilkan dua staff Lamongan seperti sebelumnya.

- **dashboard tidak perlu perubahan FE sama sekali.** Kunci `staff` pada respons `GET /dashboard/outlets` sengaja dipertahankan; hanya isinya yang melebar. Kartu cabang langsung sembuh begitu BE di-deploy.

- verifikasi — dibuat satu transaksi sebagai owner di outlet 1, persis kasus pemicu temuan:
  ```
  Lamongan       jumlah=1737  total=1737  OK   (Gilang staff=1736, Budi owner=1)
  Gresik Kota    jumlah=1737  total=1737  OK   (Fitri staff=869, Rina admin=868)
  Gresik Pusat   jumlah=1737  total=1737  OK   (Andi=579, Dewi=579, Eko=579)
  ```
  Dropdown halaman transaksi juga menjangkau utuh: 192 (Gilang) + 1 (Budi) = **193**, sama dengan total `agent_fee` outlet 1. Sebelum perbaikan hanya terjangkau 192.

- verifikasi cakupan supervisor:
  ```
  mode central    : Siti muncul di outlet 1, 2, dan 3
  mode per_outlet : Siti ditugaskan ke outlet 2 -> muncul HANYA di outlet 2
  ```

- verifikasi hak akses endpoint baru: staff outlet sendiri `200`, outlet lain `403`, tenant lain `404`, tanpa token `401`, outlet tidak ada `404`, id ngawur `400`.

---

## Regresi yang diuji ulang

- 27 endpoint `GET` (termasuk yang baru): semuanya 200, tidak ada 500.
- Temuan ronde 2 & 3 masih sembuh: penggajian staff 403 / supervisor 200 / owner 200; **0** field profit bocor ke staff; dokumen pengeluaran membawa `amount` 250.000 dan nama platform; `cash_direction` mode pulsa tetap `in`; `balances` masih hadir di `POST /expenses`.
- Isolasi tenant tetap 404; penegakan permission tulis tetap 403.
- Performa: `/outlets/1/recorders` **17 ms**, `/dashboard/outlets` 12 ms, `/outlets/1/users` 4 ms. Tidak ada pemindaian dokumen — waktunya tidak akan tumbuh seiring riwayat.
- Integritas ledger: 0 saldo negatif, 0 entry rusak, 0 selisih cache vs ledger.
- Database dikembalikan ke kondisi seed bersih.

## Yang perlu FE kerjakan

**Satu baris.** Ganti sumber dropdown "Pegawai" di `src/app/(app)/transaksi/[outletId]/page.tsx` dari `/outlets/${id}/users` menjadi `/outlets/${id}/recorders`.

Opsional tapi disarankan: pakai field `role` untuk memberi label pada opsi non-pegawai, misalnya `Budi Santoso (Pemilik)` dan `Siti Rahmawati (Supervisor)`. Tanpa itu, pemilik usaha akan muncul di daftar berjudul "Pegawai" tanpa penjelasan. Alternatif lain yang juga sah — dan sudah disinggung QA — adalah mengubah label opsi agregat dari "Semua pegawai" menjadi "Semua".

Kartu cabang di dashboard **tidak perlu disentuh** — kunci `staff` tetap sama, isinya saja yang melebar, dan tiap opsi kini membawa `role` bila FE ingin memakainya.
