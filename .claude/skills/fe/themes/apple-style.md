# Tema: Apple Style (iOS terbaru)

> Preview visual (buka di browser, editable): `previews/apple-style.html`

Kesan yang dibawa: user seolah **sedang memegang iPhone / memakai iOS terbaru**. Rounded di mana-mana, panel translucent (liquid glass), grouped list ala Settings, tab bar mengambang. Bukan sekadar minimalis web — ini bahasa iOS.

## Ciri visual
- **Semua serba rounded**: kartu, tombol, list cell, tab bar (radius 14-28px, tombol pill/full-round).
- **Material translucent (liquid glass)**: bar atas, tab bar, dan panel pakai blur transparan (vibrancy) — seperti Control Center / Dynamic Island.
- **Grouped inset list** ala Settings iOS: sekelompok baris dalam satu kartu rounded, pemisah tipis, chevron `›` di kanan.
- Status bar + judul besar (large title) yang mengecil saat scroll.
- Tab bar mengambang di bawah dengan blur.
- Warna sistem iOS (biru `#0A84FF`, hijau `#30D158`, dst), background `#F2F2F7` (light) / hitam pekat (dark).
- Tipografi SF (`-apple-system`), spacing presisi, motion spring lembut.

## Palet
- Light: background `#F2F2F7`, surface putih, teks `#1c1c1e`, sekunder `#8e8e93`.
- Dark: background `#000`, surface `#1c1c1e`, teks putih.
- Accent sistem: `#0A84FF` (biru), semantik: `#30D158` hijau, `#FF453A` merah, `#FF9F0A` oranye.

## Teknik kunci
- Vibrancy bar/tab: `background: rgba(255,255,255,0.7)` + `backdrop-filter: blur(20px) saturate(180%)`.
- Grouped list: kartu `border-radius:14px`, tiap baris tinggi ~44px, separator `inset` dari kiri.
- Tombol utama: full-round / radius besar, warna sistem, teks tebal.
- Toggle/switch ala iOS, chevron `›`, SF Symbols-like (pakai emoji/ikon bulat).
- Safe-area & sudut layar membulat untuk memperkuat kesan "layar iPhone".

## Cocok untuk
Consumer mobile app, produk lifestyle/premium, settings/profil, apapun yang ingin terasa native iOS.

## Kombinasi
`glassmorphism` (memperkuat liquid glass), `fintech-style` (kartu saldo iOS), `luxury-premium` (sentuhan mewah).

## Hindari
- Sudut siku/kaku — semua harus membulat.
- Bar solid tanpa blur (mematikan kesan iOS). Pakai vibrancy.
- Terlalu banyak warna; accent sistem dipakai hemat.
