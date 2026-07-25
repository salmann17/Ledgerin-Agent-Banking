# Tema: Dashboard Profesional

> Preview visual (buka di browser, editable): `previews/dashboard-profesional.html`

Data-dense namun **modern dan hidup** — bukan tabel abu-abu membosankan. Rapi, fungsional, tapi punya karakter lewat dark mode, aksen gradient, dan data-viz yang enak dilihat.

## Ciri visual
- Dark mode elegan sebagai default (surface gelap berlapis) atau light bersih; konsisten pakai token.
- Sidebar rapi + top bar dengan search & avatar.
- **KPI card berkarakter**: angka besar, sparkline/mini-chart, badge tren berwarna (naik hijau / turun merah), aksen gradient tipis.
- Chart modern (area/bar dengan gradient fill, garis halus), bukan chart polos.
- Tabel enak baca: header sticky, hover halus, status pill berwarna, angka tabular rata kanan.
- Ruang bernapas, radius medium (12-16px), shadow halus, garis pemisah tipis.

## Palet
- Dark: base `#0f1117`, surface `#171a22` / `#1c2029`, teks `#e6e8ee`, sekunder `#8b90a0`.
- 1-2 aksen brand (mis. indigo `#6366f1` / cyan `#22d3ee`) + semantik (hijau `#22c55e`, merah `#ef4444`, kuning `#eab308`).
- Gradient aksen hemat pada KPI/chart untuk "hidup".

## Teknik kunci
- Grid stabil untuk KPI + widget (boleh padu `bento-ui`).
- Sparkline SVG kecil di tiap KPI; area chart dengan `linearGradient` fill memudar.
- Status pakai pill berwarna lembut (bg opasitas rendah + teks warna penuh).
- Tabel: `font-variant-numeric: tabular-nums`, alignment angka rata kanan, zebra/hover halus.
- Data-viz konsisten: warna kategori tetap, kontras cukup, label jelas, tanpa 3D/ornamen norak.

## Cocok untuk
Admin panel, analitik, SaaS B2B, monitoring, back-office, ERP.

## Kombinasi
`bento-ui` (grid widget metrik), `glassmorphism` (kartu highlight), `modern-gradient` (aksen KPI/hero).

## Hindari
- Semua abu-abu flat tanpa aksen (boring). Beri hidup lewat tren berwarna & mini-chart.
- Ornamen berlebih yang mengganggu baca data. Seimbang antara menarik & fungsional.
