# Panduan Penggunaan NewChronos

Kembali ke [README](../README.md) · Konfigurasi: [docs/konfigurasi.md](konfigurasi.md)

## Penggunaan

| Tujuan | Contoh |
|---|---|
| TUI interaktif | `./chronos btc` |
| Laporan plain text | `./chronos btc --plain` |
| Alias plain | `./chronos mini btc` |
| Laporan JSON | `./chronos btc --json` |
| Laporan CSV | `./chronos btc --csv` |
| Mode ASCII | `./chronos btc --plain --ascii` |
| Saham IDX dari ticker | `./chronos --market idx bbca` |
| Saham IDX dari sufiks | `./chronos BBCA.JK --plain` |
| Saham US dari ticker | `./chronos --market us aapl` |
| Ticker Yahoo universal | `./chronos '^GSPC' --market us --plain` |
| Paksa ambil data baru | `./chronos btc --refresh` |
| Atur jumlah candle grafik | `./chronos btc --chart-days 180` |
| Daftar tema | `./chronos --list-themes` |
| Gunakan tema tertentu | `./chronos --theme nord` |
| Aktifkan mouse di TUI | `./chronos --mouse` |
| Cetak versi aplikasi | `./chronos --version` |

Contoh penyimpanan output:

```bash
./chronos sol/idr --json > sol.json
./chronos eth --csv > eth.csv
./chronos btc --plain > btc.txt
```

Flag dan keybind lengkap dapat dilihat dengan:

```bash
./chronos --help
```

### Mode Output

- **TUI** adalah mode default saat dijalankan pada TTY.
- **Plain** cocok untuk pipe, scrollback terminal, dan penyimpanan sebagai teks.
- **JSON** memakai struktur laporan yang stabil dan cocok untuk integrasi.
- **CSV** cocok dibuka di spreadsheet. Nilai persen disimpan sebagai desimal,
  misalnya `2,5%` menjadi `0.025`.
- **ASCII** mengganti border, grafik braille, dan sparkline dengan karakter
  ASCII untuk terminal atau font yang terbatas.

Di dalam TUI, laporan aktif juga dapat diekspor ke JSON atau CSV melalui
command palette. File hasil ekspor disimpan di direktori kerja dengan nama
`newchronos_<simbol>.json` atau `newchronos_<simbol>.csv` (mis. `newchronos_btc.json`).

Dua pengaturan juga dapat diubah langsung dari TUI lewat `ctrl+p`:

- **Chart days** — jumlah candle grafik harga (`10–365`). Nilai diterapkan ke
  semua tab yang terbuka dan disimpan ke profil aktif di `config.json`.
- **Ganti tema** — lihat bagian [Tema dan Keybind](#tema-dan-keybind).

TUI mempunyai tiga tab profil: **Crypto** hanya berisi kripto lewat Indodax,
**IDX** hanya saham IDX lewat Yahoo, dan **US** berisi saham US serta ticker
Yahoo universal. Pindah profil dengan `1`/`2`/`3`, `ctrl+x` lalu `p`
(berputar ke profil berikutnya), atau command palette. `tab`/`shift+tab` hanya
berpindah di dalam profil aktif, dan form buka simbol selalu mengikuti jalur
profilnya — ticker polos di IDX/US menjadi saham, di Crypto menjadi
pasangan Indodax. Simbol eksplisit dari profil lawan ditolak dengan arahan
pindah profil.

Form buka simbol menampilkan daftar saran katalog sesuai profil aktif
(tab yang sudah terbuka lebih dulu, lalu katalog bawaan profil itu),
sehingga pengguna tidak harus hafal ticker. Ketik nama atau kode untuk
menyaring — misalnya `dow` menemukan `^DJI`, `s&p` menemukan `^GSPC`,
`telkom` menemukan `TLKM.JK`, `bitcoin` menemukan `BTC/IDR` — atau langsung
pilih dengan `↑`/`↓` (juga `tab`/`ctrl+j`/`ctrl+k`), lalu `enter` untuk
membuka. Indeks Yahoo (bertanda `^`) bisa juga ditulis dalam bentuk URL
browser seperti `%5EDJI`. Semua indeks gabungan bertanda `^` digolongkan
sebagai saham gabungan universal di profil US — termasuk IHSG (`^JKSE`) —
sedangkan katalog IDX hanya berisi saham IDX tunggal berkode `.JK`.
Teks bebas yang tidak cocok dengan saran apa pun tetap dibuka apa adanya
sesuai profil aktif.

Judul di dalam laporan memakai nama resmi dari Yahoo (`longName`,
misalnya `PT Bank Central Asia Tbk (BBCA)`) yang diambil saat data
di-fetch dan disimpan bersama cache; nama resmi itu juga berlaku untuk
simbol di luar katalog. Katalog hanya menjadi cadangan untuk simbol
yang nama resminya belum tersedia. Header atas tetap menampilkan
symbol saja supaya ringkas.

Simbol yang dibuka lewat `ctrl+x` lalu `n` otomatis ditambahkan ke daftar
simbol profilnya sendiri di `config.json` — `profiles.crypto.symbols`,
`profiles.stock.symbols` (IDX), atau `profiles.us.symbols` — tanpa duplikat,
profil mana pun yang aktif. Menutup tab lewat `ctrl+x` lalu `w` menghapus
simbol tersebut dari daftar profil itu, sehingga isi daftar selalu sama
dengan tab terbuka di profilnya. Tab terakhir di tiap profil tidak bisa
ditutup. Daftar profil itulah satu-satunya tempat kanonik untuk semua
pasar (termasuk crypto); top-level `symbols` lama hanya dibaca sebagai
fallback migrasi kalau profil pasar aktif belum punya daftar, dan hilang
dari file begitu daftar profilnya disimpan. Edit manual daftar simbol
sekarang dilakukan di `profiles.<profil>.symbols`. Saat profil pertama
kali dikunjungi, tabnya diisi dari daftar tersimpan di config itu —
bawaan kode hanya
dipakai kalau profil tersebut belum punya daftar sama sekali.

## Tema dan Keybind

Tema bawaan dapat dilihat dengan:

```bash
./chronos --list-themes
```

Tersedia tema `dark` (Tokyo Night), `light`, `catppuccin`, `gruvbox`, `nord`,
`dracula`, `onedark`, `solarized`, `github`, dan `mono`.

Di dalam TUI, tema dapat diganti melalui:

```text
ctrl+p → Ganti tema
```

Preview mengikuti pilihan, `enter` menerapkan tema, dan `esc` membatalkan.
Pilihan yang diterapkan disimpan ke field `theme` pada file konfigurasi aktif
(`config.json` secara default). Flag `--theme <nama>` tetap dapat digunakan
sebagai override untuk satu sesi — kecuali nilai `dark` (default flag), yang
tidak menimpa tema tersimpan dan tetap mengikuti field `theme` di config.

Keybind utama:

| Keybind | Fungsi |
|---|---|
| `ctrl+p` | Command palette |
| `ctrl+x` lalu `n` | Buka simbol baru |
| `ctrl+x` lalu `w` | Tutup tab |
| `ctrl+x` lalu `b` | Tampilkan/sembunyikan sidebar |
| `ctrl+x` lalu `r` | Refresh laporan |
| `ctrl+x` lalu `c` | Informasi cache |
| `ctrl+x` lalu `e` | Ekspor JSON |
| `ctrl+p` lalu `Supported (Traktir Kopi)` | Buka halaman Saweria di browser |
| `1` / `2` / `3` | Pindah profil Crypto / IDX / US |
| `ctrl+x` lalu `p` | Profil berikutnya (Crypto → IDX → US) |
| `ctrl+c` | Keluar |
| `?` | Bantuan |
| `tab` / `shift+tab` | Pindah tab simbol di profil aktif |
| `j` / `k` / `g` / `G` | Scroll laporan |

Keybind dapat di-override melalui objek `keys` di `config.json`. Nama aksi
yang valid beserta contoh lengkapnya tersedia di
[`config.json`](../config.json). Bantuan di dalam TUI selalu
menampilkan binding yang sedang aktif.
