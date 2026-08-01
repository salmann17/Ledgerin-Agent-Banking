# Laporan Revisi BE — v1
Tanggal: 2026-08-01
Penguji: QA

Lingkungan uji: PostgreSQL 16 (docker `ledgerin-db`, port 55432, seeder penuh) · API `go run ./cmd/api` port 8080 · FE Next.js port 3000. Login uji: `budi@agenjaya.id` (owner), `eko@agenjaya.id` (staff, Gresik Pusat), `siti@agenjaya.id` (supervisor), `hartono@berkahdigital.id` (owner tenant lain).

Catatan: F1–F19 seluruhnya diuji. Rumus agregat, arah mutasi 7 jenis transaksi, void, edit (D27), pindah saldo, ambil/tambah saldo, pengeluaran, penggajian, hutang, isolasi tenant, dan penegakan permission **semuanya lolos** dan dicocokkan silang dengan query SQL langsung. Temuan di bawah adalah sisa celah yang ditemukan.

---

## Temuan 1: Transaksi dengan sumber dana = tujuan dana diterima, nominalnya jadi fiktif
- severity: major
- status: open
- langkah reproduksi:
  1. `POST /api/v1/transactions` sebagai owner dengan body:
     `{"outlet_id":3,"tx_type":"cash_withdrawal","source_funding_id":19,"destination_funding_id":19,"amount":250000,"admin_in":3000}`
  2. Lihat respons dan baris yang muncul di `GET /outlets/3/transactions`.
- ekspektasi: ditolak `400` dengan pesan seperti `platform asal dan tujuan tidak boleh sama` — persis seperti yang sudah dilakukan `POST /balance-transfers` untuk kasus yang sama.
- aktual: `201 Created`. Dokumen `TRX-000132` tersimpan dengan `amount = 250.000`, tetapi mutasi yang benar-benar terjadi hanya `Laci Cash +3.000` (delta kedua sisi saling menghapus di `ledger.writeEntries`).
- dampak: tabel transaksi, statistik harian, omset, dan blok STATISTIK di `laporan_transaksi.xlsx` menampilkan tarik tunai Rp 250.000 yang tidak pernah terjadi. Ini persis jenis selisih antara buku dan kas fisik yang jadi alasan produk ini ada.
- bukti: `POST /transactions` → `{"id":245,"doc_no":"TRX-000132","amount":250000,"entries":[{"funding_name":"Laci Cash","delta":3000}]}`. Bandingkan: `POST /balance-transfers` dengan `from_funding_id = to_funding_id` → `400 platform asal dan tujuan tidak boleh sama`.
- saran: validasi `source_funding_id != destination_funding_id` di `transaction.go` untuk semua jenis yang punya dua sisi (`cash_withdrawal`, `transfer`, `pulsa`, `digital_payment`).

## Temuan 2: Aturan admin otomatis boleh tumpang tindih & duplikat, hasilnya tidak deterministik
- severity: major
- status: open
- langkah reproduksi:
  1. `PATCH /outlets/3/auto-admin` → `{"enabled":true}`.
  2. `POST /auto-admin-rules` → `{"outlet_id":3,"tx_type":"cash_withdrawal","amount_from":50000,"amount_to":500000,"admin_amount":5000,"admin_type":"out","is_active":true}`.
  3. Kirim body yang **sama persis** sekali lagi.
  4. Kirim lagi dengan rentang yang beririsan: `{"amount_from":100000,"amount_to":300000,"admin_amount":7000,"admin_type":"out"}`.
  5. `GET /outlets/3/auto-admin-rules`.
- ekspektasi: langkah 3 ditolak `409` (duplikat) dan langkah 4 ditolak `422` (rentang beririsan dengan aturan aktif lain untuk `tx_type` + `transfer_kind` yang sama).
- aktual: ketiganya `201 Created`. Daftar berisi tiga aturan aktif yang saling menutupi rentang 100.000–300.000.
- dampak: FE mengisi admin dengan `rules.find(...)` (`TransactionForm.tsx:72`), jadi nominal admin yang terisi bergantung pada urutan baris yang dikembalikan BE. Transaksi Rp 200.000 bisa terisi 5.000 hari ini dan 7.000 besok. Kriteria dokumentasi "admin terisi otomatis sesuai range nominal & aturan aktif toko tsb" mensyaratkan satu jawaban pasti.
- bukti: `GET /outlets/3/auto-admin-rules` mengembalikan `id 11 (50000–500000, 5000)`, `id 12 (50000–500000, 5000)`, `id 14 (100000–300000, 7000)` — semuanya `is_active: true`.
- saran: tolak simpan bila rentang beririsan dengan aturan aktif lain pada kombinasi `outlet_id + tx_type + transfer_kind` yang sama (berlaku juga saat `PUT`).

## Temuan 3: Header periode pada export & pratinjau WA hanya menampilkan tanggal awal
- severity: minor
- status: open
- langkah reproduksi:
  1. `GET /outlets/3/reports/transactions.xlsx?date_from=2026-07-01&date_to=2026-07-31`
  2. `GET /outlets/3/reports/cashflow.xlsx?date_from=2026-07-01&date_to=2026-07-31`
  3. `GET /outlets/3/reports/whatsapp?date_from=2026-07-01&date_to=2026-07-31`
- ekspektasi: bila `date_from != date_to`, header menyebut rentangnya — mis. `Tanggal: 1 Juli 2026 s.d 31 Juli 2026`. Saat rentangnya satu hari, format lama (`Tanggal: Sabtu, 18 Juli 2026`) tetap dipakai sesuai contoh asli.
- aktual: ketiganya menulis `Tanggal: Rabu, 1 Juli 2026` padahal angka di bawahnya menghitung 31 hari. Penerima laporan WA akan mengira itu angka satu hari.
- bukti: `sharedStrings.xml` dari `transactions.xlsx` → `LAPORAN TRANSAKSI HARIAN | Tanggal: Rabu, 1 Juli 2026 | GRESIK PUSAT | STATISTIK TRANSAKSI | Total Transaksi | ...` (nilainya total sebulan). Pratinjau WA memberi baris `Rabu, 1 Juli 2026` dengan `Total transaksi : 31`.
- catatan: `laporan_excel` (digital) sudah benar — ia menulis `Periode: ... s.d ...`. Perbedaan perlakuan antar-export inilah yang mestinya disamakan.

## Temuan 4: Nama bulan berbahasa Inggris di export laporan digital
- severity: minor
- status: open
- langkah reproduksi: `GET /outlets/3/reports/digital.xlsx?date_from=2026-07-01&date_to=2026-07-31`, buka baris kedua.
- ekspektasi: `Periode: 1 Juli 2026 s.d 31 Juli 2026` — sesuai contoh asli `docs/laporan_excel_Gresik_1_20260718104214.xlsx` yang berbunyi `Periode: 18 Juli 2026 s.d 18 Juli 2026`, dan konsisten dengan dua export lain yang sudah memakai nama hari/bulan Indonesia.
- aktual: `Periode: 1 July 2026 s.d 31 July 2026`.
- bukti: perbandingan langsung `sharedStrings.xml` file hasil vs file contoh di `docs/`.

## Temuan 5: Preflight CORS terjadi di setiap request karena tidak ada `Access-Control-Max-Age`
- severity: minor
- status: open
- langkah reproduksi: buka `http://localhost:3000/transaksi/3`, pantau panel network yang menuju `:8080`.
- ekspektasi: preflight `OPTIONS` di-cache browser (mis. `Access-Control-Max-Age: 600`), sehingga request berikutnya ke endpoint yang sama langsung `GET`.
- aktual: 6 `GET` selalu disertai 6 `OPTIONS` — jumlah round trip ke API dua kali lipat pada setiap perpindahan halaman.
- bukti: `curl -i -X OPTIONS http://localhost:8080/api/v1/me -H "Origin: http://localhost:3000" -H "Access-Control-Request-Method: GET"` → hanya `Access-Control-Allow-Origin/Methods/Headers`, tidak ada `Access-Control-Max-Age`. Panel network: 12 request untuk 6 endpoint.
- catatan: tidak ada N+1 di endpoint mana pun. Daftar transaksi sudah menyertakan `entries` dalam satu respons, dan agregat dashboard memang satu query ber-`GROUP BY`. Ini murni soal overhead preflight.

## Temuan 6: Bentuk respons `GET /dashboard/summary` berbeda saat tenant belum punya outlet
- severity: minor
- status: open
- langkah reproduksi:
  1. `POST /auth/register` untuk tenant baru.
  2. `GET /dashboard/summary` dengan token tenant tersebut.
- ekspektasi: bentuk yang sama seperti kondisi normal — `{"period_from":…,"period_to":…,"outlet_count":0,"summary":{…nol…}}`.
- aktual: mengembalikan objek metrik telanjang `{"outlet_id":0,"outlet_name":"","total_transaction":0,…}` tanpa pembungkus `summary`/`outlet_count`/`period_*`.
- dampak: FE membaca `data.summary`, yang menjadi `undefined`, sehingga seluruh blok KPI hilang tanpa penjelasan (lihat Temuan 2 laporan FE v1). Kontrak `api_v1.md` juga jadi tidak akurat.
- bukti: `dashboard.go:137` — `httpx.Data(w, http.StatusOK, outletMetrics{})` pada cabang `len(outletIDs) == 0`.

---

## Permintaan user (bukan cacat, dikerjakan bersama revisi ini)

## Temuan 7: Ubah base path API dari `/api/v1` menjadi `/api`
- severity: minor
- status: open
- permintaan user: "beritau BE agar base apinya pakai /api saja ya gaperlu /api/v1" — diminta dikerjakan setelah QA.
- yang perlu diubah:
  - `backend/internal/app/router.go:34` — `r.Route("/api/v1", …)` → `r.Route("/api", …)`.
  - `backend/.env.example` dan README bila menyebut base path.
  - `memory/api_v1.md` — perbarui seluruh contoh path.
  - FE: `NEXT_PUBLIC_API_URL` default di `frontend/src/lib/api.ts` dan perintah build di README → `http://localhost:8080/api`.
