# Tema: Bento UI

> Preview visual (buka di browser, editable): `previews/bento-ui.html`

Layout grid modular seperti kotak bento — tiap sel menyajikan satu potong informasi.

## Ciri visual
- Grid kartu beragam ukuran (kecil, sedang, lebar) tersusun rapi.
- Tiap kartu fokus 1 hal: metrik, chart, aksi, highlight.
- Radius konsisten, spacing seragam, hierarki lewat ukuran sel.
- Bisa warna-warni per kartu atau netral disiplin.

## Palet
- Fleksibel: netral dengan aksen per kartu, atau palet cerah playful.

## Teknik kunci
- CSS Grid dengan `grid-template-areas` / `grid-auto-flow: dense`.
- Kartu span kolom/baris berbeda untuk ritme visual.
- Responsif: grid mengalir ke 1 kolom di mobile.

## Cocok untuk
Dashboard, halaman overview, portfolio, landing fitur, profil produk, halaman "home" aplikasi.

## Kombinasi
Sangat serbaguna. Padukan isi kartu dengan `glassmorphism`, `dashboard-profesional`, atau `modern-gradient`.

## Hindari
- Ukuran sel acak tanpa logika hierarki.
- Terlalu banyak kartu -> beban kognitif. Kelompokkan yang penting.
