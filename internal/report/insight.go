package report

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
