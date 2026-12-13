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
	// HideSeasonGraph menyembunyikan grafik seasonality (lencana winrate
	// bulanan dan donat ringkasan). Tabel tetap tampil sebagai teks,
	// termasuk kolom win. TUI memakainya saat sidebar aktif supaya pane
	// laporan tidak penuh grafik.
	HideSeasonGraph bool
	// HideDupMeta menyembunyikan hanya item meta yang sudah tampil di
	// footer TUI (sumber, cache, adjusted) dari baris meta di bawah
	// judul simbol. Profil dan asof tetap tampil supaya bagian atas
	// laporan tidak terlalu pendek. Mode --plain tidak punya footer,
	// jadi semua item tetap tampil di sana.
	HideDupMeta bool
	// Title menimpa baris judul pertama laporan (default symbol).
	// TUI memakainya untuk menampilkan nama lengkap saham di dalam
	// laporan, sementara header atas dan mode --plain tetap symbol.
	Title string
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

	// Default judul laporan memakai nama resmi bila sumber
	// menyediakannya (DisplayName); TUI bisa menimpanya dengan nama
	// katalog untuk simbol yang belum punya nama resmi.
	title := r.Symbol.DisplayName()
	if o.Title != "" {
		title = o.Title
	}
	out = append(out, o.st(o.Styles.Title, title))
	meta := []string{}
	if !o.HideDupMeta {
		meta = append(meta, r.Source)
	}
	meta = append(meta, "profil "+r.Profile)
	if !o.HideDupMeta {
		meta = append(meta, "cache "+report.FormatDuration(r.CacheAge))
		if r.Adjusted {
			meta = append(meta, "adjusted ya")
		} else {
			meta = append(meta, "adjusted tidak")
		}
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
		out = append(out, o.st(o.upDown(lv.DistancePct), line))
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

	rows := append([]report.SeasonRow(nil), r.Season.Rows...)
	sort.SliceStable(rows, func(i, j int) bool { return rows[i].Mean > rows[j].Mean })

	ins := r.Insight
	bestText, worstText := "", ""
	steadyText := ""
	if ins.HasBest {
		bestText = fmt.Sprintf("Paling cuan (mean): %s (%s)", Month(int(ins.BestMonth)), Pct(ins.BestMean, true))
	}
	if ins.HasWorst {
		worstText = fmt.Sprintf("Paling rugi (mean): %s (%s)", Month(int(ins.WorstMonth)), Pct(ins.WorstMean, true))
	}
	if ins.HasSteady {
		steadyText = fmt.Sprintf("Paling konsisten (winrate): %s (%.0f%%)",
			Month(int(ins.SteadyMonth)), ins.SteadyWin)
	}

	// Donat adalah representasi grafis winrate. Kalau grafik seasonality
	// disembunyikan (sidebar aktif), winrate kembali jadi teks biasa.
	var donut []string
	if !o.HideSeasonGraph && ins.HasSteady {
		if lines, ok := o.seasonWithDonut(bestText, worstText, steadyText, ins.SteadyWin, w); ok {
			donut = lines
		}
	}

	// Kolom angka dibuat selebar nilai terlebar supaya semua baris rata.
	meanStrs := make([]string, len(rows))
	medStrs := make([]string, len(rows))
	meanW, medW := 0, 0
	for i, row := range rows {
		meanStrs[i] = Pct(row.Mean, true)
		medStrs[i] = Pct(row.Median, true)
		meanW = max(meanW, len(meanStrs[i]))
		medW = max(medW, len(medStrs[i]))
	}

	if o.HideSeasonGraph {
		// Mode teks: tabel rata kolom, tanpa bar dan tanpa donat.
		if table, ok := o.seasonTextTable(rows, meanStrs, medStrs, meanW, medW, w); ok {
			out = append(out, table...)
		} else {
			out = append(out, o.seasonTextRows(rows, w, true)...)
		}
	} else {
		out = append(out, o.seasonGauges(rows, meanStrs, medStrs, meanW, medW, w)...)
	}

	if len(out) > 0 {
		out = append(out, "")
	}
	if len(donut) > 0 {
		return append(out, donut...)
	}
	for _, text := range []string{bestText, worstText, steadyText} {
		if text == "" {
			continue
		}
		out = append(out, o.bullet(w, text)...)
	}
	return out
}

// seasonTextTable menyusun tabel seasonality rata kolom untuk mode teks
// (sidebar aktif). ok=false kalau bahkan header tidak muat, supaya
// pemanggil bisa jatuh ke baris teks yang di-wrap.
func (o Options) seasonTextTable(rows []report.SeasonRow, meanStrs, medStrs []string, meanW, medW, w int) ([]string, bool) {
	nW, winW := len("n"), len("win")
	for _, row := range rows {
		nW = max(nW, len(fmt.Sprintf("%d", row.N)))
		winW = max(winW, len(fmt.Sprintf("%.0f%%", row.Winrate)))
	}

	header := fmt.Sprintf("%-3s  %*s  %*s  %*s  %*s",
		"bln", meanW, "mean", medW, "med", nW, "n", winW, "win")
	withN := true
	if lipgloss.Width(header) > w {
		withN = false
		header = fmt.Sprintf("%-3s  %*s  %*s  %*s",
			"bln", meanW, "mean", medW, "med", winW, "win")
	}
	if lipgloss.Width(header) > w {
		return nil, false
	}

	out := []string{o.st(o.Styles.Dim, header)}
	for i, row := range rows {
		name := fmt.Sprintf("%-3s", Month(int(row.Month)))
		win := fmt.Sprintf("%.0f%%", row.Winrate)
		var line string
		if withN {
			line = fmt.Sprintf("%s  %*s  %*s  %*d  %*s",
				name, meanW, meanStrs[i], medW, medStrs[i], nW, row.N, winW, win)
		} else {
			line = fmt.Sprintf("%s  %*s  %*s  %*s",
				name, meanW, meanStrs[i], medW, medStrs[i], winW, win)
		}
		if lipgloss.Width(line) > w {
			return nil, false
		}
		out = append(out, o.st(o.upDown(row.Mean), line))
	}
	return out, true
}

// seasonTextRows adalah fallback teks saat tabel rata kolom tidak muat.
func (o Options) seasonTextRows(rows []report.SeasonRow, w int, showWin bool) []string {
	meanLbl, medLbl := "μ", "m"
	if o.ASCII {
		meanLbl, medLbl = "avg", "med"
	}
	var out []string
	for _, row := range rows {
		parts := []string{
			fmt.Sprintf("%-3s", Month(int(row.Month))),
			fmt.Sprintf("%s %s", meanLbl, Pct(row.Mean, true)),
			fmt.Sprintf("%s %s", medLbl, Pct(row.Median, true)),
			fmt.Sprintf("n=%d", row.N),
		}
		if showWin {
			parts = append(parts, fmt.Sprintf("win %.0f%%", row.Winrate))
		}
		wrapped := wrapPartsPlain(parts, w-5, "  ")
		for i, ln := range wrapped {
			if i > 0 {
				ln = "     " + ln
			}
			out = append(out, o.st(o.upDown(row.Mean), ln))
		}
	}
	return out
}

// seasonGauges menggambar lencana winrate per bulan: dinding kiri merah
// dan dinding kanan hijau, dengan angka winrate di tengah. Kalau lebar
// tidak cukup, baris jatuh ke tabel teks rata kolom.
func (o Options) seasonGauges(rows []report.SeasonRow, meanStrs, medStrs []string, meanW, medW, w int) []string {
	meanLbl, medLbl := "μ", "m"
	if o.ASCII {
		meanLbl, medLbl = "avg", "med"
	}

	metrics := make([]string, len(rows))
	metricsW, nW := 0, 0
	for _, row := range rows {
		nW = max(nW, len(fmt.Sprintf("n=%d", row.N)))
	}
	for i, row := range rows {
		n := fmt.Sprintf("n=%d", row.N)
		metrics[i] = fmt.Sprintf("%s %*s  %s %*s  %-*s",
			meanLbl, meanW, meanStrs[i],
			medLbl, medW, medStrs[i],
			nW, n)
		metricsW = max(metricsW, lipgloss.Width(metrics[i]))
	}

	labelW := 0
	for _, row := range rows {
		labelW = max(labelW, len(fmt.Sprintf("%.0f%%", row.Winrate)))
	}
	avail := w - 3 - 2 - 2 - metricsW - 2
	wing := clamp((avail-labelW)/2, 3, 9)
	gaugeW := 2*wing + 2 + labelW
	if 3+2+gaugeW+2+metricsW > w {
		return o.seasonTextRows(rows, w, true)
	}

	out := make([]string, 0, len(rows))
	for i, row := range rows {
		name := fmt.Sprintf("%-3s", Month(int(row.Month)))
		out = append(out, name+"  "+o.winGauge(row.Winrate, wing, labelW)+
			"  "+o.st(o.Styles.Dim, metrics[i]))
	}
	return out
}

// winGauge menggambar lencana winrate: dinding kiri terisi merah sebesar
// porsi kalah dan dinding kanan terisi hijau sebesar porsi menang, jadi
// panjang isian mengikuti persentase. Sel yang belum terisi dibiarkan
// abu-abu, angka winrate duduk di tengah. Bentuk luarnya tetap supaya
// semua baris sejajar rapi.
func (o Options) winGauge(win float64, wing, labelW int) string {
	win = math.Max(0, math.Min(100, win))
	label := fmt.Sprintf("%.0f%%", win)
	if labelW < len(label) {
		labelW = len(label)
	}
	pad := labelW - len(label)
	padLeft := pad / 2

	leftFill := int(math.Round((100 - win) / 100 * float64(wing)))
	rightFill := int(math.Round(win / 100 * float64(wing)))

	if o.ASCII {
		var b strings.Builder
		b.WriteString(strings.Repeat(".", wing-leftFill))
		b.WriteString(o.st(o.Styles.Down, strings.Repeat("-", leftFill)))
		b.WriteString(strings.Repeat(" ", padLeft))
		b.WriteString(o.st(o.Styles.Accent, label))
		b.WriteString(strings.Repeat(" ", pad-padLeft))
		b.WriteString(o.st(o.Styles.Up, strings.Repeat("#", rightFill)))
		b.WriteString(strings.Repeat(".", wing-rightFill))
		return b.String()
	}

	var b strings.Builder
	for i := 0; i < wing; i++ {
		if i >= wing-leftFill {
			b.WriteString(o.st(o.Styles.Down, "⣿"))
		} else {
			b.WriteString(o.st(o.Styles.Dim, "⡇"))
		}
	}
	b.WriteString(o.st(o.Styles.Down, "⡀"))
	b.WriteString(strings.Repeat(" ", padLeft))
	b.WriteString(o.st(o.Styles.Accent, label))
	b.WriteString(strings.Repeat(" ", pad-padLeft))
	b.WriteString(o.st(o.Styles.Up, "⢀"))
	for i := 0; i < wing; i++ {
		if i < rightFill {
			b.WriteString(o.st(o.Styles.Up, "⣿"))
		} else {
			b.WriteString(o.st(o.Styles.Dim, "⡇"))
		}
	}
	return b.String()
}

// seasonWithDonut menyandingkan donat winrate di kiri tiga baris insight.
// ok=false kalau lebar tidak cukup, supaya pemanggil jatuh ke teks penuh.
func (o Options) seasonWithDonut(best, worst, steady string, pct float64, w int) ([]string, bool) {
	dw := 11
	switch {
	case w >= 92:
		dw = 13
	case w < 66:
		dw = 9
	}
	const gap = 2
	bw := w - dw - gap
	if bw < 26 {
		return nil, false
	}

	var bullets []string
	for _, text := range []string{best, worst, steady} {
		if text == "" {
			continue
		}
		bullets = append(bullets, o.bullet(bw, text)...)
	}
	if len(bullets) == 0 {
		return nil, false
	}

	donut := Donut(pct, dw, o)
	height := len(donut)
	if len(bullets) > height {
		height = len(bullets)
	}
	offset := (height - len(bullets)) / 2

	lines := make([]string, height)
	for i := range lines {
		pad := ""
		if i < len(donut) {
			pad = donut[i]
		}
		lines[i] = pad + strings.Repeat(" ", dw-lipgloss.Width(pad)) + strings.Repeat(" ", gap)
	}
	for i, b := range bullets {
		lines[offset+i] += b
	}
	return lines, true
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
