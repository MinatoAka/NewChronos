# NewChronos

Alat teknikal terminal untuk memetakan satu simbol saham atau kripto pada satu waktu.

Status: **M4 — SMA + EMA + cross + S&R mingguan + Seasonality aktif di atas data
Indodax nyata.** Tinggal M5 (polish).

- Antarmuka: TUI full-screen ala OpenCode (Go + Bubble Tea), plus mode `--plain`/`--json`.
- Data v1: candle harian Indodax lewat endpoint chart `tradingview/history_v2?tf=1D`.
- Indikator: SMA per profil, EMA cepat/lambat + tren, cross harga vs EMA dalam 5 candle terakhir, S&R dari swing high/low mingguan (lookback & toleransi per profil; lookback diperluas otomatis kalau R1/R2/S1/S2 belum lengkap; tiap level menampilkan jumlah sentuhan `disentuh Nx`), dan Seasonality bulanan 5 tahun (mean, median, winrate, n, bar dua arah, insight paling cuan/rugi/konsisten); hasil dari `chronos-calc/v2` dengan degradasi per blok.
- Cache: `cache.json` ber-TTL (kripto 5 menit), prune 7 hari, mode stale saat sumber gagal. Tanpa database.
- Saham (FT Markets / Nasdaq) fase 2.
- Tanpa screening, backtest, atau sinyal trading.

## Coba

```bash
go run ./cmd/newchronos                 # TUI, tab BTC/ETH/SOL dari Indodax
go run ./cmd/newchronos btc --plain     # laporan teks
go run ./cmd/newchronos btc --json      # laporan JSON
go run ./cmd/newchronos btc --ascii     # border/chart ASCII
go run ./cmd/newchronos btc --refresh   # paksa ambil ulang, abaikan cache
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

## Keybind TUI

`ctrl+p` palette, `ctrl+x` leader (`n` tab baru, `w` tutup, `b` sidebar,
`r` refresh, `c` status cache, `e` ekspor JSON, `q` keluar), `?` bantuan,
`tab`/`shift+tab` pindah tab.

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
M3 S&R mingguan → **M4 Seasonality (selesai)** → M5 polish; fase 2 saham.
