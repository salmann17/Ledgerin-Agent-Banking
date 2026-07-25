# Template Laporan Revisi

File: `revisi/BE/laporan_v<N>.md` atau `revisi/FE/laporan_v<N>.md`.

```markdown
# Laporan Revisi <BE|FE> — v<N>
Tanggal: <tanggal>
Penguji: QA

## Temuan 1: <judul singkat>
- severity: <blocker | major | minor>
- status: open
- langkah reproduksi:
  1. ...
  2. ...
- ekspektasi: <apa yang seharusnya>
- aktual: <apa yang terjadi>
- bukti: <screenshot / log / ringkasan network, mis. "12 request GET /api/orders/{id} beruntun saat load list = N+1">

## Temuan 2: ...
```

## Saat divisi menjawab
Divisi menulis versi baru laporan yang sama, mengubah tiap `status: open` -> `status: resolved` dan menambahkan baris `perbaikan: <ringkasan>`.
