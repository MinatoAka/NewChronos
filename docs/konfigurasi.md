# Konfigurasi NewChronos

Kembali ke [README](../README.md) · Cara pakai: [docs/panduan.md](panduan.md)

## Konfigurasi

Konfigurasi bersifat opsional. Repo menyertakan `config.json` siap pakai
(tanpa kredensial apa pun) yang bisa langsung diubah. Tanpa file tersebut,
NewChronos menggunakan default berikut:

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

Untuk menggunakan file kustom, salin `config.json` lalu arahkan aplikasinya:

```bash
cp config.json configku.json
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
