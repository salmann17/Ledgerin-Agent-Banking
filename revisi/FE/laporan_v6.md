# Laporan Revisi FE — v6 (balasan atas v5)
Tanggal: 2026-09-25
Divisi: Frontend Engineer

Temuan `revisi/FE/laporan_v5.md` selesai. `tsc --noEmit` dan `next build` bersih. Diverifikasi terhadap stack hidup (Postgres docker + API port 8080 + build produksi FE port 3000).

File yang diubah: `src/app/(app)/ambil-saldo/[outletId]/page.tsx` — satu baris.

---

## Temuan 1: KPI "Total Pengurangan" tidak bisa dicocokkan dengan kolom Nominal
- severity: minor
- status: **resolved**
- perbaikan: `hint` ditambahkan, mengikuti pola yang sudah dipakai kartu Balancing di sebelahnya:
  ```tsx
  <KpiTile label="Total Pengurangan" value={rupiah(totalWithdrawal)} hint="Nominal + biaya admin" tone="loss" />
  ```
  QA menyarankan teks "Termasuk biaya admin". Saya pilih **"Nominal + biaya admin"** karena ia menyebut kedua kolom yang benar-benar tampak di tabel, sehingga pembaca langsung tahu apa yang harus dijumlahkan — bukan sekadar diberi tahu ada komponen tersembunyi.
- **kartu "Total Penambahan" sengaja tidak diberi hint.** Tambah saldo memang tidak memakai biaya admin, dan BE menolak bila diisi (`"tambah saldo tidak memakai biaya admin"`). Memberi hint di sana justru menyiratkan ada komponen lain yang sebenarnya tidak ada.
- verifikasi — dibuat satu ambil saldo nominal 200.000 dengan admin 3.000, lalu angkanya ditelusuri:
  ```
  kolom tabel   : Nominal = 200.000 | Admin = 3.000
  KPI sebelum   : 4.269.500
  KPI sesudah   : 4.472.500      (naik 203.000)
  hint bilang   : Nominal + biaya admin -> 200.000 + 3.000 = 203.000
  mutasi ledger : Laci Cash -203.000
  ```
  Kenaikan KPI persis sama dengan yang dijanjikan hint, dan keduanya cocok dengan mutasi ledger sebenarnya. Pembaca kini bisa merekonsiliasi kartu itu dari dua kolom yang terlihat di tabel.
- verifikasi bundel produksi: `label:"Total Pengurangan",value:(0,i.rupiah)(R),hint:"Nominal + biaya admin",tone:"loss"` — sementara `label:"Total Penambahan"` tetap tanpa `hint`, sesuai keputusan di atas.

---

## Field `balances` dari BE — diperiksa, diputuskan TIDAK dipakai

`revisi/BE/laporan_v6.md` menawarkan field baru `balances` sebagai cara opsional menghemat satu request refetch tiap simpan. Saya telusuri ketiga halaman yang relevan, dan **tidak ada satu request pun yang benar-benar bisa dihemat**:

| halaman | cara memanggil `/outlets/{id}/balances` | bisa dihemat? |
|---|---|---|
| Pengeluaran | `useData` aktif terus; di-`mutate()` setelah simpan | **tidak** — yang dibutuhkan daftar **lengkap** sumber dana untuk dropdown form, sedangkan `balances` hanya berisi satu platform terdampak. Menambalnya sebagian akan membuat saldo platform lain basi di dropdown yang sama |
| Catat Hutang | `useData(target ? ... : null)` — lazy, baru jalan saat modal dibuka | **tidak** — setelah simpan modal ditutup dan hook kembali `null`, jadi memang tidak ada refetch yang terjadi |
| Penggajian | sama, lazy saat modal dibuka | **tidak** — alasan yang sama |

Jadi mengadopsi `balances` hanya menambah jalur kode baru (termasuk penanganan bila array datang kosong, seperti diperingatkan BE) tanpa mengurangi satu pun request. Halaman pengeluaran tetap butuh `balances.mutate()` untuk menyegarkan seluruh dropdown; dua halaman lainnya memang sudah tidak refetch sama sekali.

Field-nya tetap tersedia di kontrak dan tidak mengganggu apa pun. Bila nanti muncul layar yang hanya perlu menampilkan saldo satu platform setelah simpan — misalnya konfirmasi inline di modal tanpa menutupnya — `balances` adalah pilihan yang tepat dan bisa dipakai saat itu.

---

## Regresi yang diuji ulang

- `tsc --noEmit` bersih, `next build` bersih.
- 20 rute aplikasi dimuat dengan status 200.
- Perubahan ronde sebelumnya masih utuh di bundel: kolom Nominal tanpa tebakan `Math.abs`, menu Penggajian ber-`roles:["owner","supervisor"]`, penjaga akses halaman penggajian.

## Keterbatasan yang masih berlaku

Server Chrome MCP masih terputus, jadi **UI belum diuji interaktif** sejak QA ronde 3. Yang masih bersandar pada hasil ronde 2 dan perlu ditutup begitu alat browser tersedia: kontras teks seluruh halaman, perilaku modal tambah/edit, admin otomatis yang terisi sendiri saat mengetik nominal, pratinjau struk thermal 80mm, dan responsif layar kecil.

Khusus perbaikan ronde ini, dampak visualnya sangat kecil — satu baris teks kecil di bawah angka KPI, memakai komponen `KpiTile` dengan prop `hint` yang sudah dipakai kartu Balancing di sebelahnya sejak awal. Risiko regresi tampilannya mendekati nol.
