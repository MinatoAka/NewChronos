// Package config memuat config.json dan menyediakan default yang aman.
//
// File konfigurasi bersifat opsional: kalau tidak ada, default dipakai. Nilai
// yang ada di file menimpa default per field, jadi config minimal tetap valid.
package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"time"

	"github.com/MinatoAka/NewChronos/internal/market"
)

// Profile adalah parameter indikator per jenis pasar.
type Profile struct {
	Name string
	// Symbols adalah daftar tab simbol yang tersimpan untuk profil ini
	// (profiles.<nama>.symbols di config.json). Tiap profil punya daftar
	// sendiri supaya tab Crypto/IDX/US tidak saling menimpa.
	Symbols               []string
	SMA                   []int
	EMAFast               int
	EMASlow               int
	SRWeeks               int
	SRTolerancePct        float64 // jarak minimum level dari harga (%)
	SRClusterTolerancePct float64 // lebar penggabungan swing berdekatan (%)
	ChartDays             int     // jumlah candle terakhir untuk grafik harga
	SeasonYears           int
	CacheTTL              time.Duration
}

// Config adalah konfigurasi runtime NewChronos.
type Config struct {
	CachePath   string
	Market      market.Market
	Symbols     []string
	Profile     string
	Profiles    map[string]Profile
	HTTPTimeout time.Duration
	HistoryDays int
	// Keys berisi override keybind TUI (aksi → nama tombol Bubble Tea).
	Keys map[string]string
	// Theme adalah nama tema TUI yang dipilih pengguna (disimpan di config.json).
	// Nilai kosong berarti pakai default "dark".
	Theme string
}

// rawConfig adalah bentuk JSON config.json. Tag omitempty menjaga Save tetap
// bersih: field kosong/nol tidak ditulis ulang ke file pengguna.
type rawConfig struct {
	Cache              string                `json:"cache,omitempty"`
	Market             string                `json:"market,omitempty"`
	Symbols            []string              `json:"symbols,omitempty"`
	Profile            string                `json:"profile,omitempty"`
	Theme              string                `json:"theme,omitempty"`
	HTTPTimeoutSeconds int                   `json:"http_timeout_seconds,omitempty"`
	HistoryDays        int                   `json:"history_days,omitempty"`
	Profiles           map[string]rawProfile `json:"profiles,omitempty"`
	Keys               map[string]string     `json:"keys,omitempty"`
}

type rawProfile struct {
	Symbols               []string `json:"symbols,omitempty"`
	SMA                   []int    `json:"sma,omitempty"`
	EMAFast               int      `json:"ema_fast,omitempty"`
	EMASlow               int      `json:"ema_slow,omitempty"`
	SRWeeks               int      `json:"sr_weeks,omitempty"`
	SRTolerancePct        float64  `json:"sr_tolerance_pct,omitempty"`
	SRClusterTolerancePct *float64 `json:"sr_cluster_tolerance_pct,omitempty"`
	ChartDays             int      `json:"chart_days,omitempty"`
	SeasonYears           int      `json:"season_years,omitempty"`
	CacheTTLMinutes       int      `json:"cache_ttl_minutes,omitempty"`
}

// Default mengembalikan konfigurasi v1. Profil stock dipakai saat market=idx.
func Default() *Config {
	return &Config{
		CachePath:   "cache.json",
		Market:      market.Crypto,
		Symbols:     market.DefaultSymbols(market.Crypto),
		Profile:     "crypto",
		HTTPTimeout: 20 * time.Second,
		HistoryDays: 5*365 + 30,
		Profiles: map[string]Profile{
			"crypto": {
				Name:                  "crypto",
				SMA:                   []int{20, 50, 200},
				EMAFast:               20,
				EMASlow:               50,
				SRWeeks:               52,
				SRTolerancePct:        2.0,
				SRClusterTolerancePct: 2.0,
				ChartDays:             90,
				SeasonYears:           5,
				CacheTTL:              5 * time.Minute,
			},
			"stock": {
				Name:                  "stock",
				SMA:                   []int{20, 50, 200},
				EMAFast:               20,
				EMASlow:               50,
				SRWeeks:               52,
				SRTolerancePct:        1.0,
				SRClusterTolerancePct: 1.0,
				ChartDays:             90,
				SeasonYears:           5,
				CacheTTL:              time.Hour,
			},
			"us": {
				Name:                  "us",
				SMA:                   []int{20, 50, 200},
				EMAFast:               20,
				EMASlow:               50,
				SRWeeks:               52,
				SRTolerancePct:        1.0,
				SRClusterTolerancePct: 1.0,
				ChartDays:             90,
				SeasonYears:           5,
				CacheTTL:              time.Hour,
			},
		},
	}
}

// Load membaca path (boleh tidak ada) lalu memvalidasi hasil gabungan.
func Load(path string) (*Config, error) {
	cfg := Default()
	var rawSymbols []string

	if path != "" {
		b, err := os.ReadFile(path)
		switch {
		case err == nil:
			var raw rawConfig
			if err := json.Unmarshal(b, &raw); err != nil {
				return nil, fmt.Errorf("%s: %w", path, err)
			}
			merge(cfg, raw)
			rawSymbols = raw.Symbols
			if raw.Market != "" {
				m, err := market.ParseMarket(raw.Market)
				if err != nil {
					return nil, fmt.Errorf("%s: %w", path, err)
				}
				cfg.Market = m
				// Pasar saham memakai default yang masuk akal kalau file hanya
				// menyebut market tanpa profil/simbol.
				if m == market.IDX || m == market.US {
					if raw.Profile == "" {
						cfg.Profile = defaultProfileName(m)
					}
					if len(raw.Symbols) == 0 {
						cfg.Symbols = market.DefaultSymbols(m)
					}
				}
			}
		case errors.Is(err, fs.ErrNotExist):
			// pakai default
		default:
			return nil, fmt.Errorf("%s: %w", path, err)
		}
	}

	// Daftar simbol kanonik hanya di profil masing-masing
	// (profiles.<profil>.symbols) untuk semua pasar. Top-level
	// "symbols" lama hanya fallback migrasi: dipakai kalau profil
	// pasar aktif belum punya daftar, dan hilang dari file saat
	// daftar profil itu disimpan oleh aplikasi.
	{
		activeName := defaultProfileName(cfg.Market)
		p, ok := cfg.Profiles[activeName]
		if !ok {
			p = cfg.Profiles["crypto"]
			p.Name = activeName
			p.Symbols = nil
		}
		switch {
		case len(p.Symbols) > 0:
			cfg.Symbols = append([]string(nil), p.Symbols...)
		case len(rawSymbols) > 0:
			cfg.Symbols = append([]string(nil), rawSymbols...)
			p.Symbols = append([]string(nil), rawSymbols...)
		default:
			cfg.Symbols = market.DefaultSymbols(cfg.Market)
			p.Symbols = append([]string(nil), cfg.Symbols...)
		}
		cfg.Profiles[activeName] = p
	}

	cfg.normalizeProfileForMarket()

	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return cfg, nil
}

// SymbolsFor mengembalikan daftar simbol tersimpan untuk satu pasar.
// Sumber kanoniknya daftar profilnya (profiles.<profil>.symbols)
// untuk semua pasar. Fallsback daftar aktif (Symbols) hanya dipakai
// saat profil itu kosong — di antaranya hasil migrasi top-level
// lama saat Load — sebelum jatuh ke bawaan kode.
func (c *Config) SymbolsFor(mkt market.Market) []string {
	if p, ok := c.Profiles[defaultProfileName(mkt)]; ok && len(p.Symbols) > 0 {
		return append([]string(nil), p.Symbols...)
	}
	if c.Market == mkt && len(c.Symbols) > 0 {
		return append([]string(nil), c.Symbols...)
	}
	return market.DefaultSymbols(mkt)
}

// UseMarket mengganti pasar untuk sesi ini saja. Daftar simbol pasar
// lama diingat ke profilnya lebih dulu, lalu Symbols diganti daftar
// tersimpan profil tujuan (atau bawaannya kalau belum pernah disimpan)
// supaya `--market idx` langsung berguna tanpa config baru.
func (c *Config) UseMarket(m market.Market) {
	if c.Market == m {
		c.normalizeProfileForMarket()
		return
	}
	target := c.SymbolsFor(m)
	if len(c.Symbols) > 0 {
		if c.Profiles == nil {
			c.Profiles = make(map[string]Profile)
		}
		oldName := defaultProfileName(c.Market)
		p, ok := c.Profiles[oldName]
		if !ok {
			p = Profile{Name: oldName}
		}
		p.Symbols = append([]string(nil), c.Symbols...)
		c.Profiles[oldName] = p
	}
	c.Market = m
	c.Profile = defaultProfileName(m)
	c.Symbols = target
}

// Active mengembalikan profil yang dipakai (sudah divalidasi).
func (c *Config) Active() Profile { return c.Profiles[c.Profile] }
