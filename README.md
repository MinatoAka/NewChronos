<p align="center">
  <a href="https://go.dev/"><img src="https://img.shields.io/badge/Go-1.27.3%2B-00ADD8?style=for-the-badge&logo=go&logoColor=white" alt="Go 1.27.3+"></a>
  <a href="https://github.com/MinatoAka/NewChronos/actions/workflows/ci.yml"><img src="https://github.com/MinatoAka/NewChronos/actions/workflows/ci.yml/badge.svg" alt="Status CI"></a>
  <a href="https://github.com/MinatoAka/NewChronos/tags"><img src="https://img.shields.io/github/v/tag/MinatoAka/NewChronos?style=for-the-badge" alt="Tag terbaru"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/License-MIT-blue?style=for-the-badge" alt="Lisensi MIT"></a>
  <img src="https://img.shields.io/badge/Platform-Linux%20%7C%20Android-lightgrey?style=for-the-badge" alt="Linux dan Android (Termux)">
  <img src="https://img.shields.io/badge/TUI-Bubble_Tea-black?style=for-the-badge" alt="Dibangun dengan Bubble Tea">
  <a href="https://saweria.co/AKaAturDompet"><img src="https://img.shields.io/badge/Support-Saweria-FF5722?style=for-the-badge&logo=buy-me-a-coffee&logoColor=white" alt="Dukung via Saweria"></a>
</p>

# NewChronos

NewChronos adalah aplikasi terminal berbasis Go untuk memetakan satu simbol
kripto (Indodax) atau satu saham lewat Yahoo Finance (IDX, US, dan ticker
Yahoo universal lain) dalam satu tampilan: grafik harga, SMA, EMA dan cross,
support/resistance mingguan, serta seasonality bulanan.

> [!NOTE]
> Versi 0.2.11 mendukung kripto dengan quote **IDR** dan **USDT** melalui
> Indodax, plus saham lokal **IDX** dan saham **US**/ticker Yahoo universal
> melalui Yahoo Finance dengan adjusted close. Sidebar TUI juga
> menampilkan sysinfo mini ala neofetch (OS, RAM, CPU, uptime).

## Fitur

- **TUI interaktif** ala OpenCode dengan tab profil Crypto/IDX/US, tab simbol
  di dalamnya, sidebar, command palette, bantuan, toast, dan scroll roda mouse
  opsional.
- **Grafik harga braille** untuk close `chart_days` candle terakhir, dilengkapi
  overlay EMA cepat/lambat dan sumbu harga ringkas.
- **Indikator teknikal** SMA per profil, EMA cepat/lambat beserta tren, dan
  cross harga terhadap EMA pada lima candle terakhir.
- **Support & resistance mingguan** dari swing high/low dengan lookback ketat
  sesuai `sr_weeks`, toleransi yang dapat dikonfigurasi, jarak dari harga, dan
  jumlah sentuhan setiap level.
- **Seasonality bulanan** berdasarkan mean, median, win rate, dan jumlah data
  per bulan, lengkap dengan insight bulan terbaik, terburuk, dan paling
  konsisten. Winrate tiap bulan tampil sebagai lencana braille: porsi kalah
  mengisi dinding kiri dengan merah, porsi menang mengisi dinding kanan
  dengan hijau, sisa sel abu-abu, dan angka winrate duduk di tengah. Saat
  sidebar aktif, lencana dan grafik seasonality disembunyikan, lalu
  tabelnya tampil sebagai teks rata kolom lengkap dengan kolom win.
- **Sparkline tren mini** di samping setiap simbol pada sidebar TUI.
- **Sysinfo mini ala neofetch** di kaki sidebar: OS, bar RAM `▰▰▱▱`
  (persen usage + total), CPU proses/sistem, dan uptime — dibaca lokal
  dari `/proc`/`syscall` tiap detik, tanpa library tambahan.
- **10 tema bawaan** dengan preview langsung melalui command palette. Pilihan
  tema tersimpan ke `config.json`.
- **Keybind dapat di-customize** melalui `config.json`.
- **Format harga sadar quote**: IDR memakai `rb/jt/M`, sedangkan USDT memakai
  `K/M` dengan desimal adaptif untuk koin murah. Saham IDX memakai ribuan
  biasa agar dekat dengan cara broker menampilkan harga.
- **Saham IDX**: ticker polos (`BBCA`), sufiks Yahoo (`BBCA.JK`), atau
  `TLKM:JKT` diterima; profil `stock` dan data adjusted close dipakai.
- **Yahoo universal**: batasan pasar adapter Yahoo dilepas — saham US
  (`AAPL`, `$MSFT`, `BRK-B`, `NVDA:NASDAQ`) dan ticker Yahoo lain (`^GSPC`,
  `^DJI`, `^IXIC`, `0700.HK`, `EURUSD=X`) di profil `us` dikirim apa adanya
  ke endpoint chart yang sama. Indeks boleh juga ditulis dalam bentuk URL
  browser (`%5EDJI`, `%5EIXIC`, `%5EGSPC`).
- **Output fleksibel**, yaitu TUI, plain text, JSON, CSV, dan mode ASCII.
- **Cache lokal tanpa database**, lengkap dengan mode stale apabila sumber
  data gagal diakses.
- Setiap blok laporan dapat mengalami degradasi secara mandiri apabila data
  belum mencukupi, tanpa menggagalkan blok lainnya.

NewChronos bukan screener, backtester, atau pemberi sinyal beli/jual. Aplikasi
ini dirancang sebagai alat bantu membaca konteks teknikal dari data historis.

## Contoh Output

Contoh output plain lengkap untuk BTC/IDR (angka mengikuti data pasar saat contoh dibuat):

```text
BTC/IDR
indodax · profil crypto 20/50/200 · ema 20/50 · cache 3m · adjusted tidak · 11 Des 2026
859.782.000  (-0,6%)

Chart · 90 candle
13 Sep 2026 – 11 Des 2026 · ● close · ema20 + ema50
  1,54 M ┤       ⢀⠏⠉⠒⠒⠤⠒⠒⠤⡤⠤⡒⠒⡒⠉⠍⠉⠦⣀⠤⠤⠤⣀⠤⣀⣄⣀⣄⣀⠤⠤⠖⠤⣄⣀⣄⣀⣀⠤⡀ ⡀ ⡀ ⣀
         │⣀⠤⣀⣀⣀⠖⠍⠉⠄ ⡂ ⡁ ⠅ ⠄ ⠄ ⠂ ⠂ ⠂ ⠁ ⠁ ⠁ ⠁ ⠁ ⠁ ⠁ ⠁ ⠁ ⠁ ⠉⠉⠓⠉⠓⠒⠉⠦⠥⠤⣁⣀⠃⣀⠂ ⡂ ⠄ ⠄ ⡀
         │⠂ ⠂ ⠂ ⠁ ⠁                                                 ⠉ ⠓⣄  ⠁ ⠂ ⠄ ⡁ ⠁ ⠂ ⠂ ⠄ ⠄ ⡀
         │                                                              ⠓⠒⠒⠒⠤⣀  ⣀⣀⠁ ⠂ ⠂ ⠄ ⠄   ⠁ ⠂ ⠄
         │                                                                    ⠓⠉  ⠉⠉⠉⠉⠉⠉⠉⠉⠲⡀⠁ ⠄ ⡀
         │                                                                                 ⠳⡀    ⣤⠁
802,5 jt ┤                                                                                  ⠙⣄⠖⠉⠉ ⠓⠒
         └──────────────────────────────────────────────────────────────────────────────────────────
          13 Sep 2026                                                                    11 Des 2026

SMA 20  1.005.985.100 ↓   50  1.203.298.180 ↓   200  1.256.988.095 ↓
EMA 20  990.234.687   50  1.142.648.918   tren Bearish
Cross — (tidak ada cross fresh)

S&R mingguan · 52 minggu · tol 1,0% · cluster 2,0%
  1.290.198.000  R2  ·····················●  +50,1%  disentuh 1x
  1.196.216.000  R1  ·················●····  +39,1%  disentuh 2x
    859.782.000  ▸   ···◆··················  harga
    776.398.000  S1  ●·····················  -9,7%   disentuh 1x

Seasonality · 5 tahun · 60 bulan
Mar  ⡇⡇⡇⡇⡇⡇⡇⣿⣿⡀80%⢀⣿⣿⣿⣿⣿⣿⣿⡇⡇  μ +9,2%  m  +6,8%  n=5
Okt  ⡇⡇⡇⡇⡇⣿⣿⣿⣿⡀60%⢀⣿⣿⣿⣿⣿⡇⡇⡇⡇  μ +9,0%  m  +8,0%  n=5
Jul  ⡇⡇⡇⡇⡇⡇⡇⣿⣿⡀80%⢀⣿⣿⣿⣿⣿⣿⣿⡇⡇  μ +6,7%  m  +7,3%  n=5
Feb  ⡇⡇⡇⡇⡇⣿⣿⣿⣿⡀60%⢀⣿⣿⣿⣿⣿⡇⡇⡇⡇  μ +4,7%  m  +2,2%  n=5
Sep  ⡇⡇⡇⡇⡇⡇⡇⣿⣿⡀80%⢀⣿⣿⣿⣿⣿⣿⣿⡇⡇  μ +4,7%  m  +5,1%  n=5
Jan  ⡇⡇⡇⡇⡇⣿⣿⣿⣿⡀60%⢀⣿⣿⣿⣿⣿⡇⡇⡇⡇  μ +3,7%  m  +1,7%  n=5
Apr  ⡇⡇⡇⡇⡇⣿⣿⣿⣿⡀60%⢀⣿⣿⣿⣿⣿⡇⡇⡇⡇  μ +0,3%  m  +0,8%  n=5
Mei  ⡇⡇⡇⡇⣿⣿⣿⣿⣿⡀40%⢀⣿⣿⣿⣿⡇⡇⡇⡇⡇  μ -0,4%  m  -0,9%  n=5
Des  ⡇⡇⡇⡇⣿⣿⣿⣿⣿⡀40%⢀⣿⣿⣿⣿⡇⡇⡇⡇⡇  μ -2,2%  m  -2,6%  n=5
Nov  ⡇⡇⡇⡇⣿⣿⣿⣿⣿⡀40%⢀⣿⣿⣿⣿⡇⡇⡇⡇⡇  μ -2,2%  m -16,2%  n=5
Agu  ⡇⡇⣿⣿⣿⣿⣿⣿⣿⡀20%⢀⣿⣿⡇⡇⡇⡇⡇⡇⡇  μ -4,2%  m  -9,6%  n=5
Jun  ⡇⡇⡇⡇⣿⣿⣿⣿⣿⡀40%⢀⣿⣿⣿⣿⡇⡇⡇⡇⡇  μ -9,8%  m  -6,5%  n=5

      ⢠⣤⣤⣀     
      ⠸⠿⣿⣿⣷⣄   
⢠⣀⡀      ⠹⣿⣿⡆    • Paling cuan (mean): Mar (+9,2%)
⢸⣿⣿  80%  ⣿⣿⡇    • Paling rugi (mean): Jun (-9,8%)
⠸⣿⣿⣆     ⣰⣿⣿⠇    • Paling konsisten (winrate): Mar (80%)
 ⠙⢿⣿⣿⣶⣶⣶⣿⣿⡿⠋   
   ⠉⠛⠛⠛⠛⠛⠉     

catatan:
  - 1856 candle harian · 2021-11-12 → 2026-12-11
  - candle hari ini masih berjalan
  - S&R: 52 minggu terakhir hanya punya 2 resistance dan 1 support
```

## Persyaratan

- Go 1.27.3 atau lebih baru untuk membangun dari source.
- Koneksi internet saat mengambil atau memperbarui data dari Indodax.
- TTY untuk mode TUI. Tanpa TTY, aplikasi otomatis menggunakan mode plain.

Tidak dibutuhkan API key.

## Instalasi dan Menjalankan

Kloning repository lalu bangun binary:

```bash
git clone https://github.com/MinatoAka/NewChronos.git
cd NewChronos
go build ./cmd/newchronos
```

Jalankan TUI dengan simbol default dari konfigurasi:

```bash
./newchronos
```

Buka satu simbol tertentu:

```bash
./newchronos btc
./newchronos eth/idr
```

Untuk pengembangan tanpa build terpisah:

```bash
go run ./cmd/newchronos btc --plain
```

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

## Konfigurasi

Konfigurasi bersifat opsional. Repo menyertakan `config.example.json`
siap pakai (tanpa kredensial apa pun); salin menjadi `config.json` bila
ingin menggunakannya — file lokal itu diabaikan Git. Tanpa file
tersebut, NewChronos menggunakan default berikut:

- Simbol: `BTC/IDR`, `ETH/IDR`, dan `SOL/IDR`
- Profil: `crypto`
- Periode SMA: `20`, `50`, `200`
- EMA cepat/lambat: `20/50`
- Grafik harga: 90 candle
- Riwayat data: 1.855 hari
- Cache TTL kripto: 5 menit

Untuk sesi saham lokal, tambahkan `"market": "idx"` atau jalankan dengan
`--market idx`. Tanpa `profile` dan `symbols` eksplisit, profil `stock` dan
saham bawaan `BBCA.JK`, `BBRI.JK`, `TLKM.JK` dipakai. Untuk saham US/Yahoo
universal gunakan `"market": "us"` atau `--market us`; profil `us` dan saham
bawaan `AAPL`, `MSFT`, `NVDA` dipakai.

Untuk menggunakan file kustom, salin `config.example.json` lalu arahkan aplikasinya:

```bash
cp config.example.json configku.json
./chronos --config configku.json
```

Contoh konfigurasi singkat:

```json
{
  "symbols": ["BTC/IDR", "ETH/IDR"],
  "profile": "crypto",
  "theme": "nord",
  "history_days": 1855,
  "profiles": {
    "crypto": {
      "sma": [20, 50, 200],
      "ema_fast": 20,
      "ema_slow": 50,
      "sr_weeks": 52,
      "sr_tolerance_pct": 1.0,
      "sr_cluster_tolerance_pct": 2.0,
      "chart_days": 90,
      "season_years": 5,
      "cache_ttl_minutes": 5
    }
  }
}
```

### Field Konfigurasi

| Field | Keterangan |
|---|---|
| `cache` | Lokasi file cache, default `cache.json` |
| `market` | `crypto` (default), `idx` untuk saham lokal, atau `us` untuk Yahoo universal |
| `symbols` | Daftar simbol tab; dibuka/ditutup dari TUI ikut diperbarui |
| `profile` | Profil aktif yang digunakan |
| `theme` | Tema awal; diperbarui otomatis saat tema dipilih dari TUI |
| `http_timeout_seconds` | Timeout request data |
| `history_days` | Jumlah hari candle harian yang diambil |
| `keys` | Override keybind TUI |

Field di dalam profil:

| Field | Keterangan |
|---|---|
| `sma` | Daftar periode SMA, harus menaik dan unik |
| `ema_fast`, `ema_slow` | Periode EMA cepat dan lambat |
| `sr_weeks` | Jumlah minggu terakhir untuk menghitung S&R secara ketat |
| `sr_tolerance_pct` | Jarak minimum level S&R dari harga saat ini (`1–20`) |
| `sr_cluster_tolerance_pct` | Lebar clustering swing berdekatan (`1–20`) |
| `chart_days` | Jumlah candle pada grafik harga (`10–365`, default `90`) |
| `season_years` | Jumlah tahun data untuk seasonality |
| `cache_ttl_minutes` | Masa segar cache per profil |

Jika `sr_cluster_tolerance_pct` tidak diisi, nilainya mengikuti
`sr_tolerance_pct`.

File konfigurasi divalidasi saat aplikasi dimulai. Pada pasar kripto, simbol
harus berupa pasangan **IDR atau USDT** yang valid — format `BTC`, `BTCIDR`,
`BTC/IDR`, `BTCUSDT`, maupun `BTC/USDT` diterima. Quote `USDC`/`USD` ditolak
karena Indodax tidak menyediakan candle-nya (pair IDR seperti `USDC/IDR`
tetap bisa). Pada pasar `idx`, format `BBCA`, `BBCA.JK`, dan `TLKM:JKT`
diterima. Pada pasar `us`, ticker Yahoo apa adanya diterima — saham US
(`AAPL`, `BRK-B`), indeks (`^GSPC`, `^DJI`, `^IXIC`; bentuk URL `%5EIXIC`
juga diterima), bursa lain (`0700.HK`), sampai forex (`EURUSD=X`) — karena
adapter Yahoo tidak lagi membatasi pasar. Simbol dari
pasar lain harus sesuai dengan field `market`.
Periode EMA harus masuk akal, toleransi berada pada rentang yang valid, dan
`history_days` harus cukup untuk perhitungan seasonality.

### Sumber Data dan Cache

NewChronos mengambil candle harian dari sumber sesuai pasar, kemudian
menyimpannya di `cache.json`:

- Kripto: Indodax melalui endpoint chart `tradingview/history_v2?tf=1D`.
- Transport HTTP kedua sumber memakai [`myhttp`](https://github.com/MinatoAka/myhttp)
  dengan User-Agent browser yang mengikuti platform tempat aplikasi
  berjalan (Android di Termux, Linux/Windows/Mac, iOS), versinya
  dinormalkan ke build Chrome stabil terkini per platform; retry error
  jaringan, HTTP 429, dan 5xx ditangani transport tersebut. Resolusi DNS
  juga lewat transport yang sama: DoH (Cloudflare) default menyala, dengan
  fallback ke resolver sistem bila DoH gagal atau diblokir jaringan.
  Khusus Yahoo, request lewat mode browser myhttp (`myhttp/browser`): profile
  browser sesuai platform lengkap dengan Client Hints dan session
  cookie yang persisten antar-request.
- Saham IDX/US dan ticker Yahoo lain: Yahoo Finance tanpa API key
  (`v8/finance/chart`), dengan adjusted close supaya split dan dividen tidak
  memutus grafik. Host `query2` dicoba otomatis bila `query1` menolak
  request. Adapter Yahoo bersifat universal: `Native` dikirim apa adanya
  tanpa menyaring pasar.

> [!WARNING]
> Endpoint chart Yahoo di atas sifatnya **publik dan tidak resmi** — bukan
> API resmi dengan jaminan ketersediaan. Yahoo bisa sewaktu-waktu
> membatasi, mengubah, atau menutupnya tanpa pemberitahuan. Kalau data
> saham lagi tidak bisa diambil, itu kemungkinan besar karena endpointnya,
> bukan bug NewChronos. Cache tetap dipakai sebagai fallback stale bila
> tersedia.

Perilaku cache:

- Data yang masih berada dalam TTL profil digunakan tanpa request baru.
- `--refresh` mengabaikan cache segar dan mengambil data baru.
- Jika sumber gagal tetapi cache tersedia, cache lama digunakan dan ditandai
  sebagai stale.
- Entri cache lama dipangkas setelah tujuh hari.
- Di TUI, data stale ditandai dengan `⚠` pada sidebar dan toast notifikasi.

Tidak ada database yang digunakan.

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
| `1` / `2` / `3` | Pindah profil Crypto / IDX / US |
| `ctrl+x` lalu `p` | Profil berikutnya (Crypto → IDX → US) |
| `ctrl+c` | Keluar |
| `?` | Bantuan |
| `tab` / `shift+tab` | Pindah tab simbol di profil aktif |
| `j` / `k` / `g` / `G` | Scroll laporan |

Keybind dapat di-override melalui objek `keys` di `config.json`. Nama aksi
yang valid beserta contoh lengkapnya tersedia di
[`config.example.json`](config.example.json). Bantuan di dalam TUI selalu
menampilkan binding yang sedang aktif.

## Struktur Proyek

```text
NewChronos/
├── cmd/newchronos/       # Entrypoint CLI dan pemilihan mode output
├── internal/
│   ├── cache/            # cache.json, TTL, pruning, dan mode stale
│   ├── config/           # Loading, merge, dan validasi config.json
│   ├── job/              # Penggabungan sumber/cache menjadi report
│   ├── keymap/           # Definisi dan validasi keybind TUI
│   ├── market/           # Parsing simbol dan profil pasar
│   ├── render/           # Renderer plain, CSV, grafik, dan sparkline
│   ├── report/           # Model laporan dan formatting
│   ├── source/           # Adapter data Indodax dan Yahoo universal
│   ├── technical/        # SMA, EMA, cross, S&R, dan seasonality
│   ├── tui/              # Antarmuka Bubble Tea
│   └── version/          # Versi rilis aplikasi
├── config.example.json   # Contoh konfigurasi siap salin (tanpa kredensial)
├── .gitignore            # Mengabaikan config.json/cache lokal pengguna
└── README.md
```

## Pengembangan

Jalankan pemeriksaan berikut dari root repository:

```bash
gofmt -l .
go vet ./...
go test ./...
```

Seluruh test berjalan secara offline menggunakan `httptest` dan cache
sementara. Test tidak membutuhkan API key dan tidak memanggil jaringan nyata.

## Lisensi

NewChronos dilisensikan di bawah [MIT License](LICENSE).

Copyright (c) 2026 AKa.
