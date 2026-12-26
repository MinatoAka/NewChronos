package render

import (
	"fmt"
	"math"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/MinatoAka/NewChronos/internal/market"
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
	out = append(out, o.chartMetaLines(c, w)...)
	out = append(out, o.chartPlot(c, w, r.Symbol)...)
	return out
}

// chartMetaLines menyusun baris keterangan chart. Tiap item legenda
// diberi warna yang sama dengan serinya di plot — close biru (Accent),
// EMA cepat hijau (Up), EMA lambat kuning (Warn) — supaya pembaca
// langsung bisa mencocokkan tanpa menghafal warna. Rentang tanggal dan
// pemisah tetap redup. Kata dibungkus per kata seperti wrapText, jadi
// lebar sempit tetap aman.
func (o Options) chartMetaLines(c *report.ChartBlock, w int) []string {
	first, _ := chartDate(c.Points[0].Date)
	last, _ := chartDate(c.Points[len(c.Points)-1].Date)
	closeCh, fastCh, slowCh := "●", "·", "+"
	if o.ASCII {
		closeCh, fastCh = "*", "o"
	}

	// token adalah satu kata legenda. gap adalah spasi sebelum kata itu
	// saat masih satu baris; di awal baris baru gap dibuang.
	type token struct {
		gap    string
		plain  string
		styled string
	}
	var tokens []token
	add := func(gap, plain string, style lipgloss.Style) {
		tokens = append(tokens, token{gap, plain, o.st(style, plain)})
	}
	for i, word := range strings.Fields(first) {
		gap := " "
		if i == 0 {
			gap = ""
		}
		add(gap, word, o.Styles.Dim)
	}
	add(" ", "–", o.Styles.Dim)
	for _, word := range strings.Fields(last) {
		add(" ", word, o.Styles.Dim)
	}
	add("  ", "·", o.Styles.Dim)
	add(" ", closeCh, o.Styles.Accent)
	add(" ", "close", o.Styles.Accent)
	if c.EMAFast > 0 && len(c.Fast) == len(c.Points) {
		add("   ", fastCh, o.Styles.Up)
		add(" ", fmt.Sprintf("ema%d", c.EMAFast), o.Styles.Up)
	}
	if c.EMASlow > 0 && len(c.Slow) == len(c.Points) {
		add("   ", slowCh, o.Styles.Warn)
		add(" ", fmt.Sprintf("ema%d", c.EMASlow), o.Styles.Warn)
	}

	var lines []string
	cur, curW := "", 0
	for _, tok := range tokens {
		tw := lipgloss.Width(tok.plain)
		if curW > 0 && curW+lipgloss.Width(tok.gap)+tw > w {
			lines = append(lines, cur)
			cur, curW = tok.styled, tw
			continue
		}
		if curW > 0 {
			cur += tok.gap
			curW += lipgloss.Width(tok.gap)
		}
		cur += tok.styled
		curW += tw
	}
	if cur != "" {
		lines = append(lines, cur)
	}
	return lines
}

func (o Options) chartPlot(c *report.ChartBlock, w int, sym market.Symbol) []string {
	lo, hi := chartBounds(c)
	minLbl, maxLbl := compactLabel(lo, sym), compactLabel(hi, sym)
	labelW := len(minLbl)
	if len(maxLbl) > labelW {
		labelW = len(maxLbl)
	}

	plotW := w - labelW - 2
	if plotW < 8 {
		plotW = 8
	}

	// Unicode memakai braille supaya garis terlihat halus (2x4 titik per
	// sel). Mode ASCII tetap memakai plot sel lama agar output murni ASCII.
	cellAt := o.brailleCellAt(c, lo, hi, plotW)
	if o.ASCII {
		cellAt = o.asciiCellAt(c, lo, hi, plotW)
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
			ch, style := cellAt(x, row)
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

// asciiCellAt menyiapkan plot sel lama untuk mode --ascii.
func (o Options) asciiCellAt(c *report.ChartBlock, lo, hi float64, plotW int) func(x, row int) (string, lipgloss.Style) {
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
	return func(x, row int) (string, lipgloss.Style) { return o.chartCell(cells[x][row]) }
}

// brailleCellAt menggambar tiga seri ke kanvas braille. Harga tampil
// sebagai bulatan besar, EMA sebagai titik braille; kalau bertumpuk harga
// yang menang.
func (o Options) brailleCellAt(c *report.ChartBlock, lo, hi float64, plotW int) func(x, row int) (string, lipgloss.Style) {
	dotW, dotH := plotW*2, chartRows*4
	closeM := newBrailleCanvas(plotW)
	fastM := newBrailleCanvas(plotW)
	slowM := newBrailleCanvas(plotW)

	drawBrailleSeries(closeM, chartValues(c.Points), lo, hi, dotW, dotH)
	if len(c.Fast) == len(c.Points) {
		drawBrailleDots(fastM, c.Fast, lo, hi, dotW, dotH)
	}
	if len(c.Slow) == len(c.Points) {
		drawBrailleDots(slowM, c.Slow, lo, hi, dotW, dotH)
	}

	return func(x, row int) (string, lipgloss.Style) {
		if closeM[x][row] != 0 {
			// Harga digambar sebagai bulatan besar supaya beda jelas dari
			// titik-titik EMA, termasuk saat warna tidak terlihat.
			return "●", o.Styles.Accent
		}
		mask := fastM[x][row] | slowM[x][row]
		if mask == 0 {
			return " ", o.Styles.Dim
		}
		if fastM[x][row] != 0 {
			return string(rune(0x2800 + int(mask))), o.Styles.Up
		}
		return string(rune(0x2800 + int(mask))), o.Styles.Warn
	}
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
			return "o", o.Styles.Up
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
