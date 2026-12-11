package technical

import (
	"math"
	"strings"
	"testing"
	"time"

	chronoscalc "github.com/MinatoAka/chronos-calc/v2"
)

func params(sma []int, fast, slow int) Params {
	return Params{
		SMAPeriods: sma, EMAFast: fast, EMASlow: slow,
		SRWeeks: 52, SRTolerancePct: 2.0, SRClusterTolerancePct: 2.0, SeasonYears: 5,
	}
}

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
	res := Analyze(makeRows(trendCloses(300, 100, 1)), params([]int{20, 50, 200}, 20, 50))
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
	res := Analyze(makeRows(trendCloses(100, 100, 0.5)), params([]int{20, 50, 200}, 20, 50))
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
	res := Analyze(makeRows(trendCloses(10, 100, 1)), params([]int{20, 50, 200}, 20, 50))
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
	res := Analyze(makeRows(closes), params([]int{20, 50}, 20, 50))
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
	res := Analyze(makeRows(closes), params([]int{20, 50}, 20, 50))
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
	res := Analyze(makeRows(closes), params([]int{20, 50}, 20, 50))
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
	a := Analyze(rows, params([]int{20, 50}, 10, 30))
	b := Analyze(shuffled, params([]int{20, 50}, 10, 30))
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
	res := Analyze(makeRows(trendCloses(40, 100, 1)), params([]int{5, 10}, 5, 10))
	if len(res.SMA) != 2 || !res.SMA[0].Available || res.SMA[0].Period != 5 {
		t.Errorf("SMA custom = %+v", res.SMA)
	}
	if res.EMA == nil || res.EMA.Fast != 5 || res.EMA.Slow != 10 {
		t.Errorf("EMA custom = %+v", res.EMA)
	}
}

func TestSRBlock(t *testing.T) {
	// 400 hari osilasi ±10 lalu 20 hari datar di 100, supaya ada swing high
	// di atas dan swing low di bawah harga terakhir.
	closes := make([]float64, 0, 420)
	for i := 0; i < 400; i++ {
		closes = append(closes, 100+10*math.Sin(2*math.Pi*float64(i)/20))
	}
	for i := 0; i < 20; i++ {
		closes = append(closes, 100)
	}

	res := Analyze(makeRows(closes), params([]int{20, 50, 200}, 20, 50))
	if res.SR == nil {
		t.Fatalf("S&R nil: %q", res.Reason.SR)
	}
	if res.SR.Weeks != 52 {
		t.Errorf("lookback = %d minggu, mau 52", res.SR.Weeks)
	}
	if res.SR.TolerancePct != 2.0 {
		t.Errorf("toleransi = %v", res.SR.TolerancePct)
	}
	if res.SR.ClusterTolerancePct != 2.0 {
		t.Errorf("cluster tolerance = %v", res.SR.ClusterTolerancePct)
	}

	var hasR, hasS bool
	for _, lv := range res.SR.Levels {
		if lv.Touches <= 0 {
			t.Errorf("level tanpa jumlah sentuhan: %+v", lv)
		}
		switch lv.Label[0] {
		case 'R':
			hasR = true
			if lv.Price <= 100 || lv.DistancePct <= 0 {
				t.Errorf("resistance tidak di atas harga: %+v", lv)
			}
		case 'S':
			hasS = true
			if lv.Price >= 100 || lv.DistancePct >= 0 {
				t.Errorf("support tidak di bawah harga: %+v", lv)
			}
		default:
			t.Errorf("label tak dikenal: %+v", lv)
		}
	}
	if !hasR || !hasS {
		t.Errorf("harus ada R dan S: %+v", res.SR.Levels)
	}
}

func TestSRNotEnoughWeeks(t *testing.T) {
	res := Analyze(makeRows(trendCloses(30, 100, 1)), params([]int{20, 50}, 20, 50))
	if res.SR != nil {
		t.Fatalf("S&R harus nil: %+v", res.SR)
	}
	if res.Reason.SR == "" || !strings.Contains(res.Reason.SR, "minggu") {
		t.Errorf("alasan S&R = %q", res.Reason.SR)
	}
}

func TestSRUsesAvailableWeeks(t *testing.T) {
	// 200 hari ≈ 29 minggu: masih di atas minimum 10, jadi S&R tampil dengan
	// lookback lebih pendek dari 52 dan weeks melaporkan angka sebenarnya.
	closes := make([]float64, 0, 200)
	for i := 0; i < 200; i++ {
		closes = append(closes, 100+5*math.Sin(2*math.Pi*float64(i)/14))
	}
	res := Analyze(makeRows(closes), params([]int{20, 50}, 20, 50))
	if res.SR == nil {
		t.Fatalf("S&R nil: %q", res.Reason.SR)
	}
	if res.SR.Weeks < 10 || res.SR.Weeks >= 52 {
		t.Errorf("weeks = %d, mau 10..51", res.SR.Weeks)
	}
}

func TestSRStrictLookback(t *testing.T) {
	// Dua setengah tahun pertama di ~50, lalu setahun terakhir di ~100.
	// Level lama ~50 berada di luar sr_weeks=52, jadi tidak boleh muncul.
	closes := make([]float64, 0, 1000)
	for i := 0; i < 600; i++ {
		closes = append(closes, 50+5*math.Sin(2*math.Pi*float64(i)/20))
	}
	for i := 0; i < 400; i++ {
		closes = append(closes, 100+5*math.Sin(2*math.Pi*float64(i)/20))
	}

	res := Analyze(makeRows(closes), params([]int{20, 50}, 20, 50))
	if res.SR == nil {
		t.Fatalf("S&R nil: %q", res.Reason.SR)
	}
	if res.SR.Weeks != 52 {
		t.Errorf("lookback = %d minggu, mau 52 (sr_weeks wajib dipatuhi)", res.SR.Weeks)
	}
	for _, lv := range res.SR.Levels {
		if lv.Price < 80 || lv.Price > 120 {
			t.Errorf("level %s = %.0f di luar rentang 52 minggu terakhir (80..120)", lv.Label, lv.Price)
		}
	}
}

func TestSRToleranceFloor(t *testing.T) {
	// Toleransi di bawah 1% tidak dipakai; profile loader sudah menolaknya,
	// tapi Analyze juga menjaga batas bawah untuk pemanggil langsung.
	closes := make([]float64, 0, 420)
	for i := 0; i < 420; i++ {
		closes = append(closes, 100+10*math.Sin(2*math.Pi*float64(i)/20))
	}
	p := params([]int{20, 50}, 20, 50)
	p.SRTolerancePct = 0.5
	res := Analyze(makeRows(closes), p)
	if res.SR == nil {
		t.Fatalf("S&R nil: %q", res.Reason.SR)
	}
	if res.SR.TolerancePct != minSRTolerancePct {
		t.Errorf("toleransi = %v, mau %v", res.SR.TolerancePct, minSRTolerancePct)
	}
}

func TestSRClusterToleranceIndependent(t *testing.T) {
	closes := make([]float64, 0, 420)
	for i := 0; i < 420; i++ {
		closes = append(closes, 100+10*math.Sin(2*math.Pi*float64(i)/20))
	}
	p := params([]int{20, 50}, 20, 50)
	p.SRTolerancePct = 1.0
	p.SRClusterTolerancePct = 5.0
	res := Analyze(makeRows(closes), p)
	if res.SR == nil {
		t.Fatalf("S&R nil: %q", res.Reason.SR)
	}
	if res.SR.TolerancePct != 1.0 || res.SR.ClusterTolerancePct != 5.0 {
		t.Errorf("toleransi/cluster = %v/%v, mau 1/5", res.SR.TolerancePct, res.SR.ClusterTolerancePct)
	}
}

func TestSeasonBlock(t *testing.T) {
	// 5 tahun data dengan pola musiman + tren kecil.
	closes := make([]float64, 0, 1900)
	for i := 0; i < 1900; i++ {
		closes = append(closes, 100+5*math.Sin(2*math.Pi*float64(i)/30)+float64(i)*0.02)
	}
	res := Analyze(makeRows(closes), params([]int{20, 50}, 20, 50))
	if res.Season == nil {
		t.Fatalf("seasonality nil: %q", res.Reason.Season)
	}
	if res.Season.Years != 5 {
		t.Errorf("years = %d, mau 5", res.Season.Years)
	}
	if res.Season.Months < 55 || res.Season.Months > 60 {
		t.Errorf("months = %d, mau 55..60", res.Season.Months)
	}
	if len(res.Season.Rows) != 12 {
		t.Errorf("rows = %d, mau 12 bulan", len(res.Season.Rows))
	}
	for _, row := range res.Season.Rows {
		if row.N < 4 {
			t.Errorf("bulan %v n=%d, mau >=4", row.Month, row.N)
		}
		if row.Winrate < 0 || row.Winrate > 100 {
			t.Errorf("winrate bulan %v = %v, mau 0..100", row.Month, row.Winrate)
		}
		if math.Abs(row.Mean) > 50 || math.Abs(row.Median) > 50 {
			t.Errorf("return bulan %v tidak wajar: %+v", row.Month, row)
		}
	}
}

func TestSeasonNotEnough(t *testing.T) {
	res := Analyze(makeRows(trendCloses(100, 100, 1)), params([]int{20, 50}, 20, 50))
	if res.Season != nil {
		t.Fatalf("seasonality harus nil: %+v", res.Season)
	}
	if !strings.Contains(res.Reason.Season, "365") {
		t.Errorf("alasan = %q", res.Reason.Season)
	}
}

func TestSeasonTrimmedToYears(t *testing.T) {
	// 10 tahun data harus dipangkas ke 5 tahun terakhir.
	closes := make([]float64, 0, 3700)
	for i := 0; i < 3700; i++ {
		closes = append(closes, 100+5*math.Sin(2*math.Pi*float64(i)/30))
	}
	res := Analyze(makeRows(closes), params([]int{20, 50}, 20, 50))
	if res.Season == nil {
		t.Fatalf("seasonality nil: %q", res.Reason.Season)
	}
	if res.Season.Months > 60 {
		t.Errorf("months = %d, harus <= 60 setelah dipangkas", res.Season.Months)
	}
}

func TestTrimSeasonYearsKeepsBaseMonth(t *testing.T) {
	// Kasus nyata BTC: data mulai 11 Nov 2021 dan berakhir 10 Des 2026.
	// Bulan dasar harus November 2021, bukan Desember (bug AddDate dari
	// tanggal 31).
	rows := []chronoscalc.Candle{
		{Date: "2021-11-11", Close: 100},
		{Date: "2026-11-30", Close: 110},
		{Date: "2026-12-10", Close: 120},
	}
	got := trimSeasonYears(rows, 5)
	if len(got) != len(rows) || got[0].Date != "2021-11-11" {
		t.Fatalf("trim = %+v, mau mulai 2021-11-11", got)
	}
}

func TestSeasonCountsSixtyMonths(t *testing.T) {
	// 5 tahun penuh + bulan berjalan: November 2021 masih punya close akhir
	// bulan, jadi harus ada 60 return bulanan (Des 2021 s/d Nov 2026).
	start := time.Date(2021, 11, 11, 0, 0, 0, 0, time.UTC)
	rows := make([]chronoscalc.Candle, 0, 1856)
	for d := start; !d.After(time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC)); d = d.AddDate(0, 0, 1) {
		rows = append(rows, chronoscalc.Candle{
			Date: d.Format(chronoscalc.DateLayout), Pair: "TESTIDR",
			Open: 100, High: 200, Low: 1, Close: 100 + float64(d.Day()), Volume: 1,
		})
	}
	res := Analyze(rows, params([]int{20, 50}, 20, 50))
	if res.Season == nil {
		t.Fatalf("seasonality nil: %q", res.Reason.Season)
	}
	if res.Season.Months != 60 {
		t.Errorf("months = %d, mau 60", res.Season.Months)
	}
	if res.Season.Years != 5 {
		t.Errorf("years = %d, mau 5", res.Season.Years)
	}
}

func TestChartBlock(t *testing.T) {
	closes := make([]float64, 0, 140)
	for i := 0; i < 140; i++ {
		closes = append(closes, 100+20*math.Sin(2*math.Pi*float64(i)/40)+float64(i)*0.1)
	}
	res := Analyze(makeRows(closes), params([]int{20, 50}, 20, 50))
	if res.Chart == nil {
		t.Fatalf("chart nil: %q", res.Reason.Chart)
	}
	if res.Chart.Days != chartCandles || len(res.Chart.Points) != chartCandles {
		t.Errorf("chart days/points = %d/%d, mau %d", res.Chart.Days, len(res.Chart.Points), chartCandles)
	}
	if len(res.Chart.Fast) != chartCandles || len(res.Chart.Slow) != chartCandles {
		t.Errorf("seri EMA = %d/%d, mau %d", len(res.Chart.Fast), len(res.Chart.Slow), chartCandles)
	}
	last := res.Chart.Points[len(res.Chart.Points)-1]
	if math.Abs(last.Close-closes[len(closes)-1]) > 1e-9 {
		t.Errorf("close terakhir chart = %v, mau %v", last.Close, closes[len(closes)-1])
	}
	if res.Chart.EMAFast != 20 || res.Chart.EMASlow != 50 {
		t.Errorf("periode overlay = %d/%d", res.Chart.EMAFast, res.Chart.EMASlow)
	}
}

func TestChartTooShort(t *testing.T) {
	res := Analyze(makeRows([]float64{100}), params([]int{20, 50}, 20, 50))
	if res.Chart != nil {
		t.Fatalf("chart harus nil: %+v", res.Chart)
	}
	if !strings.Contains(res.Reason.Chart, "2 candle") {
		t.Errorf("alasan = %q", res.Reason.Chart)
	}
}

func TestChartDaysCustom(t *testing.T) {
	p := params([]int{20, 50}, 20, 50)
	p.ChartDays = 30
	res := Analyze(makeRows(trendCloses(140, 100, 0.5)), p)
	if res.Chart == nil {
		t.Fatalf("chart nil: %q", res.Reason.Chart)
	}
	if res.Chart.Days != 30 || len(res.Chart.Points) != 30 {
		t.Errorf("chart days/points = %d/%d, mau 30", res.Chart.Days, len(res.Chart.Points))
	}
	if len(res.Chart.Fast) != 30 || len(res.Chart.Slow) != 30 {
		t.Errorf("seri EMA = %d/%d, mau 30", len(res.Chart.Fast), len(res.Chart.Slow))
	}
	// Tanpa ChartDays (0) tetap pakai default 90.
	res = Analyze(makeRows(trendCloses(140, 100, 0.5)), params([]int{20, 50}, 20, 50))
	if res.Chart == nil || res.Chart.Days != chartCandles {
		t.Errorf("default chart days = %+v, mau %d", res.Chart, chartCandles)
	}
}
