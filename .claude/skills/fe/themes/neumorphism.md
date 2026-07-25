# Tema: Neumorphism

> Preview visual (buka di browser, editable): `previews/neumorphism.html`

Elemen tampak "timbul/tenggelam" dari permukaan yang sama warna — soft UI.

## Ciri visual
- Latar & elemen satu warna dasar (mis. abu terang / gelap).
- Dua shadow berlawanan: terang di satu sisi, gelap di sisi lain, memberi efek emboss.
- Radius medium-besar, kontras sangat halus.

## Palet
- Monokrom lembut: satu base color + variasi shadow terang/gelap.
- Aksen warna dipakai hemat untuk state aktif.

## Teknik kunci
- `box-shadow: -6px -6px 12px light, 6px 6px 12px dark;`
- State "pressed" = inset shadow.
- Base color tidak boleh putih/hitam murni; pakai abu bernuansa.

## Cocok untuk
Kontrol/tombol, kartu saldo, player musik, toggle, aplikasi kalkulator/utility yang tenang.

## Kombinasi
Baik dengan `fintech-style` (kartu saldo lembut) dan `apple-style`.

## Hindari
- Kontras terlalu rendah -> aksesibilitas buruk. Beri outline/teks tegas untuk elemen penting.
- Jangan pakai untuk seluruh dashboard padat data; lebih cocok sebagai aksen.
- Jangan campur dengan glassmorphism di komponen sama.
