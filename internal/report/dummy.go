package report

import (
	"fmt"
	"math"
	"time"

	"github.com/MinatoAka/NewChronos/internal/market"
)

// Dummy membuat laporan contoh deterministik untuk M0. Angka diturunkan dari
// hash simbol, jadi setiap tab punya wajah berbeda dan render bisa diuji tanpa
// jaringan. Tidak ada nilai pasar nyata di sini.
func Dummy(sym market.Symbol, now time.Time) Report {
	r := rng(seedOf(sym.Native))

	close := samplePrice(sym.Code)
	if close == 0 {
		close = 1_000 + float64(r.next()%90_000)
	}
	change := -4 + float64(r.next()%1000)/100 // -4.00 .. +5.99

	rep := Report{
		Symbol:    sym,
		Source:    "dummy",
		Profile:   "crypto 20/50/200",
		AsOf:      FormatDateTime(now),
		Close:     close,
		ChangePct: change,
		Adjusted:  false,
		CacheAge:  2 * time.Minute,
	}

	// SMA: 200 sengaja sedikit di bawah harga supaya arah tren terlihat.
	jitter := func() float64 { return 1 + (float64(r.next()%200)-100)/10_000 }
	rep.SMA = []SMAValue{
		{Period: 20, Value: math.Round(close * 1.012 * jitter()), Available: true},
		{Period: 50, Value: math.Round(close * 0.985 * jitter()), Available: true},
		{Period: 200, Value: math.Round(close * 0.870 * jitter()), Available: true},
	}

	fast := math.Round(close * 1.006 * jitter())
	slow := math.Round(close * 0.994 * jitter())
	trend := "Netral"
	switch {
	case fast > slow:
		trend = "Bullish"
	case fast < slow:
		trend = "Bearish"
	}
	rep.EMA = &EMAState{Fast: 20, Slow: 50, FastValue: fast, SlowValue: slow, Trend: trend}

	if r.next()%3 != 0 {
		kind := "golden"
		if trend == "Bearish" {
			kind = "death"
		}
		rep.Cross = &CrossState{
			Kind:      kind,
			BarsAgo:   2 + int(r.next()%14),
			PriceSide: map[bool]string{true: "atas", false: "bawah"}[close > fast],
		}
	}

	rep.SR = dummySR(close, r)
	rep.Season = dummySeason(r)
	rep.Insight = BuildInsight(rep.Season)

	rep.Notes = []string{
		"M0 · data dummy, belum terhubung ke Indodax",
		"angka di layar hanya contoh untuk menilai TUI",
	}
	return rep
}

func dummySR(close float64, r rng) *SRBlock {
	spread := func(base, pct float64) float64 {
		return base * (1 + pct + (float64(r.next()%40)-20)/10_000)
	}
	levels := []SRLevel{
		{Price: spread(close, 0.072), Label: "R2", Touches: 2},
		{Price: spread(close, 0.045), Label: "R1", Touches: 3},
		{Price: spread(close, -0.061), Label: "S1", Touches: 4},
		{Price: spread(close, -0.107), Label: "S2", Touches: 2},
	}
	for i := range levels {
		levels[i].Price = math.Round(levels[i].Price)
		levels[i].DistancePct = math.Round((levels[i].Price-close)/close*10_000) / 100
	}
	return &SRBlock{Weeks: 52, TolerancePct: 2.0, ClusterTolerancePct: 2.0, Levels: levels}
}

func dummySeason(r rng) *SeasonBlock {
	base := [12]float64{8.2, 4.1, -1.4, 6.8, 2.2, -0.8, 1.1, 3.4, -2.2, 5.0, -3.1, 2.6}
	scale := 0.7 + float64(r.next()%70)/100
	rows := make([]SeasonRow, 0, 12)
	for i, b := range base {
		jit := (float64(r.next()%120) - 60) / 100 // -0.60 .. +0.59
		mean := math.Round((b*scale+jit)*100) / 100
		median := math.Round(mean*0.92*100) / 100
		win := 50 + mean*4
		win = math.Max(5, math.Min(95, win))
		rows = append(rows, SeasonRow{
			Month:   time.Month(i + 1),
			Mean:    mean,
			Median:  median,
			Winrate: math.Round(win),
			N:       5,
		})
	}
	return &SeasonBlock{Years: 5, Rows: rows}
}

// BuildInsight merangkum baris seasonality. Bulan dengan N=0 dilewati.
func BuildInsight(s *SeasonBlock) Insight {
	var out Insight
	if s == nil {
		return out
	}
	first := true
	for _, row := range s.Rows {
		if row.N == 0 {
			continue
		}
		if first || row.Mean > out.BestMean {
			out.BestMonth, out.BestMean, out.HasBest = row.Month, row.Mean, true
		}
		if first || row.Mean < out.WorstMean {
			out.WorstMonth, out.WorstMean, out.HasWorst = row.Month, row.Mean, true
		}
		if first || row.Winrate > out.SteadyWin {
			out.SteadyMonth, out.SteadyWin, out.HasSteady = row.Month, row.Winrate, true
		}
		first = false
	}
	return out
}

func samplePrice(code string) float64 {
	switch code {
	case "BTC":
		return 1_512_000
	case "ETH":
		return 48_250_000
	case "SOL":
		return 3_180_000
	case "XRP":
		return 28_500
	case "ADA":
		return 12_400
	case "DOGE":
		return 3_950
	case "USDT":
		return 16_250
	default:
		return 0
	}
}

// rng kecil xorshift supaya dummy deterministik tanpa math/rand global.
type rng uint64

func seedOf(s string) uint64 {
	h := uint64(1469598103934665603)
	for i := 0; i < len(s); i++ {
		h ^= uint64(s[i])
		h *= 1099511628211
	}
	if h == 0 {
		h = 1
	}
	return h
}

func (r *rng) next() uint64 {
	x := uint64(*r)
	x ^= x << 13
	x ^= x >> 7
	x ^= x << 17
	*r = rng(x)
	return x
}

// FormatDuration memendekkan umur cache untuk header.
func FormatDuration(d time.Duration) string {
	if d < time.Minute {
		return fmt.Sprintf("%ds", int(d.Seconds()))
	}
	if d < time.Hour {
		return fmt.Sprintf("%dm", int(d.Minutes()))
	}
	if d < 24*time.Hour {
		return fmt.Sprintf("%dj %dm", int(d.Hours()), int(d.Minutes())%60)
	}
	return fmt.Sprintf("%dj", int(d.Hours()))
}
