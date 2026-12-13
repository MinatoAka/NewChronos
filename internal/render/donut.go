package render

import (
	"fmt"
	"math"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// Donut menggambar cincin persentase kecil di TUI maupun mode --plain.
//
// Lebar dihitung dalam sel karakter; tinggi diturunkan dari lebar supaya
// cincinnya tidak gepeng (satu sel terminal kira-kira 1:2, dan satu sel
// braille berisi 2x4 titik yang praktis persegi). Hasilnya selalu tinggi
// tetap, termasuk di mode ASCII, supaya bisa disandingkan dengan teks lain
// tanpa menyelaraskan baris manual.
//
// Mode unicode memakai braille; mode ASCII jatuh ke bar '#'/'-' karena
// braille bukan ASCII. Warna memakai ambang yang sudah ada di palet:
// hijau (Up) >= 60%, kuning (Warn) 30-60%, merah (Down) < 30%.
func Donut(pct float64, width int, o Options) []string {
	pct = math.Max(0, math.Min(100, pct))
	width = clamp(width, 6, 18)
	height := (width + 1) / 2
	label := fmt.Sprintf("%.0f%%", pct)
	style := o.donutStyle(pct)

	if o.ASCII {
		return o.asciiDonut(pct, width, height, label)
	}

	dotW, dotH := width*2, height*4
	canvas := make([][]byte, width)
	for i := range canvas {
		canvas[i] = make([]byte, height)
	}

	cx, cy := float64(dotW-1)/2, float64(dotH-1)/2
	outer := math.Min(cx, cy)
	inner := outer * 0.58
	frac := pct / 100 * 2 * math.Pi

	for y := 0; y < dotH; y++ {
		for x := 0; x < dotW; x++ {
			dx, dy := float64(x)-cx, float64(y)-cy
			r := math.Hypot(dx, dy)
			if r < inner || r > outer {
				continue
			}
			// Sudut dari atas (0°) searah jarum jam.
			ang := math.Atan2(dx, -dy)
			if ang < 0 {
				ang += 2 * math.Pi
			}
			if ang <= frac {
				setBraille(canvas, x, y)
			}
		}
	}

	// Grid per sel supaya label bisa ditimpa tanpa menghapus tepi cincin.
	grid := make([][]string, height)
	for y := range grid {
		grid[y] = make([]string, width)
		for x := range grid[y] {
			if canvas[x][y] == 0 {
				grid[y][x] = " "
				continue
			}
			grid[y][x] = o.st(style, string(rune(0x2800+int(canvas[x][y]))))
		}
	}

	// Label hanya ditaruh di lubang tengah; kalau tidak muat, dilewati.
	if start := (width - len(label)) / 2; start >= 0 && len(label) <= width {
		mid := height / 2
		for i, r := range label {
			grid[mid][start+i] = o.st(style, string(r))
		}
	}

	out := make([]string, height)
	for y := range grid {
		out[y] = strings.Join(grid[y], "")
	}
	return out
}

// asciiDonut membuat pengganti mode --ascii: bar horizontal di baris
// tengah dan label persen di baris bawahnya, supaya angka tidak
// memotong bar.
func (o Options) asciiDonut(pct float64, width, height int, label string) []string {
	out := make([]string, height)
	for i := range out {
		out[i] = strings.Repeat(" ", width)
	}
	mid := height / 2
	filled := int(math.Round(pct / 100 * float64(width)))
	filled = clamp(filled, 0, width)
	out[mid] = strings.Repeat("#", filled) + strings.Repeat("-", width-filled)
	if len(label) <= width {
		row := mid + 1
		if row >= height {
			row = mid
		}
		pad := (width - len(label)) / 2
		out[row] = strings.Repeat(" ", pad) + label + strings.Repeat(" ", width-pad-len(label))
	}
	return out
}

// donutStyle memilih warna cincin dari ambang winrate.
func (o Options) donutStyle(pct float64) lipgloss.Style {
	switch {
	case pct >= 60:
		return o.Styles.Up
	case pct >= 30:
		return o.Styles.Warn
	default:
		return o.Styles.Down
	}
}
