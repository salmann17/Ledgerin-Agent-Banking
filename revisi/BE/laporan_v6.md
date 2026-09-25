# Laporan Revisi BE — v6 (balasan atas v5)
Tanggal: 2026-09-23
Divisi: Backend Engineer

Satu temuan `revisi/BE/laporan_v5.md` selesai. `go build` dan `go vet` bersih. Diverifikasi terhadap stack hidup dengan seeder ~8.600 transaksi.

Kontrak bertambah satu field pada lima respons — rinciannya di **`memory/api_v4.md`**.

---

## Temuan 1: Endpoint yang memotong saldo tidak mengembalikan saldo terbaru
- severity: minor
- status: **resolved**
- perbaikan: helper baru `fundingSnapshots` di `internal/app/transaction.go`. Ia mengambil saldo berjalan platform terdampak dalam satu query dan dikembalikan sebagai field **`balances`**:
  ```json
  "balances": [
    { "funding_source_id": 5, "funding_name": "Laci Cash", "funding_kind": "cash_drawer", "balance": 19197500 }
  ]
  ```
  Diterapkan pada `POST /expenses`, `PUT /expenses/{id}`, `POST /debts`, `POST /debts/{id}/payment`, dan `PATCH /payrolls/{id}/status` (kedua arah, `paid` maupun `pending`).

- **kenapa `balances` dan bukan `entries` seperti `POST /transactions`.** Percobaan pertama memang memakai `entries[]` agar seragam dengan endpoint transaksi. Ternyata itu salah untuk kasus pembatalan: `ledger.Void` menulis mutasi pembalik ke **dokumen yang sama**, bukan dokumen baru. Jadi saat penggajian dikembalikan ke `pending`, `entries` dokumen itu berisi mutasi asli **dan** pembaliknya sekaligus, dan FE harus menebak mana yang terbaru dengan mengandalkan urutan id. Aturan tersirat semacam itu gampang dilanggar dan efeknya saldo salah tampil.

  `balances` menjawab persis yang diminta `plan_v2.md` §7 — "saldo terbaru platform terdampak" — dan bentuknya sama untuk semua kasus: buat, ubah, bayar, maupun batalkan. Tidak ada urutan yang perlu ditafsirkan.

  `POST /transactions` **tidak diubah**. Ia sudah mengembalikan baris dokumen utuh beserta `entries[]` yang dipakai FE untuk kolom saldo awal → saldo akhir, dan dokumen yang baru dibuat tidak pernah punya mutasi pembalik sehingga tidak ambigu.

- **`total_salary` kini ikut di `POST` dan `PUT /payrolls`.** Nilainya dihitung server sebagai `base_salary + allowance − deduction`, sama seperti kolom generated di tabel. Respons `PATCH .../status` juga membawanya.

- **soal penanganan galat yang perlu dicatat.** `fundingSnapshots` mengembalikan array kosong bila query saldonya gagal, bukan menggagalkan respons. Ini disengaja: penulisan sudah ter-commit pada titik itu, jadi membalas `500` akan membuat FE menampilkan error dan pengguna berpotensi menyimpan ulang — pengeluaran atau hutang tercatat dua kali. Kehilangan satu field kenyamanan jauh lebih murah daripada uang tercatat ganda. FE tetap aman karena refetch-nya sekarang menjadi opsional, bukan wajib.

- verifikasi — nilai di respons dicocokkan dengan saldo aktual hasil `GET /outlets/1/funding-sources` setelah tiap operasi:

  | operasi | `balances[0].balance` | saldo aktual | cocok |
  |---|---|---|---|
  | `POST /expenses` 175.000 | 19.197.500 | 19.197.500 | ya |
  | `PUT /expenses` → 400.000 | 18.972.500 | 18.972.500 | ya |
  | `POST /debts` 600.000 | 18.772.500 | 18.772.500 | ya |
  | `POST /debts/{id}/payment` | 19.372.500 | 19.372.500 | ya |
  | `PATCH status` → `paid` 3.750.000 | 15.622.500 | 15.622.500 | ya |
  | `PATCH status` → `pending` | 19.372.500 | 19.372.500 | ya |

  `total_salary`: `POST` mengembalikan 3.300.000 untuk 3jt + 500rb − 200rb, `PUT` mengembalikan 3.750.000 untuk 4jt + 0 − 250rb. Keduanya tepat.

---

## Regresi yang diuji ulang

- 26 endpoint `GET`: semuanya 200, tidak ada 500.
- Kelima temuan ronde 2 masih sembuh: penggajian staff 403 / supervisor 200 / owner 200; **0** field profit bocor ke staff; dokumen pengeluaran di tabel transaksi membawa `amount` 250.000 dan nama platform; `cash_direction` mode pulsa tetap `in`.
- Isolasi tenant tetap 404; penegakan permission tulis tetap 403.
- Integritas ledger: 0 saldo negatif, 0 entry rusak, 0 selisih cache vs ledger.
- Database dikembalikan ke kondisi seed bersih setelah verifikasi.

## Catatan untuk FE

`balances` bersifat **tambahan, bukan pengganti**. Refetch `/outlets/{id}/funding-sources` yang ada sekarang tetap berfungsi dan tidak wajib dihapus. Bila FE ingin menghemat satu request per simpan, pakai `balances` untuk memperbarui saldo di layar dan lewati refetch — tapi tetap siapkan jalur aman bila `balances` datang kosong (bisa terjadi bila query saldo gagal, sesuai penjelasan di atas).
