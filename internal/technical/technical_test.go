package technical

import (
	"math"
	"testing"
	"time"

	chronoscalc "github.com/MinatoAka/chronos-calc/v2"
)

func makeRows(closes []float64) []chronoscalc.Candle {
	start := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	rows := make([]chronoscalc.Candle, len(closes))
	for i, c := range closes {
		rows[i] = chronoscalc.Candle{
			Date: start.AddDate(0, 0, i).Format(chronoscalc.DateLayout),
			Pair: "TESTIDR",
			Open: c, High: c, Low: c, Close: c, Volume: 1,
		}
	}
	return rows
}

func trendCloses(n int, start, step float64) []float64 {
	out := make([]float64, n)
	for i := range out {
		out[i] = start + float64(i)*step
	}
	return out
}

func TestAnalyzeFull(t *testing.T) {
	res := Analyze(makeRows(trendCloses(300, 100, 1)), []int{20, 50, 200}, 20, 50)
	if len(res.SMA) != 3 {
		t.Fatalf("SMA = %d baris", len(res.SMA))
	}
	for _, s := range res.SMA {
		if !s.Available || s.Value <= 0 {
			t.Errorf("SMA %d tidak tersedia: %+v", s.Period, s)
		}
	}
	if res.Reason.SMA != "" || res.Reason.EMA != "" || res.Reason.Cross != "" {
		t.Errorf("alasan harus kosong: %+v", res.Reason)
	}
	if res.EMA == nil || res.EMA.Trend != "Bullish" {
		t.Fatalf("EMA = %+v", res.EMA)
	}
	if res.EMA.Fast != 20 || res.EMA.Slow != 50 {
		t.Errorf("periode EMA = %d/%d", res.EMA.Fast, res.EMA.Slow)
	}
}

func TestAnalyzePartialSMA(t *testing.T) {
	res := Analyze(makeRows(trendCloses(100, 100, 0.5)), []int{20, 50, 200}, 20, 50)
	if !res.SMA[0].Available || !res.SMA[1].Available {
		t.Error("SMA20/50 harus tersedia di 100 candle")
	}
	if res.SMA[2].Available {
		t.Error("SMA200 harus n/a")
	}
	if res.Reason.SMA != "" {
		t.Errorf("reason SMA tidak perlu diisi kalau sebagian tersedia: %q", res.Reason.SMA)
	}
	if res.EMA == nil {
		t.Error("EMA 20/50 harus tersedia di 100 candle")
	}
}

func TestAnalyzeNotEnough(t *testing.T) {
	res := Analyze(makeRows(trendCloses(10, 100, 1)), []int{20, 50, 200}, 20, 50)
	if res.EMA != nil || res.Cross != nil {
		t.Errorf("EMA/Cross harus nil: %+v %+v", res.EMA, res.Cross)
	}
	if res.Reason.SMA == "" || res.Reason.EMA == "" || res.Reason.Cross == "" {
		t.Errorf("semua alasan harus terisi: %+v", res.Reason)
	}
}

func TestRecentGoldenCross(t *testing.T) {
	// 60 candle turun, lompat ke 120, lalu datar 4 hari: cross bullish
	// terjadi 4 candle sebelum yang terakhir.
	closes := trendCloses(60, 100, -0.5)
	closes = append(closes, 120)
	for i := 0; i < 4; i++ {
		closes = append(closes, 120)
	}
	res := Analyze(makeRows(closes), []int{20, 50}, 20, 50)
	if res.Cross == nil {
		t.Fatal("cross golden tidak terdeteksi")
	}
	if res.Cross.Kind != "golden" || res.Cross.BarsAgo != 4 {
		t.Errorf("cross = %+v", res.Cross)
	}
	if res.Cross.PriceSide != "atas" {
		t.Errorf("price side = %q", res.Cross.PriceSide)
	}
}

func TestRecentDeathCross(t *testing.T) {
	closes := trendCloses(60, 100, 0.5)
	closes = append(closes, 20)
	for i := 0; i < 2; i++ {
		closes = append(closes, 20)
	}
	res := Analyze(makeRows(closes), []int{20, 50}, 20, 50)
	if res.Cross == nil || res.Cross.Kind != "death" || res.Cross.BarsAgo != 2 {
		t.Fatalf("cross = %+v", res.Cross)
	}
	if res.Cross.PriceSide != "bawah" {
		t.Errorf("price side = %q", res.Cross.PriceSide)
	}
}

func TestCrossTooOldIgnored(t *testing.T) {
	closes := trendCloses(60, 100, -0.5)
	closes = append(closes, 200)
	for i := 0; i < 10; i++ {
		closes = append(closes, 200)
	}
	res := Analyze(makeRows(closes), []int{20, 50}, 20, 50)
	if res.Cross != nil {
		t.Errorf("cross lebih tua dari %d hari harus diabaikan: %+v", CrossFreshDays, res.Cross)
	}
	if res.Reason.Cross != "" {
		t.Errorf("tidak ada cross bukan error: %q", res.Reason.Cross)
	}
}

func TestAnalyzeUnsorted(t *testing.T) {
	rows := makeRows(trendCloses(80, 100, 1))
	shuffled := make([]chronoscalc.Candle, len(rows))
	for i := range rows {
		shuffled[i] = rows[len(rows)-1-i]
	}
	a := Analyze(rows, []int{20, 50}, 10, 30)
	b := Analyze(shuffled, []int{20, 50}, 10, 30)
	if len(a.SMA) != len(b.SMA) || a.EMA == nil || b.EMA == nil {
		t.Fatal("hasil tidak lengkap")
	}
	for i := range a.SMA {
		if math.Abs(a.SMA[i].Value-b.SMA[i].Value) > 1e-9 {
			t.Errorf("SMA %d beda: %v vs %v", a.SMA[i].Period, a.SMA[i].Value, b.SMA[i].Value)
		}
	}
	if math.Abs(a.EMA.FastValue-b.EMA.FastValue) > 1e-9 {
		t.Errorf("EMA beda: %v vs %v", a.EMA.FastValue, b.EMA.FastValue)
	}
}

func TestCustomPeriods(t *testing.T) {
	res := Analyze(makeRows(trendCloses(40, 100, 1)), []int{5, 10}, 5, 10)
	if len(res.SMA) != 2 || !res.SMA[0].Available || res.SMA[0].Period != 5 {
		t.Errorf("SMA custom = %+v", res.SMA)
	}
	if res.EMA == nil || res.EMA.Fast != 5 || res.EMA.Slow != 10 {
		t.Errorf("EMA custom = %+v", res.EMA)
	}
}
