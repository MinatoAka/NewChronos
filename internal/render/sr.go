// Package render mengubah Report menjadi teks murni (atau berwarna) yang
// dipakai bersama oleh TUI, mode --plain, dan pratinjau.
package render

import (
	"fmt"
	"math"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/MinatoAka/NewChronos/internal/report"
)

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
