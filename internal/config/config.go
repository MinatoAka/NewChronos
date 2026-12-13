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
	"strings"
	"time"

	"github.com/MinatoAka/NewChronos/internal/keymap"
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

// Save menulis preferensi yang diubah dari TUI ke path agar tersimpan untuk
// sesi berikutnya. Hanya tema yang ditulis; field lain tetap dari file asli.
func (c *Config) Save(path string) error {
	if path == "" {
		return nil
	}
	raw, err := loadRaw(path)
	if err != nil {
		return err
	}
	raw.Theme = c.Theme
	return writeRaw(path, raw)
}

// AddSymbol menambahkan satu simbol ke daftar symbols di config.json.
func AddSymbol(path, symbol string) error {
	return MergeSymbols(path, []string{symbol})
}

// MergeSymbols adalah varian kripto dari MergeSymbolsFor.
func MergeSymbols(path string, symbols []string) error {
	return MergeSymbolsFor(path, market.Crypto, symbols)
}

// rawProfileSymbols mengembalikan daftar simbol sumber untuk satu
// pasar dari file mentah, plus pasar efektif file untuk keputusan
// migrasi. Sumber kanoniknya daftar profil; top-level "symbols"
// lama hanya fallback untuk pasar aktif file yang profilnya belum
// punya daftar, dan dihapus dari file saat profil itu disimpan.
func rawProfileSymbols(raw rawConfig, mkt market.Market) (target []string, effective market.Market, empty bool) {
	effective = market.Crypto
	empty = raw.Market == "" && len(raw.Symbols) == 0
	for _, p := range raw.Profiles {
		if len(p.Symbols) > 0 {
			empty = false
		}
	}
	if raw.Market != "" {
		if m, err := market.ParseMarket(raw.Market); err == nil {
			effective = m
		}
	}
	name := defaultProfileName(mkt)
	profile, hasProfile := raw.Profiles[name]
	if hasProfile && len(profile.Symbols) > 0 {
		return append([]string(nil), profile.Symbols...), effective, empty
	}
	if effective == mkt && len(raw.Symbols) > 0 {
		return append([]string(nil), raw.Symbols...), effective, empty
	}
	return nil, effective, empty
}

// MergeSymbolsFor menambahkan simbol yang belum ada ke daftar profil
// pasarnya di config.json (profiles.<profil>.symbols — satu-satunya
// tempat kanonik untuk semua pasar) tanpa menghapus simbol lain dan
// tanpa mengubah urutan yang sudah tersimpan. Perbandingan memakai
// ParseFor, jadi "BBCA" == "BBCA.JK" pada pasar IDX dan "btc" ==
// "BTC/IDR" pada pasar kripto. Kalau sumbernya masih top-level lama
// (migrasi), field top-level itu dihapus dari file setelah daftar
// profilnya ditulis; pasar/top-level profil lain tidak disentuh.
func MergeSymbolsFor(path string, mkt market.Market, symbols []string) error {
	if path == "" || len(symbols) == 0 {
		return nil
	}
	raw, err := loadRaw(path)
	if err != nil {
		return err
	}
	target, effective, empty := rawProfileSymbols(raw, mkt)
	changed := false
	for _, sym := range symbols {
		found := false
		for _, s := range target {
			if sameSymbolFor(mkt, s, sym) {
				found = true
				break
			}
		}
		if !found {
			// Simpan bentuk kanonik supaya pasar tetap jelas saat dibaca ulang.
			if parsed, err := market.ParseFor(mkt, sym); err == nil {
				sym = parsed.Canonical()
			}
			target = append(target, sym)
			changed = true
		}
	}
	if !changed {
		return nil
	}
	if raw.Profiles == nil {
		raw.Profiles = make(map[string]rawProfile)
	}
	name := defaultProfileName(mkt)
	p := raw.Profiles[name]
	p.Symbols = append([]string(nil), target...)
	raw.Profiles[name] = p
	if mkt == effective {
		// Migrasi selesai: jangan sisakan daftar ganda di top-level.
		raw.Symbols = nil
	} else if empty && mkt != market.Crypto {
		// File yang baru dibuat dari simbol saham harus tetap
		// terbaca sebagai pasarnya, bukan default kripto.
		raw.Market = string(mkt)
	}
	return writeRaw(path, raw)
}

// RemoveSymbol adalah varian kripto dari RemoveSymbolFor.
func RemoveSymbol(path, symbol string) error {
	return RemoveSymbolFor(path, market.Crypto, symbol)
}

// RemoveSymbolFor menghapus simbol dari daftar profil pasarnya di
// config.json. Simbol lain tetap pada urutannya; simbol yang tidak ada
// tidak menghasilkan error. Pasar/top-level file tidak pernah diganti
// oleh penghapusan di profil lain.
func RemoveSymbolFor(path string, mkt market.Market, symbol string) error {
	if path == "" {
		return nil
	}
	raw, err := loadRaw(path)
	if err != nil {
		return err
	}
	target, effective, _ := rawProfileSymbols(raw, mkt)
	var kept []string
	changed := false
	for _, s := range target {
		if sameSymbolFor(mkt, s, symbol) {
			changed = true
			continue
		}
		kept = append(kept, s)
	}
	if !changed {
		return nil
	}
	if raw.Profiles == nil {
		raw.Profiles = make(map[string]rawProfile)
	}
	name := defaultProfileName(mkt)
	p := raw.Profiles[name]
	p.Symbols = append([]string(nil), kept...)
	raw.Profiles[name] = p
	if mkt == effective {
		// Migrasi selesai: jangan sisakan daftar ganda di top-level.
		raw.Symbols = nil
	}
	return writeRaw(path, raw)
}

// SetChartDays menulis chart_days untuk profil tertentu di config.json,
// membuat entri profil bila belum ada. Profil lain tidak disentuh.
func SetChartDays(path, profile string, days int) error {
	if path == "" || profile == "" {
		return nil
	}
	raw, err := loadRaw(path)
	if err != nil {
		return err
	}
	if raw.Profiles == nil {
		raw.Profiles = make(map[string]rawProfile)
	}
	p := raw.Profiles[profile]
	p.ChartDays = days
	raw.Profiles[profile] = p
	return writeRaw(path, raw)
}

// loadRaw membaca config mentah. File yang belum ada dianggap config kosong,
// jadi preferensi TUI tetap bisa disimpan sebelum config.json dibuat.
func loadRaw(path string) (rawConfig, error) {
	var raw rawConfig
	b, err := os.ReadFile(path)
	switch {
	case err == nil:
		if err := json.Unmarshal(b, &raw); err != nil {
			return raw, fmt.Errorf("%s: %w", path, err)
		}
	case errors.Is(err, fs.ErrNotExist):
		// mulai dari kosong
	default:
		return raw, fmt.Errorf("%s: %w", path, err)
	}
	return raw, nil
}

func writeRaw(path string, raw rawConfig) error {
	out, err := json.MarshalIndent(raw, "", "  ")
	if err != nil {
		return err
	}
	out = append(out, '\n')
	return os.WriteFile(path, out, 0o644)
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

// Active mengembalikan profil yang dipakai (sudah divalidasi).
func (c *Config) Active() Profile { return c.Profiles[c.Profile] }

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
