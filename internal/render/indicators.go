// Package render mengubah Report menjadi teks murni (atau berwarna) yang
// dipakai bersama oleh TUI, mode --plain, dan pratinjau.
package render

import (
	"fmt"

	"github.com/charmbracelet/lipgloss"

	"github.com/MinatoAka/NewChronos/internal/report"
)

func (o Options) smaLines(r report.Report, w int) []string {
	if len(r.SMA) == 0 {
		return o.wrapStyled("SMA  n/a ("+o.reason(r.SMAReason, "data belum cukup")+")", w, o.Styles.Dim)
	}
	chunks := make([]string, 0, len(r.SMA))
	for _, s := range r.SMA {
		if !s.Available {
			chunks = append(chunks, fmt.Sprintf("%d  %s", s.Period, o.st(o.Styles.Dim, "n/a")))
			continue
		}
		arrow, style := "↑", o.Styles.Up
		if s.Value > r.Close {
			arrow, style = "↓", o.Styles.Down
		}
		if o.ASCII {
			arrow = "^"
			if s.Value > r.Close {
				arrow = "v"
			}
		}
		chunks = append(chunks, fmt.Sprintf("%d  %s %s", s.Period, MoneyQuote(s.Value, quoteOf(r)), o.st(style, arrow)))
	}
	return pack(label("SMA", o), chunks, w)
}
func (o Options) emaLines(r report.Report, w int) []string {
	if r.EMA == nil {
		return o.wrapStyled("EMA  n/a ("+o.reason(r.EMAReason, "data belum cukup")+")", w, o.Styles.Dim)
	}
	chunks := []string{
		fmt.Sprintf("%d  %s", r.EMA.Fast, MoneyQuote(r.EMA.FastValue, quoteOf(r))),
		fmt.Sprintf("%d  %s", r.EMA.Slow, MoneyQuote(r.EMA.SlowValue, quoteOf(r))),
		"tren " + o.st(o.trendStyle(r.EMA.Trend), r.EMA.Trend),
	}
	return pack(label("EMA", o), chunks, w)
}
func (o Options) trendStyle(trend string) lipgloss.Style {
	switch trend {
	case "Bullish":
		return o.Styles.Up
	case "Bearish":
		return o.Styles.Down
	default:
		return o.Styles.Dim
	}
}
func (o Options) crossLines(r report.Report, w int) []string {
	if r.Cross == nil {
		if r.CrossReason != "" {
			return o.wrapStyled("Cross  n/a ("+r.CrossReason+")", w, o.Styles.Dim)
		}
		return o.wrapStyled("Cross —  (tidak ada cross fresh)", w, o.Styles.Dim)
	}
	kind := "golden"
	style := o.Styles.Up
	if r.Cross.Kind == "death" {
		kind, style = "death", o.Styles.Down
	}
	when := fmt.Sprintf("%d candle lalu", r.Cross.BarsAgo)
	if r.Cross.BarsAgo == 0 {
		when = "candle terakhir"
	}
	raw := "Cross  " + kind + " · " + when
	if r.Cross.PriceSide != "" && r.EMA != nil {
		raw += " · harga di " + r.Cross.PriceSide + " EMA" + fmt.Sprint(r.EMA.Fast)
	}
	return o.wrapStyled(raw, w, style)
}
