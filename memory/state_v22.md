# SDLC State (v22)

current_phase: revisi BE → FE (dipicu laporan user)
mode: manual

| fase | status | catatan |
|------|--------|---------|
| pm   | done | acuan: `plan_v2.md` |
| db   | done | acuan: `memory/schema_v2.md` |
| be   | **revisi** | 1 temuan **major** → `revisi/BE/laporan_v9.md`. **Langkah berikutnya.** |
| fe   | **revisi** | 1 temuan **major** → `revisi/FE/laporan_v8.md` (masih terbuka dari ronde 6) |
| qa   | ronde 7 selesai | status `passed` tetap **dicabut** |

## Urutan eksekusi
1. `/be` — perbaiki perambatan penggerbangan field turunan
2. `/fe` — perbaiki cache SWR yang tidak dibersihkan saat ganti akun
3. `/qa` — uji ulang seluruh F1–F19

## Revisi terbuka

**BE** (`revisi/BE/laporan_v9.md`) — **major**
Field `profit` dan `net_profit` dinolkan walau izinnya sudah dicentang, karena aturan perambatan yang QA minta di ronde 3. Pemilik mencentang "Lihat profit", kartunya muncul, tapi isinya Rp 0.

Aturan itu **salah** dan harus dihapus. Dua alasannya, keduanya sudah dibuktikan:
- Perlindungannya tidak bekerja: `profit = net_profit + expense` dan `bank_ops = gross − profit` bisa dihitung dari angka yang tetap ditampilkan.
- Katalog izin memperlakukan tiap angka sebagai centang mandiri. Sistem tidak boleh menambah aturan yang tidak diminta pemilik.

Perbaikan: gerbangi tiap field hanya dengan kuncinya sendiri, hapus ketergantungan silang ke `bank_ops_fee` dan `expense`.

**FE** (`revisi/FE/laporan_v8.md`) — **major**
Cache SWR tidak dibersihkan saat ganti akun; data pengguna sebelumnya terbawa ke layar berikutnya, termasuk lintas pemilik usaha. Perbaikan: bersihkan cache di `login()`, `register()`, `logout()`, plus muat ulang penuh saat logout sebagai jaring pengaman.

## Yang BUKAN bug — penting untuk diingat

User melaporkan bahwa mencentang "lihat profit" sebagai **hartono** tidak membuat profit terlihat di akun **eko**. Itu **perilaku yang benar**:

| Usaha | Pemilik | Pegawai |
|---|---|---|
| Agen Jaya Makmur | budi | **eko**, dewi, andi |
| Berkah Digital | **hartono** | joko |

Hartono mengatur izin **joko**, bukan eko. Izin eko dikendalikan budi. Dibuktikan berurutan: hartono mencentang → joko `True`, eko tetap `False`; budi mencentang → eko `True`.

Isolasi antar tenant bekerja persis seperti seharusnya.

## Yang terbukti bersih di ronde 7
- 27 endpoint GET semuanya 200, tidak ada 500
- Isolasi tenant: semua 404; `PUT /permissions` hanya menyentuh tenant pemanggil
- Batas antar-outlet 4 role; penggajian staff 403 / supervisor 200 / owner 200
- Alur uang F3/F4: 15 pemeriksaan lulus
- Integritas ledger: 0 saldo negatif, 0 entry rusak, 0 selisih cache vs ledger

## Pelajaran yang perlu dijaga

**Aturan keamanan yang tidak benar-benar melindungi justru merusak.** Perambatan penggerbangan di ronde 3 diminta QA dengan niat mencegah nilai dihitung mundur. Ternyata jalur hitungnya tetap terbuka lewat `net_profit + expense`, sementara akibatnya pemilik yang mencentang sebuah izin melihat Rp 0.

Sebelum menambahkan aturan pembatasan, **buktikan dulu bahwa aturan itu benar-benar menutup jalur yang dimaksud.** Kalau tidak, yang tersisa hanya kerusakan tampilan.

## PENTING — keterbatasan yang terus berdampak

Server Chrome MCP terputus sejak ronde 3. **Dua ronde terakhir, temuan datang dari user, bukan QA** — dan keduanya di area yang hanya terlihat lewat browser: perilaku antar sesi, dan angka yang tampil di kartu setelah izin diubah.

Yang masih belum terverifikasi ulang sejak ronde 2: kontras teks, perilaku modal, admin otomatis yang mengisi sendiri, pratinjau struk thermal, responsif layar kecil, dan perilaku ganti akun.

**Verifikasi browser wajib sebelum produk dinyatakan siap lagi.**

## Cara menjalankan

Git Bash:
```
docker compose up -d
bash db/apply.sh --reset --seed
```

CMD (jendela terpisah, biarkan terbuka):
```
cd C:\github\ledgerin-agent-banking\backend
set PORT=8080
set DATABASE_URL=postgres://postgres:postgres@127.0.0.1:55432/ledgerin?sslmode=disable
go run ./cmd/api
```
> Di CMD jangan pakai kutip pada `set`. Di PowerShell justru harus: `$env:PORT="8080"`.

CMD (jendela terpisah lagi):
```
cd C:\github\ledgerin-agent-banking\frontend
npm run build
npx next start -p 3000
```

Login demo: `budi@agenjaya.id` / `password123`.
Port bentrok: `netstat -ano | findstr :3000` lalu `taskkill /PID <nomor> /F`.

## Catatan
- Database dalam kondisi seed bersih; izin pegawai dikembalikan ke `view_profit=false`.
- `docs/Panduan-Ledgerin.pdf` tersedia untuk presentasi ke klien.
- `docs/sdlc.config.yml` masih menulis tema lama. Menunggu keputusan user.
