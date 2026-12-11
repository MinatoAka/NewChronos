package render

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"

	"github.com/MinatoAka/NewChronos/internal/report"
)

// chartRows adalah tinggi area plot (belum termasuk sumbu dan label tanggal).
const chartRows = 7

// Kode isi sel plot. Angka lebih besar menang saat dua seri menempati sel
// yang sama, jadi harga selalu terlihat di atas garis EMA.
const (
	cellEmpty byte = iota
	cellSlow
	cellFast
	cellClose
)

func (o Options) chartLines(r report.Report, w int) []string {
	head := "Chart"
	if r.Chart == nil || len(r.Chart.Points) < 2 {
		reason := o.reason(r.ChartReason, "butuh minimal 2 candle")
		return append(o.heading(head, w),
			o.wrapStyled("  n/a ("+reason+")", w, o.Styles.Dim)...)
	}

	c := r.Chart
	out := o.heading(fmt.Sprintf("Chart · %d candle", c.Days), w)
	out = append(out, o.wrapStyled(o.chartMeta(c), w, o.Styles.Dim)...)
	out = append(out, o.chartPlot(c, w)...)
	return out
}

func (o Options) chartMeta(c *report.ChartBlock) string {
	first, _ := chartDate(c.Points[0].Date)
	last, _ := chartDate(c.Points[len(c.Points)-1].Date)
	closeCh, fastCh, slowCh := "●", "·", "+"
	if o.ASCII {
		closeCh, fastCh = "*", "."
	}
	items := []string{closeCh + " close"}
	if c.EMAFast > 0 && len(c.Fast) == len(c.Points) {
		items = append(items, fmt.Sprintf("%s ema%d", fastCh, c.EMAFast))
	}
	if c.EMASlow > 0 && len(c.Slow) == len(c.Points) {
		items = append(items, fmt.Sprintf("%s ema%d", slowCh, c.EMASlow))
	}
	return first + " – " + last + "  ·  " + strings.Join(items, "   ")
}

func (o Options) chartPlot(c *report.ChartBlock, w int) []string {
	lo, hi := chartBounds(c)
	minLbl, maxLbl := compactMoney(lo), compactMoney(hi)
	labelW := len(minLbl)
	if len(maxLbl) > labelW {
		labelW = len(maxLbl)
	}

	plotW := w - labelW - 2
	if plotW < 8 {
		plotW = 8
	}
	cells := make([][]byte, plotW)
	for i := range cells {
		cells[i] = make([]byte, chartRows)
	}
	drawSeries(cells, chartValues(c.Points), cellClose, lo, hi)
	if len(c.Fast) == len(c.Points) {
		drawSeries(cells, c.Fast, cellFast, lo, hi)
	}
	if len(c.Slow) == len(c.Points) {
		drawSeries(cells, c.Slow, cellSlow, lo, hi)
	}

	out := make([]string, 0, chartRows+3)
	for row := 0; row < chartRows; row++ {
		label := ""
		switch row {
		case 0:
			label = maxLbl
		case chartRows - 1:
			label = minLbl
		}
		axis := "│"
		if row == 0 || row == chartRows-1 {
			axis = "┤"
		}
		if o.ASCII {
			if axis == "┤" {
				axis = "+"
			} else {
				axis = "|"
			}
		}
		var b strings.Builder
		b.WriteString(o.st(o.Styles.Dim, strings.Repeat(" ", labelW-len(label))+label+" "+axis))
		for x := 0; x < plotW; x++ {
			ch, style := o.chartCell(cells[x][row])
			b.WriteString(o.st(style, ch))
		}
		out = append(out, b.String())
	}

	corner, hz := "└", "─"
	if o.ASCII {
		corner, hz = "+", "-"
	}
	out = append(out, o.st(o.Styles.Dim,
		strings.Repeat(" ", labelW+1)+corner+strings.Repeat(hz, plotW)))

	left, _ := chartDate(c.Points[0].Date)
	right, _ := chartDate(c.Points[len(c.Points)-1].Date)
	avail := labelW + 2 + plotW
	indent := labelW + 2
	space := avail - indent - len(left) - len(right)
	if space < 1 {
		// Layar sempit: pakai tanggal pendek dd/mm.
		left = chartShortDate(c.Points[0].Date)
		right = chartShortDate(c.Points[len(c.Points)-1].Date)
		space = avail - indent - len(left) - len(right)
	}
	if space < 1 {
		return out
	}
	out = append(out, o.st(o.Styles.Dim,
		strings.Repeat(" ", indent)+left+strings.Repeat(" ", space)+right))
	return out
}

func (o Options) chartCell(kind byte) (string, lipgloss.Style) {
	switch kind {
	case cellClose:
		if o.ASCII {
			return "*", o.Styles.Accent
		}
		return "●", o.Styles.Accent
	case cellFast:
		if o.ASCII {
			return ".", o.Styles.Up
		}
		return "·", o.Styles.Up
	case cellSlow:
		return "+", o.Styles.Warn
	default:
		return " ", o.Styles.Dim
	}
}

// drawSeries memetakan nilai ke kolom lalu mengisi sel vertikal di antara dua
// kolom supaya garis tidak putus saat harga bergerak lebih dari satu baris.
func drawSeries(cells [][]byte, values []float64, kind byte, lo, hi float64) {
	if len(cells) == 0 || len(values) == 0 {
		return
	}
	prev := -1
	for x := range cells {
		idx := 0
		if len(cells) > 1 {
			idx = int(math.Round(float64(x) * float64(len(values)-1) / float64(len(cells)-1)))
		}
		row := chartRow(values[idx], lo, hi, len(cells[x]))
		if prev >= 0 {
			from, to := prev, row
			if from > to {
				from, to = to, from
			}
			for y := from; y <= to; y++ {
				if kind > cells[x][y] {
					cells[x][y] = kind
				}
			}
		}
		if kind > cells[x][row] {
			cells[x][row] = kind
		}
		prev = row
	}
}

func chartRow(v, lo, hi float64, rows int) int {
	if rows <= 1 || hi <= lo {
		return rows / 2
	}
	row := int(math.Round((hi - v) / (hi - lo) * float64(rows-1)))
	if row < 0 {
		return 0
	}
	if row >= rows {
		return rows - 1
	}
	return row
}

func chartValues(points []report.ChartPoint) []float64 {
	out := make([]float64, len(points))
	for i, p := range points {
		out[i] = p.Close
	}
	return out
}

func chartBounds(c *report.ChartBlock) (lo, hi float64) {
	lo, hi = math.Inf(1), math.Inf(-1)
	take := func(v float64) {
		if v < lo {
			lo = v
		}
		if v > hi {
			hi = v
		}
	}
	for _, p := range c.Points {
		take(p.Close)
	}
	if len(c.Fast) == len(c.Points) {
		for _, v := range c.Fast {
			take(v)
		}
	}
	if len(c.Slow) == len(c.Points) {
		for _, v := range c.Slow {
			take(v)
		}
	}
	if math.IsInf(lo, 1) || math.IsInf(hi, -1) {
		return 0, 0
	}
	return lo, hi
}

func chartDate(raw string) (string, bool) {
	t, err := time.Parse("2006-01-02", raw)
	if err != nil {
		return raw, false
	}
	return fmt.Sprintf("%d %s %d", t.Day(), Month(int(t.Month())), t.Year()), true
}

func chartShortDate(raw string) string {
	t, err := time.Parse("2006-01-02", raw)
	if err != nil {
		if len(raw) > 5 {
			return raw[:5]
		}
		return raw
	}
	return fmt.Sprintf("%02d/%02d", t.Day(), int(t.Month()))
}

func compactMoney(v float64) string {
	abs := math.Abs(v)
	switch {
	case abs >= 1e9:
		return trimFrac(v/1e9, 2) + " M"
	case abs >= 1e6:
		return trimFrac(v/1e6, 1) + " jt"
	case abs >= 1e3:
		return trimFrac(v/1e3, 1) + " rb"
	default:
		return trimFrac(v, 2)
	}
}

func trimFrac(v float64, prec int) string {
	s := fmt.Sprintf("%.*f", prec, v)
	s = strings.TrimRight(s, "0")
	s = strings.TrimRight(s, ".")
	return strings.Replace(s, ".", ",", 1)
}
