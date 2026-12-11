# NewChronos

Alat teknikal terminal untuk memetakan satu simbol saham atau kripto pada satu waktu.

Status: **M5 — v1 selesai.** SMA + EMA + cross + S&R mingguan + Seasonality aktif
di atas data Indodax nyata.

- Antarmuka: TUI full-screen ala OpenCode (Go + Bubble Tea), plus mode `--plain`/`--json`/`--csv`. Sidebar kanan menampilkan versi dan credit `AKa Project™` di bagian paling bawah.
- Tema: registry 10 varian (Tokyo Night, Light, Catppuccin, Gruvbox, Nord, Dracula,
  One Dark, Solarized, GitHub, Monochrome) dengan picker preview langsung di
  `ctrl+p → Ganti tema…` (pilihan tersimpan otomatis ke `config.json`); keybind bisa di-override lewat `config.json`; toast
  untuk notifikasi; scroll roda mouse opsional (`--mouse`).
- Data v1: candle harian Indodax lewat endpoint chart `tradingview/history_v2?tf=1D`.
- Indikator: SMA per profil, EMA cepat/lambat + tren, cross harga vs EMA dalam 5 candle terakhir, S&R dari swing high/low mingguan (lookback ketat `sr_weeks` & toleransi per profil; kalau satu sisi belum punya dua level, yang ada saja yang tampil; tiap level menampilkan jumlah sentuhan `disentuh Nx`), dan Seasonality bulanan 5 tahun (mean, median, winrate, n, bar dua arah, insight paling cuan/rugi/konsisten); hasil dari `chronos-calc/v2` dengan degradasi per blok.
- Grafik harga: garis close `chart_days` candle terakhir (default 90, bisa diubah di config atau `--chart-days`) dalam braille halus, EMA cepat/lambat sebagai titik putus-putus, sumbu Y ringkas (`rb`/`jt`/`M`), tanggal awal/akhir, dan fallback plot sel ASCII di mode `--ascii`. Sidebar menampilkan sparkline tren mini garis braille di samping tiap simbol.
- Cache: `cache.json` ber-TTL (kripto 5 menit), prune 7 hari, mode stale saat sumber gagal (di TUI ditandai ⚠ + toast). Tanpa database.
- Saham (FT Markets / Nasdaq) fase 2.
- Tanpa screening, backtest, atau sinyal trading.

## Coba

```bash
go run ./cmd/newchronos                 # TUI, tab BTC/ETH/SOL dari Indodax
go run ./cmd/newchronos btc --plain     # laporan teks
go run ./cmd/newchronos btc --json      # laporan JSON
go run ./cmd/newchronos btc --csv       # laporan CSV (siap spreadsheet)
go run ./cmd/newchronos btc --ascii     # border/chart ASCII
go run ./cmd/newchronos btc --refresh   # paksa ambil ulang, abaikan cache
go run ./cmd/newchronos --list-themes   # daftar nama tema
go run ./cmd/newchronos --theme nord    # mulai dengan tema Nord
go run ./cmd/newchronos --mouse         # scroll roda mouse di TUI
```

Tanpa TTY, mode TUI otomatis jatuh ke plain. Cache ditulis di `cache.json` pada
direktori kerja (bisa ditimpa dengan `--cache PATH`).

## Konfigurasi (opsional)

Tanpa `config.json`, default dipakai: simbol `BTC/IDR ETH/IDR SOL/IDR`, profil
`crypto 20/50/200`, TTL 5 menit, history 5 tahun. File dibaca dari `config.json`
di direktori kerja (bisa diganti dengan `--config PATH`). Contoh:

```json
{
  "cache": "cache.json",
  "symbols": ["BTC/IDR", "ETH/IDR"],
  "profile": "crypto",
  "history_days": 1855,
  "keys": {
    "leader": "ctrl+x",
    "palette": "ctrl+p",
    "next_tab": "tab",
    "prev_tab": "shift+tab"
  },
  "profiles": {
    "crypto": {
      "sma": [20, 50, 200],
      "ema_fast": 20,
      "ema_slow": 50,
      "sr_weeks": 52,
      "sr_tolerance_pct": 2.0,
      "sr_cluster_tolerance_pct": 2.0,
      "season_years": 5,
      "cache_ttl_minutes": 5
    }
  }
}
```

Field yang tidak disebut memakai default. File divalidasi saat start; simbol
non-IDR, profil yang tidak masuk akal, dan nilai toleransi di bawah 1% ditolak.
`sr_tolerance_pct` adalah jarak minimum level dari harga; sedangkan
`sr_cluster_tolerance_pct` adalah lebar penggabungan swing yang berdekatan.
Kalau `sr_cluster_tolerance_pct` tidak diisi, nilainya mengikuti
`sr_tolerance_pct`. Salin [`config.example.json`](config.example.json) ke
`config.json` lalu sesuaikan.

Objek `keys` opsional berisi override keybind TUI. Nama aksi yang valid:
`leader`, `palette`, `help`, `quit`, `next_tab`, `prev_tab`, `open`, `close`,
`sidebar`, `refresh`, `cache`, `export`, `focus_left`, `focus_right`. Nilainya
nama tombol Bubble Tea (`ctrl+x`, `shift+tab`, `?`, `left`, …). Override
mengganti seluruh alias aksi tersebut.

## Keybind TUI

`ctrl+p` palette (termasuk **Ganti tema…** dengan preview), `ctrl+x` leader
(`n` tab baru, `w` tutup, `b` sidebar, `r` refresh, `c` status cache, `e` ekspor
JSON, `q` keluar), `?` bantuan, `tab`/`shift+tab` pindah tab. Semua tombol di
atas bisa diganti lewat `keys`; bantuan di dalam TUI selalu menampilkan binding
yang aktif.

## Verifikasi

```bash
gofmt -l .
go vet ./...
go test ./...
```

Tes memakai `httptest`/cache sementara; tidak butuh API key dan tidak memanggil
jaringan nyata. (`go test -race` tidak jalan di lingkungan ini: ThreadSanitizer
tidak mendukung VMA range.)

Rencana milestone ada di [`docs/blueprint.md`](docs/blueprint.md) §9:
M0 skeleton → M1 Indodax + cache + plain → M2 SMA/EMA/cross →
M3 S&R mingguan → M4 Seasonality → **M5 polish (selesai, v1)**; fase 2 saham.
