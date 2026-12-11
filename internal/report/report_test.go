package report

import (
	"testing"
	"time"

	"github.com/MinatoAka/NewChronos/internal/market"
)

func TestDummyDeterministic(t *testing.T) {
	sym, _ := market.Parse("BTC")
	now := time.Date(2026, 12, 10, 9, 30, 0, 0, time.UTC)
	a := Dummy(sym, now)
	b := Dummy(sym, now)
	if a.Close != b.Close || a.ChangePct != b.ChangePct {
		t.Fatalf("dummy tidak deterministik: %+v vs %+v", a.Close, b.Close)
	}
	if a.AsOf != "10 Des 2026 09:30" {
		t.Errorf("AsOf = %q", a.AsOf)
	}
	if a.SMA == nil || a.EMA == nil || a.Chart == nil || a.SR == nil || a.Season == nil {
		t.Fatal("blok dummy harus lengkap")
	}
	if a.Chart.Days != 90 || len(a.Chart.Points) != 90 || len(a.Chart.Fast) != 90 || len(a.Chart.Slow) != 90 {
		t.Errorf("chart dummy = %d hari / %d titik / %d fast / %d slow",
			a.Chart.Days, len(a.Chart.Points), len(a.Chart.Fast), len(a.Chart.Slow))
	}
	if len(a.Season.Rows) != 12 || a.Season.Years != 5 {
		t.Errorf("seasonality = %d baris / %d tahun", len(a.Season.Rows), a.Season.Years)
	}
	for _, row := range a.Season.Rows {
		if row.N != 5 || row.Winrate < 0 || row.Winrate > 100 {
			t.Errorf("baris seasonality tidak wajar: %+v", row)
		}
	}
}

func TestDummyDifferentPerSymbol(t *testing.T) {
	now := time.Date(2026, 12, 10, 9, 30, 0, 0, time.UTC)
	btc, _ := market.Parse("BTC")
	eth, _ := market.Parse("ETH")
	if Dummy(btc, now).Close == Dummy(eth, now).Close {
		t.Fatal("simbol berbeda harus punya dummy berbeda")
	}
}

func TestBuildInsight(t *testing.T) {
	block := &SeasonBlock{Rows: []SeasonRow{
		{Month: 1, Mean: 1.0, Winrate: 60, N: 5},
		{Month: 2, Mean: -2.0, Winrate: 40, N: 5},
		{Month: 3, Mean: 3.0, Winrate: 80, N: 5},
		{Month: 4, Mean: 99.0, Winrate: 99, N: 0}, // diabaikan
	}}
	in := BuildInsight(block)
	if !in.HasBest || in.BestMonth != 3 || in.BestMean != 3.0 {
		t.Errorf("best = %+v", in)
	}
	if !in.HasWorst || in.WorstMonth != 2 || in.WorstMean != -2.0 {
		t.Errorf("worst = %+v", in)
	}
	if !in.HasSteady || in.SteadyMonth != 3 || in.SteadyWin != 80 {
		t.Errorf("steady = %+v", in)
	}
}

func TestBuildInsightNil(t *testing.T) {
	if in := BuildInsight(nil); in.HasBest || in.HasWorst || in.HasSteady {
		t.Errorf("insight nil harus kosong: %+v", in)
	}
	if in := BuildInsight(&SeasonBlock{}); in.HasBest || in.HasWorst || in.HasSteady {
		t.Errorf("insight tanpa baris harus kosong: %+v", in)
	}
}

func TestFormatDuration(t *testing.T) {
	cases := map[time.Duration]string{
		30 * time.Second:   "30s",
		2 * time.Minute:    "2m",
		90 * time.Minute:   "1j 30m",
		27 * time.Hour:     "27j",
		3 * 24 * time.Hour: "72j",
	}
	for in, want := range cases {
		if got := FormatDuration(in); got != want {
			t.Errorf("FormatDuration(%v) = %q, mau %q", in, got, want)
		}
	}
}
