# SDLC State (v3)

current_phase: db
mode: manual

| fase | status  | catatan |
|------|---------|---------|
| pm   | done    | acuan final: `plan_v2.md` + `decisions_v2.md`. Semua asumsi tertutup, tidak ada pertanyaan terbuka |
| db   | pending | acuan: plan_v2 §5 (25 tabel + aturan index/constraint) & decisions_v2 D1, D2, D5, D6, D8, D9, D13, D15, D16, D17 |
| be   | pending | |
| fe   | pending | |
| qa   | pending | |

## Revisi terbuka
(none)

## Catatan penting untuk fase berikutnya
- `plan_v1.md` & `decisions_v1.md` **sudah usang** — jangan dipakai. Pengeluaran, pelunasan hutang, dan penggajian yang dibayar kini memotong/menambah saldo platform.
- Muara tunggal "pengeluaran" adalah tabel `expenses` (D16). Jangan menjumlahkan `debts` atau `payrolls` langsung ke total pengeluaran.
