# Kebijakan Keamanan

NewChronos adalah aplikasi terminal open source yang berjalan lokal.
Aplikasi ini **tidak membutuhkan API key atau kredensial apa pun**, dan
config versi repo tidak pernah berisi rahasia — data pasar diambil
dari endpoint publik Indodax dan Yahoo Finance.

## Versi yang didukung

Pengguna umumnya menjalankan aplikasi langsung dari clone branch
`main`, jadi dukungan keamanan mengikuti sumber terbaru:

| Versi | Dukungan keamanan |
|---|---|
| Branch `main` (commit terbaru) | ✅ Ya — jalur utama perbaikan |
| Tag rilis stable terbaru (`v0.2.15` / `stable`) | ✅ Ya — untuk masalah kritis |
| Tag rilis lama | ❌ Tidak — silakan perbarui ke `main` terbaru |

## Melaporkan kerentanan

Jangan membuka issue atau pull request publik untuk masalah keamanan.
Laporkan secara privat, urutan preferensi:

1. **GitHub Private Vulnerability Reporting** — buka laporan privat
   melalui halaman
   [Security Advisories](https://github.com/MinatoAka/NewChronos/security/advisories/new).
2. **Pesan privat ke maintainer** — hubungi [@MinatoAka](https://github.com/MinatoAka)
   di GitHub bila jalur pertama tidak tersedia.

Sertakan informasi berikut bila memungkinkan:

- ringkasan masalah dan dampak potensialnya,
- versi/commit yang terpengaruh (`./chronos --version` atau
  `git rev-parse --short HEAD`),
- langkah reproduksi atau bukti konsep (tanpa membahayakan orang lain),
- sistem operasi/terminal yang digunakan.

## Proses tindak lanjut

NewChronos dikelola sebagai proyek mandiri (solo maintainer), jadi
waktu respons bersifat *best effort*:

- Laporan akan diakui penerimaannya secepat yang dimungkinkan,
  umumnya dalam beberapa hari.
- Masalah kritis diprioritaskan; perbaikan dirilis lewat `main`
  sesegera mungkin setelah terverifikasi.
- Kami meminta pelapor tidak mempublikasikan detail masalah sebelum
  perbaikan tersedia. Setelah rilis, kami dengan senang hati
  mencantumkan kredit pelapor (dengan izin) di catatan rilis.

## Di luar cakupan

- Kerentanan pada layanan pihak ketiga (Indodax, Yahoo Finance,
  dependensi Go) sebaiknya dilaporkan langsung ke penyedia terkait;
  bila masalah tersebut berdampak pada NewChronos, laporan tetap
  diterima dan akan kami teruskan/dokumentasikan.
- Masalah yang berasal dari kredensial pengguna sendiri yang terlanjur
  tersebar di luar aplikasi (mis. ter tempel ke issue publik) di luar
  kendali kami — hapus segera dan ganti/rotasi kredensial tersebut.
  NewChronos sendiri tidak menyimpan kredensial apa pun.
