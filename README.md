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
> Versi 0.2.19 mendukung kripto dengan quote **IDR** dan **USDT** melalui
> Indodax, plus saham lokal **IDX** dan saham **US**/ticker Yahoo universal
> melalui Yahoo Finance dengan adjusted close. Sidebar TUI juga
> menampilkan sysinfo mini ala neofetch (OS, RAM, CPU, uptime).

## Mulai Cepat

Persyaratan: Go 1.27.3+ untuk build dari source, koneksi internet untuk
mengambil data, dan TTY untuk mode TUI (tanpa TTY aplikasi memakai plain).
Tidak dibutuhkan API key.

```bash
git clone https://github.com/MinatoAka/NewChronos.git
cd NewChronos
go build -o chronos ./cmd/newchronos

./chronos                 # TUI dengan simbol dari config
./chronos BTC --plain     # laporan teks satu simbol
./chronos --help          # semua flag
```

Build ramping — disarankan di Termux/HP: biner ±8,8MB dari ±13MB,
tanpa mengubah perilaku:

```bash
go build -trimpath -ldflags="-s -w" -o chronos ./cmd/newchronos
```

## Fitur

- **TUI interaktif** dengan tab profil Crypto/IDX/US, tab simbol, sidebar,
  command palette, bantuan, dan toast.
- **Cari simbol dari nama** — prompt “Buka simbol…” menyarankan katalog
  sesuai profil; ketik `bca`, `apple`, atau `s&p`, tidak perlu hafal ticker.
- **Nama resmi di laporan** — judul laporan memakai nama Yahoo
  (mis. `PT Bank Central Asia Tbk (BBCA)`); header atas tetap symbol.
- **Grafik & indikator** — chart braille, SMA, EMA + tren/cross, support &
  resistance mingguan, dan seasonality bulanan dengan winrate.
- **Sidebar lengkap** — sparkline tren dan sysinfo mini (OS, RAM, CPU, uptime).
- **10 tema dan keybind kustom** melalui command palette dan `config.json`.
- **Output fleksibel** — TUI, plain text, JSON, CSV, dan mode ASCII.
- **Traktir kopi** — dukung pengembang lewat Saweria dari command palette
  (item *Supported (Traktir Kopi)*), langsung dibuka di browser.
- **Cache lokal tanpa database**, dengan fallback stale bila sumber gagal.

NewChronos bukan screener, backtester, atau pemberi sinyal beli/jual —
ia alat bantu membaca konteks teknikal dari data historis.

## Contoh Output

```text
BTC/IDR
indodax · profil crypto 20/50/200 · ema 20/50 · cache 3m · adjusted no · 11 Des 2026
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
```

Contoh lengkap (termasuk S&R dan seasonality): [docs/contoh-output.md](docs/contoh-output.md).

## Dokumentasi

| Kebutuhan | Dokumen |
|---|---|
| Cara pakai, mode output, TUI, tema & keybind | [Panduan](docs/panduan.md) |
| Field config, sumber data, dan cache | [Konfigurasi](docs/konfigurasi.md) |
| Contoh output plain lengkap | [Contoh Output](docs/contoh-output.md) |

Konfigurasi bersifat opsional: repo menyertakan `config.json` siap pakai
(tanpa kredensial). Detail field dan default ada di
[dokumentasi konfigurasi](docs/konfigurasi.md).

## Struktur Proyek

```text
NewChronos/
├── cmd/newchronos/       # Entrypoint CLI dan pemilihan mode output
├── internal/
│   ├── cache/            # cache.json, TTL, pruning, dan mode stale
│   ├── config/           # Loading, merge, save, dan validasi config.json
│   ├── job/              # Penggabungan sumber/cache menjadi report
│   ├── keymap/           # Definisi dan validasi keybind TUI
│   ├── market/           # Parsing simbol dan profil pasar
│   ├── render/           # Renderer per modul (indikator, S&R, seasonality, chart), CSV, sparkline
│   ├── report/           # Model laporan dan formatting
│   ├── source/           # Adapter data Indodax dan Yahoo universal
│   ├── technical/        # SMA, EMA, cross, S&R, dan seasonality
│   ├── tui/              # Antarmuka Bubble Tea (app, views, sidebar, keys, tabs, prompts)
│   └── version/          # Versi rilis aplikasi
├── docs/                 # Panduan, konfigurasi, dan contoh output
├── .github/              # Workflow CI, template issue/PR, CODEOWNERS, funding
├── config.json           # Konfigurasi utama siap pakai (tanpa kredensial)
├── CODE_OF_CONDUCT.md    # Kode etik komunitas
├── CONTRIBUTING.md       # Panduan kontribusi
├── SECURITY.md           # Kebijakan keamanan
├── .gitignore
└── README.md
```

## Pengembangan

```bash
gofmt -l .
go vet ./...
go test ./...
go test ./internal/cache -run '^$' -bench 'Benchmark(Open|Put|PutUnchanged)$' -benchtime=3x
```

Seluruh test berjalan offline (`httptest` + cache sementara), tanpa API key
dan tanpa memanggil jaringan nyata. Suite saat ini mencakup 200 fungsi test
(232 kasus termasuk subtest) di 11 package.

## Komunitas

Diskusi, issue, dan pull request mengikuti [Kode Etik Komunitas](CODE_OF_CONDUCT.md)
kami — singkatnya: bersikap ramah, kritik yang membangun, dan jangan
membagikan kredensial/info pribadi siapa pun. Cara berkontribusi ada di
[Panduan Kontribusi](CONTRIBUTING.md), dan kerentanan keamanan
dilaporkan secara privat sesuai [Kebijakan Keamanan](SECURITY.md).

## Lisensi

NewChronos dilisensikan di bawah [MIT License](LICENSE).

Copyright (c) 2026 AKa.
