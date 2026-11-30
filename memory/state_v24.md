# SDLC State (v24)

current_phase: qa (uji ulang ronde 8)
mode: manual

| fase | status | catatan |
|------|--------|---------|
| pm   | done | acuan: `plan_v2.md` |
| db   | done | acuan: `memory/schema_v2.md` |
| be   | done | temuan ronde 7 selesai -> `revisi/BE/laporan_v10.md`. Kontrak: **`memory/api_v6.md`** |
| fe   | done | temuan ronde 6 selesai -> `revisi/FE/laporan_v9.md`. Acuan: **`memory/ui_v6.md`** |
| qa   | **menunggu** | uji ulang seluruh F1-F19. Status `passed` masih **dicabut** sampai verifikasi browser |

## Revisi terbuka
Tidak ada.

## Yang berubah sejak QA ronde 7

**BE** (`revisi/BE/laporan_v10.md`)
Perambatan penggerbangan field agregat dihapus dari `dashboard.go`. `profit` tidak lagi ikut ditutup saat `bank_ops_fee` ditutup; `net_profit` tidak lagi ikut ditutup saat `expense` ditutup. Tiap field digerbangi hanya oleh kuncinya sendiri.

Diverifikasi pada 7 kombinasi izin (pegawai dan supervisor), dan nilainya dicocokkan dengan angka sebenarnya - bukan sekadar bukan-nol.

**FE** (`revisi/FE/laporan_v9.md`)
Cache SWR kini dibersihkan di `login()`, `register()`, dan `logout()` lewat helper `resetCache()`. `logout()` juga memakai `window.location.href` alih-alih `router.push()`, supaya seluruh memori JavaScript direset.

## Titik uji yang WAJIB diperhatikan di ronde 8

**Ini dua perbaikan yang hanya bisa dibuktikan tuntas lewat browser.** Sebelum menyatakan lulus, jalankan:

1. **Pergantian akun lintas tenant.** Login `hartono`, buka Dashboard (transaksi 149, omset 33 juta). Logout, login `budi` di tab yang sama. Angka harus langsung milik Agen Jaya Makmur (~5.200 transaksi, omset ~1 miliar), tanpa kedipan angka Berkah Digital.
2. **Ganti akun TANPA logout.** Dari dashboard hartono, ketik `/login`, masuk sebagai budi. Hasil harus sama.
3. **Pergantian cepat** dalam hitungan detik - kasus terburuk, karena `dedupingInterval: 4000` dulu menekan penyegaran sepenuhnya di rentang itu.
4. **Pasangan satu tenant**: `budi` lalu `eko`. Kartu Profit tidak boleh sempat muncul di layar eko.
5. **Kombinasi izin**: centang HANYA "Lihat profit" untuk pegawai. Kartu Profit harus menampilkan angka sebenarnya, bukan Rp 0. Lalu cabut - kartunya harus hilang sepenuhnya.

Selain itu, seluruh F1-F19 tetap wajib diuji ulang menyeluruh.

## PENTING - kenapa status `passed` belum boleh dikembalikan

Server Chrome MCP terputus sejak ronde 3. **Dua ronde berturut-turut, temuan datang dari user - bukan QA** - dan keduanya di area yang hanya terlihat lewat browser.

Belum terverifikasi ulang sejak ronde 2: kontras teks, perilaku modal, admin otomatis yang mengisi sendiri saat mengetik, pratinjau struk thermal 80mm, responsif layar kecil, dan perilaku ganti akun.

Perbaikan ronde ini justru **menambah** satu area yang butuh mata manusia. Produk tidak boleh dinyatakan siap sebelum daftar itu ditutup di browser sungguhan.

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

## Aturan yang harus dijaga
- **Seeder**: outlet dipilih `n % 3`, jadi pembagian lain wajib koprima terhadap 3 atau memakai `n / 3`.
- **Query daftar transaksi**: JOIN tabel detail harus di luar CTE `page`.
- **Dropdown**: filter "siapa mencatat" pakai `/recorders`; daftar "siapa pegawai outlet" pakai `/users`.
- **Gating angka di FE**: BE menutup field dengan menolkan, bukan menghapus. Jangan ganti gating `can()` dengan pengecekan `=== 0`.
- **State global**: setiap state yang menyimpan data pengguna wajib ikut dibersihkan di `resetCache()`. Navigasi klien di Next.js tidak memuat ulang dokumen.
- **Aturan pembatasan**: buktikan dulu benar-benar menutup jalur yang dimaksud sebelum diterapkan.

## Catatan
- Database dalam kondisi seed bersih.
- `docs/Panduan-Ledgerin.pdf` tersedia untuk presentasi ke klien.
- `docs/sdlc.config.yml` masih menulis tema lama. Menunggu keputusan user.
