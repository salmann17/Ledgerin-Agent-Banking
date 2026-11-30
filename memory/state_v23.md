# SDLC State (v23)

current_phase: revisi FE (BE selesai)
mode: manual

| fase | status | catatan |
|------|--------|---------|
| pm   | done | acuan: `plan_v2.md` |
| db   | done | acuan: `memory/schema_v2.md` |
| be   | **done** | 1 temuan ronde 7 selesai -> `revisi/BE/laporan_v10.md`. Kontrak: **`memory/api_v6.md`** |
| fe   | **revisi** | 1 temuan **major** -> `revisi/FE/laporan_v8.md`. **Langkah berikutnya.** |
| qa   | menunggu | uji ulang seluruh F1-F19 setelah FE beres. Status `passed` masih **dicabut** |

## Revisi terbuka

**FE** (`revisi/FE/laporan_v8.md`) - **major**

Cache SWR tidak dibersihkan saat ganti akun. Data pengguna sebelumnya terbawa ke layar pengguna berikutnya di tab yang sama, termasuk lintas pemilik usaha.

Akar masalah, semuanya terbukti dari kode:
- kunci cache SWR hanya berisi URL, tanpa identitas pengguna
- tidak ada satu pun `useSWRConfig`, `cache.clear()`, atau `mutate` global di seluruh codebase
- perpindahan halaman memakai `router.push()` yang tidak mereset konteks JavaScript
- `dedupingInterval: 4000` dapat menekan penyegaran sepenuhnya bila akun diganti dalam 4 detik

Perbaikan yang disarankan: bersihkan cache di `login()`, `register()`, dan `logout()` lewat `useSWRConfig().mutate(() => true, undefined, { revalidate: false })`, plus ganti `router.push("/login")` di `logout` menjadi `window.location.href = "/login"` sebagai jaring pengaman.

**Tidak ada pekerjaan FE dari revisi BE ronde ini** - kontrak tidak berubah.

## Yang berubah di fase BE (ronde 7)

Perambatan penggerbangan field agregat **dihapus** dari `dashboard.go`. Tiap field kini digerbangi hanya oleh kuncinya sendiri.

Sebelumnya `profit` ikut ditutup bila `bank_ops_fee` ditutup, dan `net_profit` ikut ditutup bila `expense` ditutup. Akibatnya pemilik yang mencentang "Lihat profit" untuk pegawainya melihat kartu berisi Rp 0.

Aturan itu dihapus karena terbukti tidak melindungi apa pun - `profit = net_profit + expense` dan `bank_ops = gross - profit` tetap bisa dihitung dari angka yang ditampilkan - sementara kerusakan tampilannya nyata.

Diverifikasi pada tujuh kombinasi izin untuk pegawai dan supervisor, dan nilainya dicocokkan dengan angka sebenarnya (bukan sekadar bukan-nol).

## Pelajaran yang harus dijaga

**Aturan pembatasan wajib dibuktikan benar-benar menutup jalur yang dimaksud sebelum diterapkan.** Perambatan ini diminta QA di ronde 3 dengan niat mencegah nilai dihitung mundur, tapi jalur lain dibiarkan terbuka. Yang tersisa hanya kerusakan tampilan tanpa keamanan tambahan.

## Yang terbukti bersih di ronde 7
- Penggerbangan dasar tetap menutup sempurna: 0 bocor di 4 titik setelah seluruh izin supervisor dicabut
- 27 endpoint GET semuanya 200, tidak ada 500
- Isolasi tenant semua 404; `PUT /permissions` hanya menyentuh tenant pemanggil
- Batas antar-outlet 4 role; penggajian staff 403 / supervisor 200 / owner 200
- Rumus ketujuh jenis + arah mutasi + `cash_direction`; edit presisi; hapus selisih nol; ketiga penanggung biaya pindah saldo
- Integritas ledger: 0 saldo negatif, 0 entry rusak, 0 selisih cache vs ledger

## PENTING - keterbatasan yang terus berdampak

Server Chrome MCP terputus sejak ronde 3. **Dua ronde terakhir temuan datang dari user, bukan QA**, dan keduanya di area yang hanya terlihat lewat browser.

Belum terverifikasi ulang sejak ronde 2: kontras teks, perilaku modal, admin otomatis yang mengisi sendiri, pratinjau struk thermal, responsif layar kecil, dan perilaku ganti akun.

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
- Database dalam kondisi seed bersih; izin pegawai `view_profit=false`.
- `docs/Panduan-Ledgerin.pdf` tersedia untuk presentasi ke klien.
- `docs/sdlc.config.yml` masih menulis tema lama. Menunggu keputusan user.
