package render

import (
	"encoding/csv"
	"fmt"
	"strconv"
	"strings"

	"github.com/MinatoAka/NewChronos/internal/report"
)

// CSV mengekspor report sebagai string CSV yang siap dibuka di spreadsheet.
// Baris kosong dihilangkan. Nilai persen disimpan sebagai desimal (mis. 2,5%
// menjadi 0.025) supaya mudah diolah di spreadsheet.
func CSV(r report.Report) string {
	var b strings.Builder
	w := csv.NewWriter(&b)

	// Header dan metadata
	w.Write([]string{"symbol", r.Symbol.String()})
	w.Write([]string{"source", r.Source})
	w.Write([]string{"profile", r.Profile})
	w.Write([]string{"as_of", r.AsOf})
	w.Write([]string{"close", fnum(r.Close)})
	w.Write([]string{"change_pct", fpct(r.ChangePct)})
	w.Write([]string{"adjusted", strconv.FormatBool(r.Adjusted)})
	w.Write([]string{"cache_age", r.CacheAge.String()})
	w.Write([]string{""}) // baris kosong sebagai pemisah

	// SMA
	if len(r.SMA) > 0 {
		w.Write([]string{"SMA"})
		w.Write([]string{"period", "value", "available"})
		for _, s := range r.SMA {
			w.Write([]string{strconv.Itoa(s.Period), fnum(s.Value), strconv.FormatBool(s.Available)})
		}
		w.Write([]string{""})
	}

	// EMA
	if r.EMA != nil {
		w.Write([]string{"EMA"})
		w.Write([]string{"fast_period", strconv.Itoa(r.EMA.Fast)})
		w.Write([]string{"fast_value", fnum(r.EMA.FastValue)})
		w.Write([]string{"slow_period", strconv.Itoa(r.EMA.Slow)})
		w.Write([]string{"slow_value", fnum(r.EMA.SlowValue)})
		w.Write([]string{"trend", r.EMA.Trend})
		w.Write([]string{""})
	}

	// Cross
	if r.Cross != nil {
		w.Write([]string{"CROSS"})
		w.Write([]string{"kind", r.Cross.Kind})
		w.Write([]string{"bars_ago", strconv.Itoa(r.Cross.BarsAgo)})
		w.Write([]string{"price_side", r.Cross.PriceSide})
		w.Write([]string{""})
	}

	// S&R
	if r.SR != nil {
		w.Write([]string{"SR"})
		w.Write([]string{"weeks", strconv.Itoa(r.SR.Weeks)})
		w.Write([]string{"tolerance_pct", fpct(r.SR.TolerancePct)})
		w.Write([]string{"cluster_tolerance_pct", fpct(r.SR.ClusterTolerancePct)})
		w.Write([]string{"label", "price", "distance_pct", "touches"})
		for _, lv := range r.SR.Levels {
			w.Write([]string{lv.Label, fnum(lv.Price), fpct(lv.DistancePct), strconv.Itoa(lv.Touches)})
		}
		w.Write([]string{""})
	}

	// Chart
	if r.Chart != nil {
		w.Write([]string{"CHART"})
		w.Write([]string{"days", strconv.Itoa(r.Chart.Days)})
		hdr := []string{"date", "close"}
		if len(r.Chart.Fast) == len(r.Chart.Points) {
			hdr = append(hdr, fmt.Sprintf("ema%d", r.Chart.EMAFast))
		}
		if len(r.Chart.Slow) == len(r.Chart.Points) {
			hdr = append(hdr, fmt.Sprintf("ema%d", r.Chart.EMASlow))
		}
		w.Write(hdr)
		for i, p := range r.Chart.Points {
			row := []string{p.Date, fnum(p.Close)}
			if len(r.Chart.Fast) == len(r.Chart.Points) {
				row = append(row, fnum(r.Chart.Fast[i]))
			}
			if len(r.Chart.Slow) == len(r.Chart.Points) {
				row = append(row, fnum(r.Chart.Slow[i]))
			}
			w.Write(row)
		}
		w.Write([]string{""})
	}

	// Seasonality
	if r.Season != nil {
		w.Write([]string{"SEASONALITY"})
		w.Write([]string{"years", strconv.Itoa(r.Season.Years)})
		w.Write([]string{"months", strconv.Itoa(r.Season.Months)})
		w.Write([]string{"month", "mean", "median", "winrate", "n"})
		for _, row := range r.Season.Rows {
			w.Write([]string{row.Month.String(), fpct(row.Mean), fpct(row.Median), fpct(row.Winrate), strconv.Itoa(row.N)})
		}
		w.Write([]string{""})
	}

	// Insight
	ins := r.Insight
	if ins.HasBest || ins.HasWorst || ins.HasSteady {
		w.Write([]string{"INSIGHT"})
		if ins.HasBest {
			w.Write([]string{"best_month", ins.BestMonth.String(), "best_mean", fpct(ins.BestMean)})
		}
		if ins.HasWorst {
			w.Write([]string{"worst_month", ins.WorstMonth.String(), "worst_mean", fpct(ins.WorstMean)})
		}
		if ins.HasSteady {
			w.Write([]string{"steady_month", ins.SteadyMonth.String(), "steady_winrate", fpct(ins.SteadyWin)})
		}
		w.Write([]string{""})
	}

	// Notes
	if len(r.Notes) > 0 {
		w.Write([]string{"NOTES"})
		for _, n := range r.Notes {
			w.Write([]string{n})
		}
	}

	w.Flush()
	return b.String()
}

// fnum memformat float untuk CSV dengan pemisah ribuan dikosongkan.
func fnum(v float64) string {
	if v == 0 {
		return "0"
	}
	// Gunakan format tanpa pemisah ribuan untuk CSV.
	s := strconv.FormatFloat(v, 'f', -1, 64)
	return s
}

// fpct memformat persen (nilai sudah dalam persen, mis. 2.5) menjadi desimal CSV.
func fpct(v float64) string {
	// v adalah persen (2.5), diubah menjadi desimal (0.025)
	return strconv.FormatFloat(v/100, 'f', -1, 64)
}
