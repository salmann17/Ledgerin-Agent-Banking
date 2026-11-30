# Progress v25 — QA ronde 8
Tanggal: 2026-09-25

## Yang dikerjakan

Sapuan QA menyeluruh setelah revisi BE v10 dan FE v9.

| Area | Hasil |
|---|---|
| Verifikasi perbaikan ronde 7 (BE: penggerbangan; FE: cache SWR) | lolos |
| F1 Auth, F2 Dashboard | lolos |
| F3/F4 alur uang 7 jenis, edit, hapus, pindah saldo | lolos |
| F5–F14, F19 fitur (saldo, gaji, hutang, struk, aturan admin) | lolos |
| F15/F16 hak akses, isolasi tenant, batas outlet | lolos |
| F17 export 3 laporan × 2 rentang | header lolos, **isi ada temuan** |
| F18 pratinjau WhatsApp | lolos (izin 403 untuk staff) |
| Mode supervisor `central` ⇄ `per_outlet` | lolos |
| Onboarding tenant baru + outlet tanpa sumber dana | lolos |
| 31 endpoint GET, input ngawur, SQL injection, paginasi | lolos |
| Performa & N+1 | lolos (0,013–0,034 dtk, datar) |
| Integritas ledger (5 invarian) | lolos |
| 27 rute FE + bundel produksi | lolos |
| **Nominal transaksi pulsa/digital/jasa transfer** | **3 temuan major** |

## Temuan

Ditulis ke `revisi/BE/laporan_v11.md` (2 temuan) dan `revisi/FE/laporan_v10.md` (1 temuan).

Akar tunggalnya: `transactions.amount` bernilai 0 untuk `pulsa`, `digital_payment`, `transfer_service`, tetapi tiga pemakai tetap membacanya sebagai nominal.

1. **BE** — omset kehilangan Rp 116.620.000 (10,3%) karena throughput pulsa & digital tidak dihitung.
2. **BE** — export Excel menampilkan harga modal sebagai nominal, lewat fallback `documentAmount()` yang menebak dari `entries` (fallback yang sama juga rapuh untuk dokumen dibatalkan).
3. **FE** — kolom Nominal tabel Transaksi menampilkan Rp 0; 16 dari 50 baris di halaman pertama.

Saran ke BE: tetapkan nominal terhitung satu kali di server supaya omset, tabel, dan export memakai angka yang sama — satu perbaikan menutup ketiganya tanpa rumus yang digandakan.

## Keputusan yang diambil

- **Outlet baru tanpa sumber dana = sesuai desain**, bukan temuan. Pendaftaran mengarahkan ke halaman Sumber Dana, dan 10 endpoint pada outlet kosong semuanya 200.
- **Pergantian mode supervisor menghapus seluruh penugasan lama = sesuai desain**, bukan temuan. Penugasan lama tidak valid di mode baru.
- **`operational` tetap dikecualikan dari omset** — sudah benar sejak ronde 3, jangan diubah saat memperbaiki temuan 1.
- **`agent_fee` tetap masuk omset** — uangnya memang berpindah ke laci; dicatat sebagai penguat argumen, bukan permintaan perubahan.

## Koreksi terhadap pengujian sendiri

Sapuan pertama sempat melaporkan 8 endpoint gagal dan 2 pelanggaran integritas ledger. Semuanya salah dari sisi penguji: path endpoint dikarang sendiri alih-alih dibaca dari `router.go`, dan invarian `sum(delta) = 0` tidak berlaku karena `ledger_entries` hanya mencatat mutasi sumber dana — selisihnya memang profit. Uji ulang dengan path dan invarian yang benar: bersih.

Uji mode supervisor juga sempat memberi hasil palsu karena mengirim field `mode`, padahal kontraknya `supervisor_mode`; seluruh pergantian mode gagal 400 tanpa terdeteksi. Setelah diperbaiki, barulah penyempitan cakupan `per_outlet` benar-benar terbukti.

## Berikutnya

`/be` → `/fe` → `/qa`.

`passed` tetap ditahan sampai daftar verifikasi browser di `revisi/FE/laporan_v10.md` ditutup manusia, terlepas dari hasil ronde berikutnya.
