// Package job menyatukan cache dan sumber data menjadi satu laporan siap
// render. TUI membungkus Load di dalam tea.Cmd supaya tidak memblokir UI.
package job

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	chronoscalc "github.com/MinatoAka/chronos-calc/v2"

	"github.com/MinatoAka/NewChronos/internal/cache"
	"github.com/MinatoAka/NewChronos/internal/config"
	"github.com/MinatoAka/NewChronos/internal/market"
	"github.com/MinatoAka/NewChronos/internal/report"
	"github.com/MinatoAka/NewChronos/internal/source"
	"github.com/MinatoAka/NewChronos/internal/technical"
)

// CacheMaxAge adalah umur maksimum entri cache yang dipertahankan.
const CacheMaxAge = 7 * 24 * time.Hour

// Loader mengambil laporan untuk satu simbol.
type Loader struct {
	src      source.Source
	sources  map[market.Market]source.Source
	store    *cache.Store
	profile  config.Profile
	profiles map[string]config.Profile
	market   market.Market
	history  time.Duration

	// Now bisa diganti di tes.
	Now func() time.Time

	// CoalesceCacheWrites menunda penulisan cache.json (debounce di
	// Store) supaya banyak load paralel dalam satu sesi TUI tidak
	// menulis ulang seluruh file berulang kali. Pemilik sesi wajib
	// memanggil Store.Flush saat sesi berakhir; mode CLI sekali
	// jalan membiarkannya false agar cache tersimpan sebelum keluar.
	CoalesceCacheWrites bool
}

// NewLoader membangun loader dari sumber, cache, dan profil aktif.
func NewLoader(src source.Source, store *cache.Store, cfg *config.Config) *Loader {
	return &Loader{
		src:      src,
		store:    store,
		profile:  cfg.Active(),
		profiles: cfg.Profiles,
		market:   cfg.Market,
		history:  time.Duration(cfg.HistoryDays) * 24 * time.Hour,
		Now:      time.Now,
	}
}

// NewMultiLoader membangun loader yang memilih sumber (dan profil bawaan)
// berdasarkan pasar simbolnya, supaya satu sesi TUI bisa memuat tab kripto
// dan saham IDX sekaligus. Pasar utama sesi tetap dari cfg.
func NewMultiLoader(sources map[market.Market]source.Source, store *cache.Store, cfg *config.Config) *Loader {
	l := NewLoader(nil, store, cfg)
	l.sources = make(map[market.Market]source.Source, len(sources))
	for m, s := range sources {
		l.sources[m] = s
	}
	if s := l.sourceFor(cfg.Market); s != nil {
		l.src = s
	} else if s := l.sourceFor(market.Crypto); s != nil {
		l.src = s
	} else if s := l.sourceFor(market.IDX); s != nil {
		l.src = s
	}
	return l
}

// sourceFor memilih sumber untuk satu pasar; tanpa entri peta, sumber primer
// dipakai (perilaku NewLoader lama).
func (l *Loader) sourceFor(m market.Market) source.Source {
	if l.sources != nil {
		if s := l.sources[m]; s != nil {
			return s
		}
	}
	return l.src
}

// profileFor memilih profil hitungan untuk satu simbol. Tab profil lawan
// memakai profil bawaan pasarnya (crypto/stock/us) kalau profil primer
// adalah salah satu profil bawaan; profil kustom dipertahankan.
func (l *Loader) profileFor(sym market.Symbol) config.Profile {
	want := ""
	switch sym.Market {
	case market.IDX:
		want = "stock"
	case market.US:
		want = "us"
	case market.Crypto:
		want = "crypto"
	}
	switch l.profile.Name {
	case "crypto", "stock", "us":
		if p, ok := l.profiles[want]; ok {
			return p
		}
	}
	return l.profile
}

// Profile mengembalikan profil yang dipakai loader.
func (l *Loader) Profile() config.Profile { return l.profile }

// SetChartDays mengganti jumlah candle grafik untuk load berikutnya. Profil
// disalin per nilai, jadi perubahan tidak menyentuh config asli di disk.
func (l *Loader) SetChartDays(days int) {
	l.profile.ChartDays = days
	for name, p := range l.profiles {
		p.ChartDays = days
		l.profiles[name] = p
	}
}

func (l *Loader) now() time.Time {
	if l.Now != nil {
		return l.Now()
	}
	return time.Now()
}

// Key adalah kunci cache untuk simbol ini.
func Key(src source.Source, sym market.Symbol) string {
	return fmt.Sprintf("%s:%s:1d", src.ID(), sym.Native)
}

// Load memakai cache yang masih segar, atau mengambil data baru. Kalau sumber
// gagal dan ada cache lama, cache itu dipakai dengan catatan stale.
func (l *Loader) Load(ctx context.Context, sym market.Symbol, force bool) (report.Report, error) {
	now := l.now()
	src := l.sourceFor(sym.Market)
	prof := l.profileFor(sym)
	key := Key(src, sym)

	var cached *cache.Entry
	if l.store != nil {
		cached, _ = l.store.Get(key)
		if cached != nil && len(cached.Candles) > 0 && !force &&
			cache.Fresh(cached, prof.CacheTTL, now) {
			return l.fromEntry(sym, prof, cached, now, ""), nil
		}
	}

	from := now.Add(-l.history)
	rows, err := src.Candles(ctx, source.Request{Symbol: sym, From: from, To: now})
	if err != nil {
		if cached != nil && len(cached.Candles) > 0 {
			age := now.Sub(cached.FetchedAt)
			if age < 0 {
				age = 0
			}
			note := fmt.Sprintf("⚠ sumber gagal (%v) — memakai cache %s lalu", err, report.FormatDuration(age))
			return l.fromEntry(sym, prof, cached, now, note), nil
		}
		return report.Report{}, fmt.Errorf("gagal ambil data %s: %w", sym.String(), err)
	}
	if len(rows) == 0 {
		return report.Report{}, fmt.Errorf("gagal ambil data %s: %w", sym.String(), source.ErrNoData)
	}

	// Nama resmi diperkaya sekali saat fetch baru (Yahoo longName) dan
	// disimpan di cache supaya ikut terbawa ke load berikutnya.
	// Kegagalan di sini tidak fatal: nama lama dari cache (kalau ada)
	// dipertahankan, selain itu tampilan jatuh ke katalog/kode.
	if sym.Name == "" {
		if namer, ok := src.(source.Namer); ok {
			if name, err := namer.Name(ctx, sym); err == nil && strings.TrimSpace(name) != "" {
				sym.Name = strings.TrimSpace(name)
			}
		}
	}
	if sym.Name == "" && cached != nil {
		sym.Name = cached.Name
	}

	entry := &cache.Entry{
		Source:    src.ID(),
		Symbol:    sym.Native,
		Market:    string(sym.Market),
		Name:      sym.Name,
		FetchedAt: now,
		LastDate:  rows[len(rows)-1].Date,
		Adjusted:  src.Adjusted(),
		Candles:   make([]cache.Candle, len(rows)),
	}
	for i, c := range rows {
		entry.Candles[i] = cache.Candle{
			Date: c.Date, Open: c.Open, High: c.High,
			Low: c.Low, Close: c.Close, Volume: c.Volume,
		}
	}

	var warn string
	if l.store != nil {
		// Prune + simpan dalam satu operasi: satu tulis file per
		// fetch, bukan dua (dan di sesi TUI bisa tertunda/debounce).
		var cerr error
		if l.CoalesceCacheWrites {
			_, cerr = l.store.PutPrunedDeferred(key, entry, CacheMaxAge, now)
		} else {
			_, cerr = l.store.PutPruned(key, entry, CacheMaxAge, now)
		}
		if cerr != nil {
			warn = "⚠ cache tidak tertulis: " + cerr.Error()
		}
	}

	return l.fromEntry(sym, prof, entry, now, warn), nil
}

func (l *Loader) fromEntry(sym market.Symbol, prof config.Profile, e *cache.Entry, now time.Time, warn string) report.Report {
	if sym.Name == "" {
		sym.Name = e.Name
	}
	rows := make([]chronoscalc.Candle, 0, len(e.Candles))
	for _, c := range e.Candles {
		rows = append(rows, chronoscalc.Candle{
			Date: c.Date, Pair: sym.Native,
			Open: c.Open, High: c.High, Low: c.Low, Close: c.Close, Volume: c.Volume,
		})
	}
	age := now.Sub(e.FetchedAt)
	if age < 0 {
		age = 0
	}
	srcID := e.Source
	if srcID == "" {
		if s := l.sourceFor(sym.Market); s != nil {
			srcID = s.ID()
		}
	}
	return l.build(sym, prof, srcID, e.Adjusted, rows, age, warn)
}

func (l *Loader) build(sym market.Symbol, prof config.Profile, srcID string, adjusted bool, rows []chronoscalc.Candle, age time.Duration, warn string) report.Report {
	last := rows[len(rows)-1]
	change := 0.0
	if len(rows) > 1 && rows[len(rows)-2].Close > 0 {
		prev := rows[len(rows)-2].Close
		change = (last.Close - prev) / prev * 100
	}

	asOf := last.Date
	if t, err := time.Parse(chronoscalc.DateLayout, last.Date); err == nil {
		asOf = report.FormatDate(t)
	}

	var notes []string
	if warn != "" {
		notes = append(notes, warn)
	}
	notes = append(notes, fmt.Sprintf("%d candle harian · %s → %s", len(rows), rows[0].Date, last.Date))
	if last.Date == l.now().UTC().Format(chronoscalc.DateLayout) {
		notes = append(notes, "candle hari ini masih berjalan")
	}

	// Indikator dihitung dari candle yang sama; blok yang gagal tetap n/a.
	ta := technical.Analyze(rows, technical.Params{
		SMAPeriods:            prof.SMA,
		EMAFast:               prof.EMAFast,
		EMASlow:               prof.EMASlow,
		SRWeeks:               prof.SRWeeks,
		SRTolerancePct:        prof.SRTolerancePct,
		SRClusterTolerancePct: prof.SRClusterTolerancePct,
		ChartDays:             prof.ChartDays,
		SeasonYears:           prof.SeasonYears,
	})
	for _, reason := range []struct{ label, text string }{
		{"SMA", ta.Reason.SMA},
		{"EMA", ta.Reason.EMA},
		{"Cross", ta.Reason.Cross},
		{"Chart", ta.Reason.Chart},
		{"S&R", ta.Reason.SR},
		{"Seasonality", ta.Reason.Season},
	} {
		if reason.text != "" {
			notes = append(notes, reason.label+": "+reason.text)
		}
	}
	if ta.SR != nil {
		if ta.SR.Weeks < prof.SRWeeks {
			notes = append(notes, fmt.Sprintf(
				"S&R: hanya tersedia %d dari %d minggu yang diminta profil",
				ta.SR.Weeks, prof.SRWeeks,
			))
		}
		if r, s := countLevels(ta.SR.Levels); r < 2 || s < 2 {
			notes = append(notes, fmt.Sprintf(
				"S&R: %d minggu terakhir hanya punya %d resistance dan %d support",
				ta.SR.Weeks, r, s,
			))
		}
	}

	return report.Report{
		Symbol:       sym,
		Source:       srcID,
		Profile:      profileLabel(prof),
		AsOf:         asOf,
		Close:        last.Close,
		ChangePct:    change,
		Adjusted:     adjusted,
		CacheAge:     age,
		SMA:          ta.SMA,
		EMA:          ta.EMA,
		Cross:        ta.Cross,
		Chart:        ta.Chart,
		SR:           ta.SR,
		Season:       ta.Season,
		Insight:      report.BuildInsight(ta.Season),
		SMAReason:    ta.Reason.SMA,
		EMAReason:    ta.Reason.EMA,
		CrossReason:  ta.Reason.Cross,
		ChartReason:  ta.Reason.Chart,
		SRReason:     ta.Reason.SR,
		SeasonReason: ta.Reason.Season,
		Notes:        notes,
	}
}

// countLevels menghitung level resistance dan support pada ladder.
func countLevels(levels []report.SRLevel) (resistance, support int) {
	for _, lv := range levels {
		if strings.HasPrefix(lv.Label, "R") {
			resistance++
		} else {
			support++
		}
	}
	return resistance, support
}

func profileLabel(p config.Profile) string {
	parts := make([]string, len(p.SMA))
	for i, v := range p.SMA {
		parts[i] = strconv.Itoa(v)
	}
	// Nama tampil mengikuti pasarnya: profil config "stock" tampil
	// sebagai IDX supaya konsisten dengan label tab Crypto/IDX/US.
	name := p.Name
	if name == "stock" {
		name = "IDX"
	}
	if len(parts) == 0 {
		return name
	}
	return fmt.Sprintf("%s %s · ema %d/%d", name, strings.Join(parts, "/"), p.EMAFast, p.EMASlow)
}
