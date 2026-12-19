package render

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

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

// newBrailleCanvas membuat kanvas sel braille berukuran plotW x chartRows.
// Setiap byte adalah bitmask delapan titik pada satu sel.
func newBrailleCanvas(plotW int) [][]byte {
	c := make([][]byte, plotW)
	for i := range c {
		c[i] = make([]byte, chartRows)
	}
	return c
}

// brailleDots memetakan (kolom, baris) titik ke bit braille.
//
//	1 4
//	2 5
//	3 6
//	7 8
var brailleDots = [4][2]byte{
	{0x01, 0x08},
	{0x02, 0x10},
	{0x04, 0x20},
	{0x40, 0x80},
}

// drawBrailleSeries menginterpolasi nilai ke lebar titik lalu menyambung
// titik-titik berurutan dengan garis supaya kurva tidak putus.
func drawBrailleSeries(canvas [][]byte, values []float64, lo, hi float64, dotW, dotH int) {
	if len(canvas) == 0 || len(values) == 0 || dotW <= 0 || dotH <= 0 {
		return
	}
	prevX, prevY := -1, -1
	for x := 0; x < dotW; x++ {
		idx := 0
		if dotW > 1 {
			idx = int(math.Round(float64(x) * float64(len(values)-1) / float64(dotW-1)))
		}
		y := chartRow(values[idx], lo, hi, dotH)
		if prevX >= 0 {
			drawBrailleLine(canvas, prevX, prevY, x, y)
		}
		setBraille(canvas, x, y)
		prevX, prevY = x, y
	}
}

// drawBrailleDots menggambar satu titik per sel (setiap dua titik horizontal)
// tanpa menyambung. EMA jadi garis putus-putus yang tetap terbaca tanpa
// menutupi garis harga.
func drawBrailleDots(canvas [][]byte, values []float64, lo, hi float64, dotW, dotH int) {
	if len(canvas) == 0 || len(values) == 0 || dotW <= 0 || dotH <= 0 {
		return
	}
	for x := 0; x < dotW; x += 4 {
		idx := 0
		if dotW > 1 {
			idx = int(math.Round(float64(x) * float64(len(values)-1) / float64(dotW-1)))
		}
		setBraille(canvas, x, chartRow(values[idx], lo, hi, dotH))
	}
}

// drawBrailleLine menggambar garis Bresenham di kanvas titik.
func drawBrailleLine(canvas [][]byte, x0, y0, x1, y1 int) {
	dx := absInt(x1 - x0)
	sx := 1
	if x0 > x1 {
		sx = -1
	}
	dy := -absInt(y1 - y0)
	sy := 1
	if y0 > y1 {
		sy = -1
	}
	err := dx + dy
	for {
		setBraille(canvas, x0, y0)
		if x0 == x1 && y0 == y1 {
			return
		}
		e2 := 2 * err
		if e2 >= dy {
			err += dy
			x0 += sx
		}
		if e2 <= dx {
			err += dx
			y0 += sy
		}
	}
}

func setBraille(canvas [][]byte, x, y int) {
	cellX, cellY := x/2, y/4
	if cellX < 0 || cellX >= len(canvas) || cellY < 0 || cellY >= len(canvas[cellX]) {
		return
	}
	canvas[cellX][cellY] |= brailleDots[y%4][x%2]
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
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

func compactMoney(v float64) string { return compactMoneyQuote(v, market.QuoteIDR) }

// compactLabel memilih format sumbu grafik sesuai pasar. Saham IDX memakai
// ribuan biasa ("5.900") karena "rb" terasa aneh untuk harga saham; kripto
// tetap rb/jt/M dan USDT memakai K/M.
func compactLabel(v float64, sym market.Symbol) string {
	if sym.Market == market.US {
		return MoneyQuote(v, sym.Quote)
	}
	if sym.Market == market.IDX {
		abs := math.Abs(v)
		if abs >= 1e6 {
			return trimFrac(v/1e6, 2) + " jt"
		}
		return groupThousands(strconv.FormatFloat(v, 'f', 0, 64))
	}
	return compactMoneyQuote(v, sym.Quote)
}

// compactMoneyQuote memadatkan label sumbu grafik. IDR memakai satuan
// rb/jt/M; USDT memakai K/M (tanpa "rb"/"jt") dan angka kecil tetap
// desimal adaptif supaya koin murah tidak jadi "0,00".
func compactMoneyQuote(v float64, quote string) string {
	abs := math.Abs(v)
	if quote == market.QuoteUSDT {
		switch {
		case abs >= 1e9:
			return trimFrac(v/1e9, 2) + " G"
		case abs >= 1e6:
			return trimFrac(v/1e6, 2) + " M"
		case abs >= 1e3:
			return trimFrac(v/1e3, 1) + " K"
		default:
			return MoneyQuote(v, quote)
		}
	}
	switch {
	case abs >= 1e9:
		return trimFrac(v/1e9, 2) + " M"
	case abs >= 1e6:
		return trimFrac(v/1e6, 1) + " jt"
	case abs >= 1e3:
		return trimFrac(v/1e3, 1) + " rb"
	default:
		// Nilai kecil memakai presisi adaptif MoneyQuote supaya koin
		// receh tidak menjadi "0" dari trimFrac 2 desimal.
		return MoneyQuote(v, quote)
	}
}

func trimFrac(v float64, prec int) string {
	s := fmt.Sprintf("%.*f", prec, v)
	s = strings.TrimRight(s, "0")
	s = strings.TrimRight(s, ".")
	return strings.Replace(s, ".", ",", 1)
}
