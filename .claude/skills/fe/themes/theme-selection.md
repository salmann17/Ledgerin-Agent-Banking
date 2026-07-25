# Panduan Pemilihan & Kombinasi Tema FE

FE Engineer WAJIB menentukan tema sebelum menulis UI. Tujuan: tampilan menarik, sesuai kebutuhan dokumentasi, dan berbeda dari template generik.

## Cara memilih
1. Baca dokumentasi: pahami jenis aplikasi, target user, brand/mood, dan tiap fitur.
2. Pilih **1 tema utama** untuk fondasi visual seluruh app.
3. Boleh **kombinasikan aksen** dari tema lain per fitur/komponen bila memperkuat (lihat aturan kombinasi).
4. Catat keputusan tema (utama + aksen + alasan) di `memory/ui_v<N>.md`.

## Peta cepat jenis aplikasi -> tema
- Dashboard / analitik / admin -> `dashboard-profesional`, `bento-ui`
- Fintech / banking / wallet -> `fintech-style`, `apple-style`, `modern-gradient`
- Produk premium / brand mewah -> `luxury-premium`, `apple-style`, `glassmorphism`
- SaaS modern / landing -> `modern-gradient`, `glassmorphism`, `bento-ui`
- Enterprise / internal tools -> `dashboard-profesional`, `bento-ui`
- Portfolio / kreatif / showcase -> `bento-ui`, `glassmorphism`, `neumorphism`
- Consumer mobile-first -> `apple-style`, `fintech-style`

## Aturan kombinasi (agar tidak berantakan)
- Satu tema memegang **struktur & warna dasar**; tema lain hanya menyumbang **aksen** (efek kartu, tombol, atau layout tertentu).
- Maksimal 2-3 gaya dalam satu produk. Lebih dari itu = tidak koheren.
- Jaga konsistensi: spacing scale, radius, dan tipografi harus satu sistem walau gaya visual dicampur.
- Pasangan yang harmonis:
  - `glassmorphism` + `modern-gradient` (gradient sebagai background, kartu kaca di atasnya)
  - `bento-ui` + `dashboard-profesional` (grid bento untuk widget metrik)
  - `apple-style` + `luxury-premium` (minimalis + sentuhan mewah)
  - `fintech-style` + `neumorphism` (kartu saldo lembut, angka tegas)
- Hindari mencampur `neumorphism` dan `glassmorphism` di komponen yang sama (bahasa cahaya bertabrakan).

## Prinsip wajib apa pun temanya
- Aksesibilitas: kontras teks cukup (WCAG AA), fokus keyboard terlihat, jangan andalkan warna saja.
- Responsif: mobile-first, grid/flex, tak ada horizontal scroll tak sengaja.
- Konsisten: pakai design token (warna, spacing, radius, shadow, font) — jangan hardcode acak.
- Dark & light mode bila dokumentasi memerlukan.
- Performa: hindari shadow/blur berlebihan yang berat di perangkat lemah.
