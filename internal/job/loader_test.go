package job

import (
	"context"
	"errors"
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
}

func (f *fakeSource) ID() string     { return "fake" }
func (f *fakeSource) Adjusted() bool { return false }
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
	if rep.SMAReason == "" || rep.EMAReason == "" || rep.CrossReason == "" {
		t.Errorf("blok indikator harus punya alasan saat data kurang: %+v", rep)
	}
	if len(rep.SMA) != 3 || rep.SMA[0].Available {
		t.Errorf("SMA 2 candle harus n/a semua: %+v", rep.SMA)
	}
	if rep.EMA != nil || rep.Cross != nil {
		t.Errorf("EMA/Cross harus nil: %+v %+v", rep.EMA, rep.Cross)
	}
	if rep.SRReason != "belum aktif" || rep.SeasonReason != "belum aktif" {
		t.Errorf("blok M3-M4 harus ditandai: %+v", rep)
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
