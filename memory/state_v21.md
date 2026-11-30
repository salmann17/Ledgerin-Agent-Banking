# SDLC State (v21)

current_phase: revisi FE (dipicu laporan user)
mode: manual

| fase | status | catatan |
|------|--------|---------|
| pm   | done | acuan: `plan_v2.md` |
| db   | done | acuan: `memory/schema_v2.md` |
| be   | done | tidak ada temuan di ronde 6. Kontrak: `memory/api_v5.md` |
| fe   | **revisi** | 1 temuan **major** → `revisi/FE/laporan_v8.md`. **Langkah berikutnya.** |
| qa   | ronde 6 selesai | status `passed` sebelumnya **dicabut** karena temuan baru |

## Revisi terbuka

**FE** (`revisi/FE/laporan_v8.md`)
1. **major** — cache SWR tidak dibersihkan saat ganti akun. Data pengguna sebelumnya ikut terbawa ke layar pengguna berikutnya di tab yang sama, termasuk **lintas pemilik usaha**. Server-nya benar; yang salah apa yang tampil.

   Perbaikan: bersihkan cache SWR di `login()`, `register()`, dan `logout()` lewat `useSWRConfig().mutate(() => true, undefined, { revalidate: false })`. Disarankan juga mengganti `router.push("/login")` di `logout` menjadi `window.location.href = "/login"` sebagai jaring pengaman.

## Asal temuan

User melaporkan: *"login sebagai hartono, di Hak Akses Pegawai saya centang lihat profit, lalu saat login ke akun budi malah profitnya tidak terlihat."*

Dugaan awal user — bahwa pengaturan hartono berpengaruh ke budi — **terbukti tidak benar**. Yang terjadi: dashboard budi menampilkan angka milik hartono dari cache browser. Karena angka Berkah Digital jauh lebih kecil dan pengeluarannya nol, layar budi tampak kosong.

Ini catatan penting untuk ronde berikutnya: **gejala yang dilaporkan user tidak selalu sama dengan penyebabnya.** Laporan user tetap benar sebagai pengamatan, hanya penjelasannya berbeda.

## Yang terbukti BERSIH di ronde 6

Seluruh F1–F19 diuji ulang dari nol dengan seed baru:
- 27 endpoint GET semuanya 200, tidak ada 500
- Isolasi tenant 12 endpoint semua 404; `PUT /permissions` hartono terbukti tidak menyentuh data tenant budi
- Permission baca 0 bocor di 4 titik setelah izin supervisor dicabut
- Ketujuh rumus `gross_profit` + arah mutasi + `cash_direction` tepat
- Edit = void + dokumen baru dengan koreksi presisi; hapus selisih nol
- Ketiga penanggung biaya pindah saldo; balancing; CRUD sumber dana; pengeluaran; penggajian; hutang & pelanggan
- Integritas ledger: 0 saldo negatif, 0 entry rusak, 0 selisih cache vs ledger
- Profit bersih bulan berjalan: +Rp 5.679.000

## PENTING — keterbatasan yang kini berdampak nyata

Server Chrome MCP terputus sejak ronde 3. Temuan kali ini **ditemukan user, bukan QA**, dan justru di area yang hanya bisa terlihat lewat browser: perilaku antar sesi di tab yang sama.

Ini membuktikan daftar keterbatasan yang selama ini dicatat memang berisiko nyata, bukan kehati-hatian berlebihan. Yang masih belum terverifikasi ulang sejak ronde 2:
- kontras teks di seluruh halaman
- perilaku modal tambah/edit
- admin otomatis terisi sendiri saat mengetik nominal
- pratinjau struk thermal 80mm & unggah logo
- responsif layar kecil
- **perilaku antar sesi / ganti akun** (baru ketahuan bermasalah sekarang)

**Verifikasi di browser sungguhan wajib dilakukan sebelum produk dinyatakan siap lagi.**

## Cara menjalankan

Di **Git Bash**:
```
docker compose up -d
bash db/apply.sh --reset --seed
```

Di **CMD** (jendela terpisah, biarkan terbuka):
```
cd C:\github\ledgerin-agent-banking\backend
set PORT=8080
set DATABASE_URL=postgres://postgres:postgres@127.0.0.1:55432/ledgerin?sslmode=disable
go run ./cmd/api
```
> Di CMD jangan pakai tanda kutip pada `set` — kutipnya ikut jadi bagian nilai. Di PowerShell justru harus pakai kutip: `$env:PORT="8080"`.

Di **CMD** (jendela terpisah lagi):
```
cd C:\github\ledgerin-agent-banking\frontend
npm run build
npx next start -p 3000
```

Login demo: `budi@agenjaya.id` / `password123`.

Kalau port sudah dipakai: `netstat -ano | findstr :3000` lalu `taskkill /PID <nomor> /F`. Proses lama yang masih hidup membuat perubahan seolah tidak berefek — ini sudah beberapa kali menipu.

## Catatan
- Database dalam kondisi seed bersih.
- `docs/Panduan-Ledgerin.pdf` sudah dibuat untuk keperluan presentasi ke klien.
- `docs/sdlc.config.yml` masih menulis tema lama yang tidak sesuai arahan user. Menunggu keputusan user.
