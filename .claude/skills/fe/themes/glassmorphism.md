# Tema: Glassmorphism

> Preview visual (buka di browser, editable): `previews/glassmorphism.html`

Panel "kaca buram" berkelas yang mengambang di atas latar gradient kaya & sinematik. Kunci kelasnya ada di **palet gradient yang matang**, bukan warna mentah.

## Ciri visual
- Latar: mesh gradient gelap-sinematik (blob warna di-blur besar) ala `modern-gradient`, bukan gradient flat norak.
- Kartu: `background: rgba(255,255,255,0.06-0.1)`, `backdrop-filter: blur(20-28px)`, border tipis `rgba(255,255,255,0.15)`.
- Radius besar (18-24px), inner highlight tipis di tepi atas kartu untuk kesan tepian kaca.
- Shadow dalam & lembut, kontras teks dijaga tinggi agar tetap premium.

## Palet (WAJIB matang, ambil dari bahasa modern-gradient)
- Base gelap pekat (`#0a0a14` / `#0b0b16`).
- Blob gradient sophisticated: violet `#7c3aed`, magenta `#db2777`, cyan `#06b6d4`, indigo `#4f46e5` — di-blur besar, opasitas terkendali.
- Foreground putih/terang dengan hirarki opasitas (100/70/50%).
- Aksen tunggal untuk aksi (mis. gradient violet->magenta pada tombol).

## Teknik kunci
- Background = beberapa blob `radial-gradient` di-`blur(80px)` di atas base gelap.
- `backdrop-filter: blur()` + `-webkit-backdrop-filter`; sediakan fallback solid.
- Inner highlight: `box-shadow: inset 0 1px 0 rgba(255,255,255,0.25)`.
- Layering: mesh gradient -> kaca -> konten.

## Cocok untuk
Landing SaaS premium, dashboard modern, produk high-end, login/overlay/modal.

## Kombinasi
Pasangan utama `modern-gradient` (background gradient) + `apple-style` (tipografi bersih). Aksen `luxury-premium` untuk kelas ekstra.

## Hindari
- Gradient warna mentah/menyala tanpa harmoni (bikin katrok). Pakai palet gelap-sinematik yang matang.
- Kontras teks rendah di atas kaca — beri layer gelap tipis di belakang teks.
- Blur bertumpuk berlebihan (berat + kotor). Satu-dua layer kaca cukup.
