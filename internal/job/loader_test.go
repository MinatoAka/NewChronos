package job

import (
	"context"
	"errors"
	"math"
	"path/filepath"
	"strings"
	"testing"
	"time"

	chronoscalc "github.com/MinatoAka/chronos-calc/v2"

	"github.com/MinatoAka/NewChronos/internal/cache"
	"github.com/MinatoAka/NewChronos/internal/config"
	"github.com/MinatoAka/NewChronos/internal/market"
	"github.com/MinatoAka/NewChronos/internal/source"
)

var fixedNow = time.Date(2026, 12, 10, 9, 0, 0, 0, time.UTC)

type fakeSource struct {
	calls int
	rows  []chronoscalc.Candle
	err   error
	id    string
	adj   bool
}

func (f *fakeSource) ID() string {
	if f.id != "" {
		return f.id
	}
	return "fake"
}
func (f *fakeSource) Adjusted() bool { return f.adj }
func (f *fakeSource) Candles(ctx context.Context, req source.Request) ([]chronoscalc.Candle, error) {
	f.calls++
	if f.err != nil {
		return nil, f.err
	}
	return f.rows, nil
}

func rows() []chronoscalc.Candle {
	return []chronoscalc.Candle{
		{Date: "2026-12-08", Pair: "BTCIDR", Open: 118, High: 125, Low: 115, Close: 120, Volume: 1},
		{Date: "2026-12-09", Pair: "BTCIDR", Open: 121, High: 152, Low: 120, Close: 150, Volume: 2},
	}
}

// longRows membuat n candle harian berosilasi dengan candle terakhir di
// 2026-12-09, cukup untuk SMA200 dan S&R 52 minggu.
func longRows(n int) []chronoscalc.Candle {
	last := time.Date(2026, 12, 9, 0, 0, 0, 0, time.UTC)
	out := make([]chronoscalc.Candle, n)
	for i := range out {
		close := 100 + 10*math.Sin(2*math.Pi*float64(i)/20)
		out[i] = chronoscalc.Candle{
			Date: last.AddDate(0, 0, -(n - 1 - i)).Format(chronoscalc.DateLayout),
			Pair: "BTCIDR",
			Open: close, High: close + 1, Low: close - 1, Close: close, Volume: 1,
		}
	}
	return out
}

func newTestLoader(t *testing.T, src *fakeSource) (*Loader, *cache.Store) {
	t.Helper()
	cfg := config.Default()
	cfg.CachePath = filepath.Join(t.TempDir(), "cache.json")
	store, err := cache.Open(cfg.CachePath)
	if err != nil {
		t.Fatal(err)
	}
	l := NewLoader(src, store, cfg)
	l.Now = func() time.Time { return fixedNow }
	return l, store
}

func sym(t *testing.T) market.Symbol {
	t.Helper()
	s, err := market.Parse("BTC")
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestSetChartDaysAffectsNextLoad(t *testing.T) {
	src := &fakeSource{rows: longRows(400)}
	l, _ := newTestLoader(t, src)

	l.SetChartDays(30)
	rep, err := l.Load(context.Background(), sym(t), false)
	if err != nil {
		t.Fatal(err)
	}
	if rep.Chart == nil || rep.Chart.Days != 30 || len(rep.Chart.Points) != 30 {
		t.Fatalf("chart harus 30 candle, dapat %+v", rep.Chart)
	}

	// Load berikutnya memakai cache yang sama; ganti nilai lagi harus tetap
	// berlaku tanpa fetch ulang.
	calls := src.calls
	l.SetChartDays(120)
	rep, err = l.Load(context.Background(), sym(t), false)
	if err != nil {
		t.Fatal(err)
	}
	if rep.Chart == nil || rep.Chart.Days != 120 || len(rep.Chart.Points) != 120 {
		t.Fatalf("chart harus 120 candle, dapat %+v", rep.Chart)
	}
	if src.calls != calls {
		t.Errorf("perubahan chart days tidak boleh memicu fetch ulang: %d -> %d", calls, src.calls)
	}
}

func TestLoadFetchThenCache(t *testing.T) {
	src := &fakeSource{rows: rows()}
	l, store := newTestLoader(t, src)

	rep, err := l.Load(context.Background(), sym(t), false)
	if err != nil {
		t.Fatal(err)
	}
	if rep.Close != 150 || rep.ChangePct != 25 || rep.Source != "fake" {
		t.Errorf("laporan = %+v", rep)
	}
	if rep.AsOf != "09 Des 2026" || rep.CacheAge != 0 {
		t.Errorf("asof/age = %q / %v", rep.AsOf, rep.CacheAge)
	}
	if rep.SMAReason == "" || rep.EMAReason == "" || rep.CrossReason == "" || rep.SRReason == "" {
		t.Errorf("blok indikator harus punya alasan saat data kurang: %+v", rep)
	}
	if len(rep.SMA) != 3 || rep.SMA[0].Available {
		t.Errorf("SMA 2 candle harus n/a semua: %+v", rep.SMA)
	}
	if rep.EMA != nil || rep.Cross != nil || rep.SR != nil {
		t.Errorf("EMA/Cross/S&R harus nil: %+v %+v %+v", rep.EMA, rep.Cross, rep.SR)
	}
	if rep.Season != nil || rep.SeasonReason == "" {
		t.Errorf("seasonality harus n/a dengan alasan: %+v", rep)
	}
	if len(rep.Notes) == 0 || !strings.Contains(strings.Join(rep.Notes, " "), "2 candle harian") {
		t.Errorf("catatan = %v", rep.Notes)
	}
	if store.Len() != 1 {
		t.Errorf("cache = %d entri", store.Len())
	}

	if _, err := l.Load(context.Background(), sym(t), false); err != nil {
		t.Fatal(err)
	}
	if src.calls != 1 {
		t.Errorf("cache segar harus dipakai, fetch = %d", src.calls)
	}

	if _, err := l.Load(context.Background(), sym(t), true); err != nil {
		t.Fatal(err)
	}
	if src.calls != 2 {
		t.Errorf("force harus fetch ulang, fetch = %d", src.calls)
	}
}

func TestLoadStaleFallback(t *testing.T) {
	src := &fakeSource{rows: rows()}
	l, _ := newTestLoader(t, src)
	if _, err := l.Load(context.Background(), sym(t), false); err != nil {
		t.Fatal(err)
	}

	// Lewati TTL, lalu buat sumber gagal.
	l.Now = func() time.Time { return fixedNow.Add(time.Hour) }
	src.err = errors.New("indodax: HTTP 429")
	rep, err := l.Load(context.Background(), sym(t), false)
	if err != nil {
		t.Fatalf("cache lama harus dipakai: %v", err)
	}
	joined := strings.Join(rep.Notes, " ")
	if !strings.Contains(joined, "memakai cache") || !strings.Contains(joined, "429") {
		t.Errorf("catatan stale tidak jelas: %v", rep.Notes)
	}
	if rep.CacheAge != time.Hour {
		t.Errorf("umur cache = %v", rep.CacheAge)
	}
}

func TestLoadNoCacheFailure(t *testing.T) {
	src := &fakeSource{err: errors.New("jaringan mati")}
	l, _ := newTestLoader(t, src)
	_, err := l.Load(context.Background(), sym(t), false)
	if err == nil || !strings.Contains(err.Error(), "jaringan mati") {
		t.Fatalf("error = %v", err)
	}
}

func TestLoadWithIndicators(t *testing.T) {
	src := &fakeSource{rows: longRows(420)}
	l, _ := newTestLoader(t, src)

	rep, err := l.Load(context.Background(), sym(t), false)
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range rep.SMA {
		if !s.Available {
			t.Errorf("SMA %d harus tersedia: %+v", s.Period, s)
		}
	}
	if rep.EMA == nil || rep.SR == nil {
		t.Fatalf("EMA/S&R harus terisi: EMA=%+v SR=%+v", rep.EMA, rep.SR)
	}
	if rep.Chart == nil || len(rep.Chart.Points) == 0 {
		t.Fatalf("chart harus terisi: %+v", rep.Chart)
	}
	if rep.SR.Weeks != 52 {
		t.Errorf("S&R lookback = %d minggu", rep.SR.Weeks)
	}
	if len(rep.SR.Levels) == 0 {
		t.Error("S&R tanpa level")
	}
	if rep.Season == nil || rep.Season.Months == 0 || len(rep.Season.Rows) == 0 {
		t.Fatalf("seasonality harus terisi: %+v", rep.Season)
	}
	if rep.SeasonReason != "" {
		t.Errorf("seasonality sukses tapi ada alasan: %q", rep.SeasonReason)
	}
	if !rep.Insight.HasBest || !rep.Insight.HasWorst || !rep.Insight.HasSteady {
		t.Errorf("insight seasonality belum lengkap: %+v", rep.Insight)
	}
	joined := strings.Join(rep.Notes, " ")
	if strings.Contains(joined, "M3") || strings.Contains(joined, "menyusul") {
		t.Errorf("catatan milestone lama masih ada: %v", rep.Notes)
	}
	if !strings.Contains(rep.Profile, "ema 20/50") {
		t.Errorf("profil = %q", rep.Profile)
	}
}

func TestMultiLoaderRoutesByMarketAndProfile(t *testing.T) {
	cfg := config.Default() // sesi kripto, profil primer crypto
	cfg.CachePath = filepath.Join(t.TempDir(), "cache.json")
	store, err := cache.Open(cfg.CachePath)
	if err != nil {
		t.Fatal(err)
	}
	cryptoSrc := &fakeSource{id: "indodax", rows: rows()}
	idxSrc := &fakeSource{id: "yahoo", adj: true, rows: rows()}
	l := NewMultiLoader(map[market.Market]source.Source{
		market.Crypto: cryptoSrc,
		market.IDX:    idxSrc,
	}, store, cfg)
	l.Now = func() time.Time { return fixedNow }
	l.SetChartDays(30)

	bbca, err := market.ParseFor(market.IDX, "BBCA")
	if err != nil {
		t.Fatal(err)
	}
	rep, err := l.Load(context.Background(), bbca, false)
	if err != nil {
		t.Fatal(err)
	}
	if rep.Source != "yahoo" || !rep.Adjusted {
		t.Errorf("tab saham harus dari yahoo adjusted: source=%q adjusted=%v", rep.Source, rep.Adjusted)
	}
	if !strings.Contains(rep.Profile, "IDX") {
		t.Errorf("tab saham harus profil IDX, dapat %q", rep.Profile)
	}
	if idxSrc.calls != 1 || cryptoSrc.calls != 0 {
		t.Errorf("routing sumber salah: idx calls=%d crypto calls=%d", idxSrc.calls, cryptoSrc.calls)
	}

	rep, err = l.Load(context.Background(), sym(t), false)
	if err != nil {
		t.Fatal(err)
	}
	if rep.Source != "indodax" || rep.Adjusted {
		t.Errorf("tab kripto harus dari indodax: source=%q adjusted=%v", rep.Source, rep.Adjusted)
	}
	if !strings.Contains(rep.Profile, "crypto") {
		t.Errorf("tab kripto harus profil crypto, dapat %q", rep.Profile)
	}
}

// namedSource adalah fakeSource yang juga bisa memberi nama resmi,
// meniru Yahoo (longName) lewat antarmuka source.Namer.
type namedSource struct {
	fakeSource
	name      string
	nameErr   error
	nameCalls int
}

func (s *namedSource) Name(ctx context.Context, sym market.Symbol) (string, error) {
	s.nameCalls++
	return s.name, s.nameErr
}

func newLoaderForSource(t *testing.T, src source.Source) (*Loader, string) {
	t.Helper()
	cfg := config.Default()
	cfg.CachePath = filepath.Join(t.TempDir(), "cache.json")
	store, err := cache.Open(cfg.CachePath)
	if err != nil {
		t.Fatal(err)
	}
	l := NewLoader(src, store, cfg)
	l.Now = func() time.Time { return fixedNow }
	return l, cfg.CachePath
}

func idxSym(t *testing.T, raw string) market.Symbol {
	t.Helper()
	s, err := market.ParseFor(market.IDX, raw)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// TestLoadStoresOfficialNameInCache memastikan nama resmi dari sumber
// disimpan di entri cache dan terbawa ke load berikutnya (cache segar
// dari file) tanpa fetch candle maupun nama ulang.
func TestLoadStoresOfficialNameInCache(t *testing.T) {
	src := &namedSource{fakeSource: fakeSource{rows: rows()}, name: "Bank Central Asia Tbk."}
	l, cachePath := newLoaderForSource(t, src)

	rep, err := l.Load(context.Background(), idxSym(t, "BBCA.JK"), false)
	if err != nil {
		t.Fatal(err)
	}
	if rep.Symbol.Name != "Bank Central Asia Tbk." {
		t.Fatalf("nama resmi laporan = %q", rep.Symbol.Name)
	}
	if src.calls != 1 || src.nameCalls != 1 {
		t.Fatalf("fetch candle/nama = %d/%d, mau 1/1", src.calls, src.nameCalls)
	}

	// Buka ulang cache dari file: nama harus ikut, tanpa fetch apa pun.
	src2 := &namedSource{fakeSource: fakeSource{rows: rows()}, name: "Nama Lain"}
	cfg := config.Default()
	cfg.CachePath = cachePath
	store2, err := cache.Open(cachePath)
	if err != nil {
		t.Fatal(err)
	}
	l2 := NewLoader(src2, store2, cfg)
	l2.Now = func() time.Time { return fixedNow }
	rep, err = l2.Load(context.Background(), idxSym(t, "BBCA.JK"), false)
	if err != nil {
		t.Fatal(err)
	}
	if rep.Symbol.Name != "Bank Central Asia Tbk." {
		t.Errorf("nama dari cache file = %q", rep.Symbol.Name)
	}
	if src2.calls != 0 || src2.nameCalls != 0 {
		t.Errorf("cache segar tidak boleh fetch ulang: candle=%d nama=%d", src2.calls, src2.nameCalls)
	}
}

// TestLoadNameErrorIsNotFatal: nama resmi yang gagal diambil tidak
// boleh menggagalkan laporan; nama cukup kosong seperti dulu.
func TestLoadNameErrorIsNotFatal(t *testing.T) {
	src := &namedSource{
		fakeSource: fakeSource{rows: rows()},
		nameErr:    errors.New("yahoo: HTTP 401"),
	}
	l, _ := newLoaderForSource(t, src)

	rep, err := l.Load(context.Background(), idxSym(t, "BBCA.JK"), false)
	if err != nil {
		t.Fatalf("gagal ambil nama tidak boleh fatal: %v", err)
	}
	if rep.Symbol.Name != "" {
		t.Errorf("nama harus kosong saat sumber nama gagal: %q", rep.Symbol.Name)
	}
	if src.calls != 1 {
		t.Errorf("candle harus tetap terfetch sekali: %d", src.calls)
	}
}
