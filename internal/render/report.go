// Package render mengubah Report menjadi teks murni (atau berwarna) yang
// dipakai bersama oleh TUI, mode --plain, dan pratinjau.
//
// Renderer tidak tahu lebar layar selain Options.Width. Semua pemotongan dan
// penyesuaian chart terjadi di sini, jadi pane TUI tidak perlu memotong paksa.
package render

import (
	"fmt"
	"math"
	"sort"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/MinatoAka/NewChronos/internal/market"
	"github.com/MinatoAka/NewChronos/internal/report"
)

// Styles adalah set gaya opsional. Enabled=false menghasilkan teks polos.
type Styles struct {
	Enabled bool
	Title   lipgloss.Style
	Dim     lipgloss.Style
	Up      lipgloss.Style
	Down    lipgloss.Style
	Accent  lipgloss.Style
	Warn    lipgloss.Style
}

// Options mengatur lebar dan tampilan laporan.
type Options struct {
	Width  int
	Styles Styles
	ASCII  bool
}

func (o Options) width() int {
	if o.Width < 24 {
		return 24
	}
	return o.Width
}

func (o Options) st(style lipgloss.Style, v string) string {
	if !o.Styles.Enabled {
		return v
	}
	return style.Render(v)
}

func (o Options) upDown(v float64) lipgloss.Style {
	if v < 0 {
		return o.Styles.Down
	}
	return o.Styles.Up
}

func (o Options) reason(given, fallback string) string {
	if given != "" {
		return given
	}
	return fallback
}

// quoteOf mengembalikan quote simbol laporan; simbol lama tanpa Quote
// dianggap IDR supaya laporan yang tersimpan tidak berubah tampilannya.
func quoteOf(r report.Report) string {
	if r.Symbol.Quote == "" {
		return market.QuoteIDR
	}
	return r.Symbol.Quote
}

// Lines menghasilkan laporan sebagai baris-baris tanpa newline.
func Lines(r report.Report, o Options) []string {
	w := o.width()
	var out []string

	out = append(out, o.st(o.Styles.Title, r.Symbol.String()))
	meta := []string{r.Source, "profil " + r.Profile, "cache " + report.FormatDuration(r.CacheAge)}
	if r.Adjusted {
		meta = append(meta, "adjusted ya")
	} else {
		meta = append(meta, "adjusted tidak")
	}
	if r.AsOf != "" {
		meta = append(meta, r.AsOf)
	}
	out = append(out, wrapParts(meta, w, o.Styles.Dim, o.Styles.Enabled)...)

	price := o.st(o.Styles.Title, MoneyQuote(r.Close, quoteOf(r)))
	move := Pct(r.ChangePct, true)
	out = append(out, price+"  "+o.st(o.upDown(r.ChangePct), "("+move+")"))
	out = append(out, "")

	out = append(out, o.chartLines(r, w)...)
	out = append(out, "")
	out = append(out, o.smaLines(r, w)...)
	out = append(out, o.emaLines(r, w)...)
	out = append(out, o.crossLines(r, w)...)
	out = append(out, "")

	out = append(out, o.srLines(r, w)...)
	out = append(out, "")

	out = append(out, o.seasonLines(r, w)...)

	if len(r.Notes) > 0 {
		out = append(out, "")
		out = append(out, o.st(o.Styles.Dim, "catatan:"))
		for _, n := range r.Notes {
			for i, ln := range wrapText(n, w-6) {
				prefix := "    "
				if i == 0 {
					prefix = "  - "
				}
				out = append(out, prefix+o.st(o.Styles.Dim, ln))
			}
		}
	}
	if o.ASCII {
		out = asciiFold(out)
	}
	return out
}

// asciiFold mengganti sisa karakter non-ASCII supaya mode --ascii benar-benar
// aman di terminal/font terbatas.
func asciiFold(lines []string) []string {
	for i := range lines {
		lines[i] = ASCIIString(lines[i])
	}
	return lines
}

var asciiReplacer = strings.NewReplacer(
	"·", "-", "μ", "avg", "•", "-", "▸", ">", "◆", "*",
	"█", "#", "─", "-", "┼", "+", "↑", "^", "↓", "v",
	"—", "-", "–", "-", "≥", ">=", "…", "...", "×", "x",
	"⚠", "!", "←", "<", "→", ">", "│", "|", "╭", "+", "╮", "+",
	"╰", "+", "╯", "+", "›", ">", "●", "*", "└", "+", "┘", "+", "┤", "+",
)

// ASCIIString mengganti karakter dekoratif non-ASCII menjadi padanan ASCII.
// Escape ANSI tidak tersentuh karena semuanya ASCII.
func ASCIIString(s string) string { return asciiReplacer.Replace(s) }

// String menggabungkan Lines dengan newline.
func String(r report.Report, o Options) string {
	return strings.Join(Lines(r, o), "\n")
}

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

func (o Options) heading(text string, w int) []string {
	return o.wrapStyled(text, w, o.Styles.Accent)
}

func (o Options) wrapStyled(text string, w int, style lipgloss.Style) []string {
	lines := wrapText(text, w)
	if !o.Styles.Enabled {
		return lines
	}
	for i := range lines {
		lines[i] = style.Render(lines[i])
	}
	return lines
}

func (o Options) srLines(r report.Report, w int) []string {
	head := "S&R mingguan"
	if r.SR == nil {
		reason := o.reason(r.SRReason, "butuh >=10 minggu")
		return append(o.heading(head, w), o.wrapStyled("  n/a ("+reason+")", w, o.Styles.Dim)...)
	}
	head += fmt.Sprintf(" · %d minggu · tol %s", r.SR.Weeks, Pct(r.SR.TolerancePct, false))
	if r.SR.ClusterTolerancePct > 0 {
		head += " · cluster " + Pct(r.SR.ClusterTolerancePct, false)
	}
	out := o.heading(head, w)
	if len(r.SR.Levels) == 0 {
		return append(out, o.wrapStyled("  n/a (tidak ada level terdeteksi)", w, o.Styles.Dim)...)
	}
	q := quoteOf(r)

	priceW := lipgloss.Width(MoneyQuote(r.Close, q))
	for _, lv := range r.SR.Levels {
		if n := lipgloss.Width(MoneyQuote(lv.Price, q)); n > priceW {
			priceW = n
		}
	}
	distW := 0
	for _, lv := range r.SR.Levels {
		if n := len(Pct(lv.DistancePct, true)); n > distW {
			distW = n
		}
	}
	touchW := 0
	for _, lv := range r.SR.Levels {
		if lv.Touches <= 0 {
			continue
		}
		if n := lipgloss.Width(fmt.Sprintf("disentuh %dx", lv.Touches)); n > touchW {
			touchW = n
		}
	}
	// Tampilkan kolom sentuhan hanya kalau masih muat tanpa axis. Di layar
	// sempit, ladder lebih penting daripada keterangan tambahan.
	showTouches := touchW > 0 && w >= priceW+distW+10+touchW

	reserve := 22
	if showTouches {
		reserve += 2 + touchW
	}
	axisW := 0
	if w >= priceW+reserve+8 {
		axisW = w - priceW - reserve
		axisW = clamp(axisW, 8, 22)
	}

	lo, hi := r.Close, r.Close
	for _, lv := range r.SR.Levels {
		lo = math.Min(lo, lv.Price)
		hi = math.Max(hi, lv.Price)
	}
	pos := func(v float64) int {
		if axisW <= 1 || hi <= lo {
			return 0
		}
		p := int(math.Round((v - lo) / (hi - lo) * float64(axisW-1)))
		return clamp(p, 0, axisW-1)
	}

	sorted := append([]report.SRLevel(nil), r.SR.Levels...)
	for i := 1; i < len(sorted); i++ {
		for j := i; j > 0 && sorted[j].Price > sorted[j-1].Price; j-- {
			sorted[j], sorted[j-1] = sorted[j-1], sorted[j]
		}
	}

	mk := "●"
	if o.ASCII {
		mk = "*"
	}
	priceLine := func() string {
		line := "  " + padLeft(MoneyQuote(r.Close, q), priceW) + "  " + o.st(o.Styles.Accent, "▸ ") + "  "
		if axisW > 0 {
			line += o.st(o.Styles.Accent, axis(axisW, pos(r.Close), "◆", o.ASCII))
			line += "  "
		}
		line += o.st(o.Styles.Accent, "harga")
		return line
	}
	// Sisipkan garis harga di urutan yang benar: setelah level di atas harga,
	// sebelum level di bawah harga. Dulu semua level selalu di atas close,
	// jadi menaruhnya di akhir tidak terlihat salah.
	emitted := false
	for _, lv := range sorted {
		if !emitted && lv.Price <= r.Close {
			out = append(out, priceLine())
			emitted = true
		}
		line := "  " + padLeft(MoneyQuote(lv.Price, q), priceW) + "  " + lv.Label + "  "
		if axisW > 0 {
			line += axis(axisW, pos(lv.Price), mk, o.ASCII)
			line += "  "
		}
		line += padRight(Pct(lv.DistancePct, true), distW)
		if showTouches {
			line += "  " + fmt.Sprintf("disentuh %dx", lv.Touches)
		}
		out = append(out, o.st(o.Styles.Dim, line))
	}
	if !emitted {
		out = append(out, priceLine())
	}
	return out
}

func axis(width, at int, marker string, ascii bool) string {
	dot := "·"
	if ascii {
		dot = "."
	}
	var b strings.Builder
	for i := 0; i < width; i++ {
		if i == at {
			b.WriteString(marker)
		} else {
			b.WriteString(dot)
		}
	}
	return b.String()
}

func (o Options) seasonLines(r report.Report, w int) []string {
	if r.Season == nil || len(r.Season.Rows) == 0 {
		reason := o.reason(r.SeasonReason, "butuh >=365 candle")
		return append(o.heading("Seasonality", w),
			o.wrapStyled("  n/a ("+reason+")", w, o.Styles.Dim)...)
	}
	months := r.Season.Months
	if months == 0 {
		months = len(r.Season.Rows)
	}
	head := fmt.Sprintf("Seasonality · %d tahun · %d bulan", r.Season.Years, months)
	out := o.heading(head, w)

	maxAbs := 0.0
	for _, row := range r.Season.Rows {
		maxAbs = math.Max(maxAbs, math.Abs(row.Mean))
		maxAbs = math.Max(maxAbs, math.Abs(row.Median))
	}
	if maxAbs == 0 {
		maxAbs = 1
	}

	halfW := (w - 46) / 2
	halfW = clamp(halfW, 0, 16)
	if halfW < 4 {
		halfW = 0
	}

	rows := append([]report.SeasonRow(nil), r.Season.Rows...)
	sort.SliceStable(rows, func(i, j int) bool { return rows[i].Mean > rows[j].Mean })

	meanLbl, medLbl := "μ", "m"
	if o.ASCII {
		meanLbl, medLbl = "avg", "med"
	}

	for _, row := range rows {
		name := fmt.Sprintf("%-3s", Month(int(row.Month)))
		style := o.upDown(row.Mean)
		if halfW == 0 {
			parts := []string{
				name,
				fmt.Sprintf("%s %s", meanLbl, Pct(row.Mean, true)),
				fmt.Sprintf("%s %s", medLbl, Pct(row.Median, true)),
				fmt.Sprintf("n=%d", row.N),
				fmt.Sprintf("win %.0f%%", row.Winrate),
			}
			wrapped := wrapPartsPlain(parts, w-5, "  ")
			for i, ln := range wrapped {
				if i > 0 {
					ln = "     " + ln
				}
				out = append(out, o.st(style, ln))
			}
			continue
		}
		metrics := fmt.Sprintf("%s %s  %s %s  n=%d  win %.0f%%",
			meanLbl, Pct(row.Mean, true), medLbl, Pct(row.Median, true), row.N, row.Winrate)
		bar := seasonBar(row.Mean, row.Median, halfW, maxAbs, o.ASCII)
		out = append(out, name+"  "+o.st(style, bar)+"  "+o.st(o.Styles.Dim, metrics))
	}

	if halfW > 0 {
		axisLine := strings.Repeat(ifElse(o.ASCII, "-", "─"), halfW) +
			ifElse(o.ASCII, "+", "┼") +
			strings.Repeat(ifElse(o.ASCII, "-", "─"), halfW)
		out = append(out, "     "+o.st(o.Styles.Dim, axisLine))
		out = append(out, "     "+strings.Repeat(" ", halfW)+o.st(o.Styles.Dim, "0%"))
	}

	if len(out) > 0 {
		out = append(out, "")
	}
	ins := r.Insight
	if ins.HasBest {
		out = append(out, o.bullet(w, fmt.Sprintf("Paling cuan (mean): %s (%s)", Month(int(ins.BestMonth)), Pct(ins.BestMean, true)))...)
	}
	if ins.HasWorst {
		out = append(out, o.bullet(w, fmt.Sprintf("Paling rugi (mean): %s (%s)", Month(int(ins.WorstMonth)), Pct(ins.WorstMean, true)))...)
	}
	if ins.HasSteady {
		out = append(out, o.bullet(w, fmt.Sprintf("Paling konsisten (winrate): %s (%.0f%%)", Month(int(ins.SteadyMonth)), ins.SteadyWin))...)
	}
	return out
}

func (o Options) bullet(w int, text string) []string {
	lines := wrapText(text, w-4)
	if len(lines) == 0 {
		return nil
	}
	out := []string{"  " + o.st(o.Styles.Accent, "•") + " " + lines[0]}
	for _, ln := range lines[1:] {
		out = append(out, "    "+o.st(o.Styles.Dim, ln))
	}
	return out
}

func seasonBar(mean, median float64, halfW int, maxAbs float64, ascii bool) string {
	cells := make([]rune, 2*halfW+1)
	for i := range cells {
		cells[i] = ' '
	}
	center := halfW
	col := func(v float64) int {
		c := center + int(math.Round(v/maxAbs*float64(halfW)))
		return clamp(c, 0, len(cells)-1)
	}
	fill := '█'
	marker := '|'
	if ascii {
		fill = '#'
		marker = '|'
	}
	end := col(mean)
	lo, hi := center, end
	if lo > hi {
		lo, hi = hi, lo
	}
	for i := lo; i <= hi; i++ {
		cells[i] = fill
	}
	cells[col(median)] = marker
	return string(cells)
}

func label(name string, o Options) string {
	return o.st(o.Styles.Title, name+" ")
}

// pack menyusun chunk ke baris selebar w dengan indent untuk baris lanjutan.
func pack(prefix string, chunks []string, w int) []string {
	if len(chunks) == 0 {
		return nil
	}
	indent := strings.Repeat(" ", lipgloss.Width(prefix))
	line := prefix
	lineW := lipgloss.Width(prefix)
	var out []string
	for _, c := range chunks {
		cw := lipgloss.Width(c)
		if lineW > len(indent) && lineW+3+cw > w {
			out = append(out, line)
			line = indent + c
			lineW = len(indent) + cw
			continue
		}
		if lineW > len(indent) {
			line += "   "
			lineW += 3
		}
		line += c
		lineW += cw
	}
	return append(out, line)
}

func wrapText(s string, width int) []string {
	if width < 8 {
		width = 8
	}
	words := strings.Fields(s)
	if len(words) == 0 {
		return nil
	}
	var out []string
	line := words[0]
	for _, wd := range words[1:] {
		if len(line)+1+len(wd) > width {
			out = append(out, line)
			line = wd
			continue
		}
		line += " " + wd
	}
	return append(out, line)
}

func wrapParts(parts []string, width int, style lipgloss.Style, enabled bool) []string {
	lines := wrapPartsPlain(parts, width, " · ")
	if enabled {
		for i := range lines {
			lines[i] = style.Render(lines[i])
		}
	}
	return lines
}

func wrapPartsPlain(parts []string, width int, sep string) []string {
	var lines []string
	cur := ""
	for _, p := range parts {
		if p == "" {
			continue
		}
		if cur == "" {
			cur = p
			continue
		}
		if len(cur)+len(sep)+len(p) > width {
			lines = append(lines, cur)
			cur = p
			continue
		}
		cur += sep + p
	}
	if cur != "" {
		lines = append(lines, cur)
	}
	return lines
}

func padLeft(s string, width int) string {
	gap := width - lipgloss.Width(s)
	if gap <= 0 {
		return s
	}
	return strings.Repeat(" ", gap) + s
}

func padRight(s string, width int) string {
	gap := width - lipgloss.Width(s)
	if gap <= 0 {
		return s
	}
	return s + strings.Repeat(" ", gap)
}

func clamp(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func ifElse[T any](cond bool, a, b T) T {
	if cond {
		return a
	}
	return b
}
