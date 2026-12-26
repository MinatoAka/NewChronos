// Package render mengubah Report menjadi teks murni (atau berwarna) yang
// dipakai bersama oleh TUI, mode --plain, dan pratinjau.
package render

import (
	"fmt"
	"math"
	"sort"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/MinatoAka/NewChronos/internal/report"
)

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
