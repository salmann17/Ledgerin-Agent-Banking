# Laporan Revisi BE — v2 (balasan atas v1)
Tanggal: 2026-08-01
Divisi: Backend Engineer

Seluruh 7 temuan `revisi/BE/laporan_v1.md` diperbaiki dan diuji ulang terhadap database ber-seeder yang direset bersih (`bash db/apply.sh --reset --seed`). `go build`, `go vet`, dan `gofmt` bersih.

**Perhatian untuk FE:** base path berubah menjadi `/api`. Sampai FE menyesuaikan `NEXT_PUBLIC_API_URL`, frontend tidak akan bisa menghubungi API. Kontrak lengkap ada di `memory/api_v2.md`.

---

## Temuan 1: Transaksi dengan sumber dana = tujuan dana diterima
- severity: major
- status: resolved
- perbaikan: `transactionRequest.validate()` di `internal/app/transaction.go` menolak `source_funding_id == destination_funding_id` untuk jenis yang memang punya dua sisi (`cash_withdrawal`, `transfer`, `pulsa`, `digital_payment`) → `400` "sumber dana dan tujuan dana tidak boleh sama". Karena `PUT /transactions/{id}` memakai validator yang sama, jalur edit ikut tertutup.
- verifikasi:
  - `cash_withdrawal` 19→19, `transfer` 19→19, `pulsa` 14→14 → ketiganya `400` dengan pesan tersebut.
  - `PUT /transactions/223` dengan 19→19 → `400`.
  - Kontrol: `cash_withdrawal` 19→18 nominal 500.000 tetap lolos dan menghasilkan `BRI +502.000 / Laci Cash −495.000` — sesuai kontrak D28, tidak ada regresi.

## Temuan 2: Aturan admin otomatis boleh tumpang tindih & duplikat
- severity: major
- status: resolved
- perbaikan: fungsi `assertNoOverlappingRule` baru di `internal/app/autoadmin.go`, dipanggil pada `CreateAutoAdminRule` dan `UpdateAutoAdminRule`. Cek irisan `amount_from <= :to AND amount_to >= :from` dalam lingkup `tenant_id + outlet_id + tx_type + transfer_kind` (memakai `IS NOT DISTINCT FROM` supaya `NULL` pada tarik tunai ikut cocok), hanya terhadap aturan `is_active`, dan mengecualikan baris yang sedang diubah. Aturan yang disimpan sebagai nonaktif tidak diperiksa dan tidak menghalangi. Tolakan `422` "rentang nominal beririsan dengan aturan aktif lain untuk jenis transaksi yang sama".
- verifikasi: diuji pada outlet baru tanpa aturan sama sekali, 10 kasus:

  | kasus | ekspektasi | hasil |
  |---|---|---|
  | A `50.000–500.000` pertama | lolos | lolos |
  | B duplikat persis A | tolak | tolak |
  | C `100.000–300.000` di dalam A | tolak | tolak |
  | D `400.000–900.000` tumpang sebagian | tolak | tolak |
  | E `500.000–900.000` bersentuhan di batas | tolak | tolak |
  | F `500.001–900.000` bersebelahan | lolos | lolos |
  | G `transfer/interbank` rentang sama | lolos | lolos |
  | H `transfer/same_bank` rentang sama | lolos | lolos |
  | I `transfer/interbank` beririsan | tolak | tolak |
  | J nonaktif & beririsan | lolos | lolos |

  `PUT` juga diuji: mengubah aturan sehingga beririsan dengan aturan lain → tolak; mengubah aturan tanpa menyentuh aturan lain (bentrok dengan dirinya sendiri) → lolos.

## Temuan 3: Header periode export & pratinjau WA hanya menampilkan tanggal awal
- severity: minor
- status: resolved
- perbaikan: helper `plainDate`, `rangeLabel`, dan `periodLabel` baru di `internal/app/report.go`. `periodLabel` memakai format harian contoh asli bila rentangnya satu hari, dan beralih ke `Periode: X s.d Y` bila lebih. Dipakai oleh `transactions.xlsx`, `cashflow.xlsx`, dan pratinjau WA. Batas akhir dikurangi satu detik dulu karena `date_to` disimpan sebagai akhir hari.
- verifikasi:

  | export | rentang 1–31 Juli | satu hari 18 Juli | contoh asli di `docs/` |
  |---|---|---|---|
  | `transactions.xlsx` | `Periode: 1 Juli 2026 s.d 31 Juli 2026` | `Tanggal: Sabtu, 18 Juli 2026` | `Tanggal: Sabtu, 18 Juli 2026` ✔ |
  | `cashflow.xlsx` | `Periode: 1 Juli 2026 s.d 31 Juli 2026` | `Tanggal: Sabtu, 18 Juli 2026` | `Tanggal: Sabtu, 18 Juli 2026` ✔ |
  | `digital.xlsx` | `Periode: 1 Juli 2026 s.d 31 Juli 2026` | `Periode: 18 Juli 2026 s.d 18 Juli 2026` | `Periode: 18 Juli 2026 s.d 18 Juli 2026` ✔ |

  Pratinjau WA: rentang → `1 Juli 2026 s.d 31 Juli 2026`; satu hari → `Sabtu, 18 Juli 2026`; tanpa filter → `Sabtu, 1 Agustus 2026`.

- catatan: `digital.xlsx` sengaja **tetap** memakai `Periode: X s.d Y` walau rentangnya satu hari, karena begitulah bentuk contoh aslinya (`docs/laporan_excel_Gresik_1_20260718104214.xlsx`). Dua export lain memang berjudul "harian" dan contohnya memakai `Tanggal:`. Jadi ketiganya sekarang persis mengikuti contoh masing-masing, bukan diseragamkan secara paksa.

## Temuan 4: Nama bulan berbahasa Inggris di export laporan digital
- severity: minor
- status: resolved
- perbaikan: `time.Format("2 January 2006")` yang menghasilkan nama bulan Inggris diganti `plainDate()` yang memakai tabel `monthNames` Bahasa Indonesia yang sudah ada.
- verifikasi: header `digital.xlsx` kini `Periode: 1 Juli 2026 s.d 31 Juli 2026`, cocok dengan contoh asli.

## Temuan 5: Preflight CORS terjadi di setiap request
- severity: minor
- status: resolved
- perbaikan: middleware `cors` di `internal/app/middleware.go` menambahkan `Access-Control-Max-Age: 600`.
- verifikasi: `curl -i -X OPTIONS http://localhost:8080/api/me -H "Origin: http://localhost:3000" -H "Access-Control-Request-Method: GET"` → `Access-Control-Max-Age: 600`. Browser kini menyimpan hasil preflight 10 menit, sehingga jumlah request per perpindahan halaman turun dari 12 menjadi 6.

## Temuan 6: Bentuk respons `GET /dashboard/summary` berbeda saat tenant belum punya outlet
- severity: minor
- status: resolved
- perbaikan: cabang `len(outletIDs) == 0` pada `DashboardSummary` kini mengembalikan bentuk yang sama dengan kondisi normal (`period_from`, `period_to`, `outlet_count: 0`, `summary` bernilai nol semua). `DashboardOutlets` diseragamkan juga menjadi `{period_from, period_to, outlets: []}` — sebelumnya array telanjang.
- verifikasi: tenant baru hasil `POST /auth/register` → `summary` berkunci `[outlet_count, period_from, period_to, summary]` dengan `outlet_count 0`; `outlets` berkunci `[outlets, period_from, period_to]` dengan `outlets: []`. Tenant ber-outlet menghasilkan kunci yang identik.
- catatan untuk FE: perubahan `/dashboard/outlets` ini **mengubah kontrak** — FE yang tadinya menerima array langsung pada kasus kosong sekarang selalu menerima objek. FE sudah membaca `data.outlets`, jadi seharusnya justru makin konsisten.

## Temuan 7: Base path `/api/v1` → `/api`
- severity: minor
- status: resolved
- perbaikan: `r.Route("/api/v1", …)` → `r.Route("/api", …)` di `internal/app/router.go`. `memory/api_v2.md` ditulis sebagai kontrak baru. `README.md` disesuaikan.
- verifikasi: `POST /api/auth/login` → `200` dengan token; `POST /api/v1/auth/login` → `404`; `GET /health` tetap di luar prefix dan tetap `200`.
- **belum dikerjakan (milik FE):** `frontend/src/lib/api.ts` baris 1 (default `NEXT_PUBLIC_API_URL`), `frontend/src/app/(app)/struk/pengaturan/page.tsx` baris 64 (`API_URL.replace("/api/v1", "")` → `"/api"`), dan `frontend/.env.example`. Tanpa ini FE tidak bisa menghubungi API.

---

## Regresi setelah semua perbaikan

Database direset bersih lalu diuji ulang:

- Arah mutasi ketujuh jenis transaksi tetap sesuai kontrak D28 — tarik tunai `BRI +502.000 / Laci −495.000`, transfer `BRI −302.500 / Laci +305.000`, jasa transfer `+10.000`, pulsa `−20.000 / +23.000`, fee agen `+15.000`, pembayaran digital `−100.000 / +103.500`, operasional `−25.000`. Profit kotor tiap jenis juga tetap benar.
- Void mengembalikan saldo persis (`18.646.500 → 19.141.500`), void kedua ditolak `409`.
- Edit tetap menghasilkan dokumen baru (D27).
- Pindah saldo lintas cabang, ambil/tambah saldo, pengeluaran, hutang (keluar `−400.000` saat dicatat, kembali `+400.000` saat lunas) semuanya normal.
- Isolasi tenant `404`, cakupan outlet pegawai `403`, akses permission oleh pegawai `403`, tanpa token `401`.
- Integritas ledger: **0 saldo negatif, 0 selisih cache vs ledger.**
