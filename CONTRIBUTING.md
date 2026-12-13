# Panduan Kontribusi

Terima kasih sudah mau berkontribusi ke **NewChronos**. Proyek ini
terbuka untuk semua: perbaikan bug, fitur baru, dokumentasi, sampai
sekadar melaporkan masalah lewat issue.

Dengan berkontribusi, kamu menyetujui mengikuti
[Kode Etik Komunitas](CODE_OF_CONDUCT.md) kami.

## Sebelum mulai

- Baca [README](README.md) untuk gambaran umum, lalu
  [Panduan](docs/panduan.md) dan [Konfigurasi](docs/konfigurasi.md)
  bila perubahanmu menyentuh perilaku pengguna atau config.
- Cari dulu di issue yang sudah ada — masalahmu mungkin sudah
  dilaporkan atau sedang dikerjakan.
- Untuk perubahan besar (fitur baru, perubahan skema config, perubahan
  perilaku lintas profil), buka issue diskusi dulu sebelum menulis
  kode agar tidak sia-sia.

## Menyiapkan lingkungan

NewChronos dibangun dengan **Go 1.27.3 atau lebih baru**. Tidak
dibutuhkan API key untuk build, menjalankan, atau menguji proyek ini.

```bash
git clone https://github.com/MinatoAka/NewChronos.git
cd NewChronos

go build -o chronos ./cmd/newchronos
./chronos                 # TUI dengan simbol dari config
./chronos BTC --plain     # laporan teks satu simbol

# Jalan cepat tanpa build terpisah:
go run ./cmd/newchronos btc --plain
```

## Alur kontribusi

1. Buat branch dari `main` untuk satu topik perubahan:
   `feat/...`, `fix/...`, `docs/...`, atau `refactor/...`.
2. Kerjakan perubahan sekecil dan sefokus mungkin; satu PR untuk satu
   tujuan.
3. Jalankan semua pengecekan di bagian [Verifikasi](#verifikasi)
   sampai bersih.
4. Buka pull request ke `main` dengan mengisi template PR, dan tautkan
   issue terkait bila ada.
5. Maintainer akan me-review. Perbaikan kecil biasanya cepat; perubahan
   besar mungkin minta diskusi lebih dulu.

Versi/tag rilis dikelola maintainer dari `main` — PR kontribusi tidak
perlu menaikkan versi aplikasi.

## Verifikasi

Semua perintah ini harus bersih sebelum PR diajukan:

```bash
gofmt -l .              # harus kosong, tidak ada file yang belum diformat
go vet ./...
go test -count=1 ./...
```

Seluruh tes berjalan **offline** (`httptest` + cache/config sementara)
dan tidak boleh bergantung ke jaringan nyata maupun kredensial asli.
Bila perubahanmu memperbaiki bug, tambahkan tes regresi yang gagal
tanpa perbaikan itu.

## Konvensi kode

NewChronos ditulis dengan gaya santai yang konsisten:

- Komentar, pesan error, dan dokumentasi memakai **Bahasa Indonesia
  santai** — sama seperti kode di sekitarnya.
- Ikuti pola struktur dan nama yang sudah ada (package `internal/...`
  per domain: `market`, `source`, `technical`, `render`, `tui`, dst.).
  Jangan membuat abstraksi baru hanya untuk satu pemakai.
- Angka harga/presisi sensitif terhadap format; hati-hati mengubah
  cara parsing atau formatting angka, dan buktikan dengan tes.
- Perbarui [README](README.md) atau dokumen di `docs/` bila perubahanmu
  mengubah perilaku yang terlihat pengguna, keybind, flag CLI, atau
  field config.
- Ringkasan commit memakai Bahasa Indonesia, contoh dari riwayat repo:

  ```text
  Tambah traktir kopi Saweria di command palette
  Perbaiki hint footer hilang khusus di profil crypto
  Samakan baris LOG sidebar dengan gaya CACHE
  Ringkas README, panduan lengkap pindah ke docs
  ```

## Hal yang tidak boleh ikut ter-commit

- `config.json` adalah config utama yang **terkunci** di repo (tepat 3
  simbol per profil). Jangan mengubah isinya dalam PR biasa; perubahan
  config hanya dilakukan maintainer untuk update besar yang memang
  menyentuh skema config.
- `cache.json`, binary hasil build (`newchronos`, `chronos`), dan file
  ekspor `newchronos_*.json` adalah data runtime lokal — sudah
  di-`.gitignore`, pastikan tidak ikut ter-`add -f`.
- Kredensial/API key dalam bentuk apa pun. Aplikasi ini memang tidak
  membutuhkan kredensial; bila kamu menemukan kebocoran, laporkan
  secara privat sesuai [SECURITY.md](SECURITY.md), bukan lewat PR/issue
  publik.

## Melaporkan bug

Gunakan template issue *Laporan Bug*. Sertakan semaksimal mungkin:

- output `./chronos --version` dan commit (mis. `git rev-parse --short HEAD`)
  — ingat pengguna umumnya menjalankan dari clone `main` terbaru,
- sistem operasi dan terminal (termasuk Termux/Android bila relevan),
  ukuran layar bila masalahnya tampilan,
- langkah reproduksi, perilaku aktual vs harapan,
- cuplikan output `--plain` bila membantu (tanpa kredensial, tentu).

## Keamanan

Kerentanan keamanan **jangan** dilaporkan lewat issue/pull request
publik. Ikuti proses di [SECURITY.md](SECURITY.md).

Terima kasih sudah membantu NewChronos jadi lebih baik!
