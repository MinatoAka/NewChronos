// Package config memuat config.json dan menyediakan default yang aman.
package config

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/MinatoAka/NewChronos/internal/keymap"
	"github.com/MinatoAka/NewChronos/internal/market"
)

// defaultProfileName adalah profil bawaan untuk satu pasar.
func defaultProfileName(m market.Market) string {
	switch m {
	case market.IDX:
		return "stock"
	case market.US:
		return "us"
	default:
		return "crypto"
	}
}

// normalizeProfileForMarket membetulkan profil bawaan lawan pasar yang sering
// tertinggal saat config lama ditambah field market (mis. market=idx tapi
// profile masih "crypto"). Profil kustom dengan nama lain tidak disentuh.
func (c *Config) normalizeProfileForMarket() {
	want := defaultProfileName(c.Market)
	switch c.Profile {
	case "crypto", "stock", "us":
		c.Profile = want
	}
}

// sameSymbol membandingkan dua simbol kripto setelah dinormalisasi, sehingga
// "btc", "BTC/IDR", dan "BTCIDR" dianggap sama.
func sameSymbol(a, b string) bool {
	return sameSymbolFor(market.Crypto, a, b)
}

// sameSymbolFor membandingkan dua simbol pada pasar yang sama. Kalau salah
// satunya tidak bisa diparse, perbandingan jatuh ke teks tanpa beda huruf.
func sameSymbolFor(mkt market.Market, a, b string) bool {
	pa, errA := market.ParseFor(mkt, a)
	pb, errB := market.ParseFor(mkt, b)
	if errA != nil || errB != nil {
		return strings.EqualFold(strings.TrimSpace(a), strings.TrimSpace(b))
	}
	return pa.Native == pb.Native
}
func merge(cfg *Config, raw rawConfig) {
	if raw.Cache != "" {
		cfg.CachePath = raw.Cache
	}
	if len(raw.Symbols) > 0 {
		cfg.Symbols = raw.Symbols
	}
	if raw.Profile != "" {
		cfg.Profile = raw.Profile
	}
	if raw.HTTPTimeoutSeconds > 0 {
		cfg.HTTPTimeout = time.Duration(raw.HTTPTimeoutSeconds) * time.Second
	}
	if raw.HistoryDays > 0 {
		cfg.HistoryDays = raw.HistoryDays
	}
	if raw.Theme != "" {
		cfg.Theme = raw.Theme
	}
	if len(raw.Keys) > 0 {
		cfg.Keys = make(map[string]string, len(raw.Keys))
		for action, key := range raw.Keys {
			cfg.Keys[action] = key
		}
	}
	for name, rp := range raw.Profiles {
		p, ok := cfg.Profiles[name]
		if !ok {
			// Profil baru mulai dari basis crypto supaya tetap masuk akal.
			// Daftar simbol warisan crypto tidak ikut supaya profil
			// kustom tidak diam-diam berisi tab kripto.
			p = cfg.Profiles["crypto"]
			p.Name = name
			p.Symbols = nil
		}
		if len(rp.Symbols) > 0 {
			p.Symbols = append([]string(nil), rp.Symbols...)
		}
		if len(rp.SMA) > 0 {
			p.SMA = append([]int(nil), rp.SMA...)
		}
		if rp.EMAFast > 0 {
			p.EMAFast = rp.EMAFast
		}
		if rp.EMASlow > 0 {
			p.EMASlow = rp.EMASlow
		}
		if rp.SRWeeks > 0 {
			p.SRWeeks = rp.SRWeeks
		}
		if rp.SRTolerancePct > 0 {
			p.SRTolerancePct = rp.SRTolerancePct
		}
		if rp.SRClusterTolerancePct != nil {
			p.SRClusterTolerancePct = *rp.SRClusterTolerancePct
		} else if rp.SRTolerancePct > 0 {
			// Config lama hanya punya sr_tolerance_pct: pertahankan perilaku
			// satu angka untuk jarak minimum sekaligus lebar cluster.
			p.SRClusterTolerancePct = rp.SRTolerancePct
		}
		if rp.ChartDays > 0 {
			p.ChartDays = rp.ChartDays
		}
		if rp.SeasonYears > 0 {
			p.SeasonYears = rp.SeasonYears
		}
		if rp.CacheTTLMinutes > 0 {
			p.CacheTTL = time.Duration(rp.CacheTTLMinutes) * time.Minute
		}
		cfg.Profiles[name] = p
	}
}

// Validate memeriksa field yang kalau salah akan membuat laporan menyesatkan.
func (c *Config) Validate() error {
	if c.CachePath == "" {
		return errors.New("config: cache tidak boleh kosong")
	}
	switch c.Market {
	case market.Crypto, market.IDX, market.US:
	default:
		return fmt.Errorf("config: pasar %q tidak dikenal", c.Market)
	}
	if len(c.Symbols) == 0 {
		return errors.New("config: minimal satu simbol")
	}
	for _, s := range c.Symbols {
		sym, err := market.ParseFor(c.Market, s)
		if err != nil {
			return fmt.Errorf("config: simbol %q: %w", s, err)
		}
		if sym.Market != c.Market {
			return fmt.Errorf("config: simbol %q adalah pasar %s, sedangkan market=%s", s, sym.Market, c.Market)
		}
	}
	// Daftar simbol profil lain juga harus sepasar dengan profilnya,
	// supaya tab IDX/US tidak diam-diam berisi simbol pasar lain.
	for name, mkt := range map[string]market.Market{
		"crypto": market.Crypto,
		"stock":  market.IDX,
		"us":     market.US,
	} {
		p, ok := c.Profiles[name]
		if !ok {
			continue
		}
		for _, s := range p.Symbols {
			sym, err := market.ParseFor(mkt, s)
			if err != nil {
				return fmt.Errorf("config: profil %s: simbol %q: %w", name, s, err)
			}
			if sym.Market != mkt {
				return fmt.Errorf("config: profil %s: simbol %q adalah pasar %s, sedangkan profil ini pasar %s", name, s, sym.Market, mkt)
			}
		}
	}
	if c.HTTPTimeout <= 0 {
		return errors.New("config: http_timeout_seconds harus > 0")
	}
	if c.HistoryDays < 365 {
		return errors.New("config: history_days minimal 365")
	}
	if _, err := keymap.New(c.Keys); err != nil {
		return fmt.Errorf("config: %w", err)
	}
	if len(c.Profiles) == 0 {
		return errors.New("config: profiles kosong")
	}

	p, ok := c.Profiles[c.Profile]
	if !ok {
		return fmt.Errorf("config: profil aktif %q tidak ada", c.Profile)
	}
	if p.Name == "" {
		return fmt.Errorf("config: profil %q tanpa nama", c.Profile)
	}
	if len(p.SMA) == 0 {
		return fmt.Errorf("config: profil %q: sma kosong", p.Name)
	}
	for i, v := range p.SMA {
		if v < 2 || v > 1000 {
			return fmt.Errorf("config: profil %q: periode sma %d di luar 2..1000", p.Name, v)
		}
		if i > 0 && v <= p.SMA[i-1] {
			return fmt.Errorf("config: profil %q: sma harus naik tanpa duplikat", p.Name)
		}
	}
	if p.EMAFast < 2 || p.EMASlow <= p.EMAFast {
		return fmt.Errorf("config: profil %q: ema_fast harus >=2 dan < ema_slow", p.Name)
	}
	if p.SRWeeks < 10 {
		return fmt.Errorf("config: profil %q: sr_weeks minimal 10", p.Name)
	}
	if p.SRTolerancePct < 1 || p.SRTolerancePct > 20 {
		return fmt.Errorf("config: profil %q: sr_tolerance_pct harus 1..20", p.Name)
	}
	if p.SRClusterTolerancePct < 1 || p.SRClusterTolerancePct > 20 {
		return fmt.Errorf("config: profil %q: sr_cluster_tolerance_pct harus 1..20", p.Name)
	}
	if p.ChartDays < 10 || p.ChartDays > 365 {
		return fmt.Errorf("config: profil %q: chart_days harus 10..365", p.Name)
	}
	if p.SeasonYears < 1 {
		return fmt.Errorf("config: profil %q: season_years minimal 1", p.Name)
	}
	if p.CacheTTL <= 0 {
		return fmt.Errorf("config: profil %q: cache_ttl_minutes harus > 0", p.Name)
	}
	if need := p.SeasonYears*365 + 30; c.HistoryDays < need {
		return fmt.Errorf("config: history_days %d kurang untuk seasonality %d tahun (butuh %d)", c.HistoryDays, p.SeasonYears, need)
	}
	return nil
}
