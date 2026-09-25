# Progress (v15)

## 2026-09-23 — Revisi BE (balasan atas QA ronde 3)

Menangani satu temuan minor `revisi/BE/laporan_v5.md`: endpoint yang memotong saldo tidak mengembalikan saldo terbaru, padahal `plan_v2.md` §7 memakai kata "wajib". File yang berubah: `internal/app/transaction.go` (helper baru), `expense.go`, `debt.go`, `payroll.go`.

**Percobaan pertama salah, dan alasannya layak dicatat.** Awalnya saya kembalikan `entries[]` supaya seragam dengan `POST /transactions` yang sudah memakai bentuk itu. Saat menguji transisi penggajian `paid → pending`, baru ketahuan bahwa `ledger.Void` menulis mutasi pembalik ke **dokumen yang sama**, bukan membuat dokumen baru. Akibatnya `entries` dokumen tersebut berisi mutasi asli dan pembaliknya sekaligus, dan FE harus menebak mana yang terbaru dengan mengandalkan urutan id. Aturan tersirat semacam itu gampang dilanggar dan efeknya saldo salah tampil — persis kelas masalah yang sedang kita berantas.

Diganti ke field **`balances`**: saldo berjalan platform terdampak, diambil langsung dari `funding_source_balances`. Bentuknya sama untuk semua kasus — buat, ubah, bayar, batalkan — dan tidak ada urutan yang perlu ditafsirkan. Ini juga persis kata-kata §7: "saldo terbaru platform terdampak".

`POST /transactions` sengaja tidak diubah. Ia sudah mengembalikan baris dokumen utuh dengan `entries[]` yang dipakai FE untuk kolom saldo awal → saldo akhir, dan dokumen yang baru dibuat tidak pernah punya mutasi pembalik sehingga tidak ambigu.

`total_salary` kini ikut di `POST` dan `PUT /payrolls` serta `PATCH .../status`.

**Keputusan penanganan galat.** `fundingSnapshots` mengembalikan array kosong bila query saldonya gagal, bukan menggagalkan respons dengan `500`. Penulisan sudah ter-commit pada titik itu; membalas error akan membuat FE menampilkan kegagalan dan pengguna berpotensi menyimpan ulang — pengeluaran atau hutang tercatat dua kali. Kehilangan satu field kenyamanan jauh lebih murah daripada uang tercatat ganda.

**Verifikasi.** Nilai `balances` dicocokkan dengan saldo aktual dari `GET /outlets/1/funding-sources` setelah tiap operasi — keenam kasus cocok persis, termasuk pembatalan penggajian yang memulihkan saldo ke 19.372.500. `total_salary` tepat di kedua uji (3.300.000 dan 3.750.000).

**Regresi.** 26 endpoint GET semuanya 200. Kelima temuan ronde 2 masih sembuh: penggajian staff 403 / supervisor 200 / owner 200, nol field profit bocor ke staff, dokumen pengeluaran membawa nominal dan nama platform, `cash_direction` mode pulsa tetap `in`. Isolasi tenant tetap 404, permission tulis tetap 403. Integritas ledger bersih. Database dikembalikan ke kondisi seed bersih.
