package render

import (
	"math"
	"strings"
)

// sparkRampASCII dipakai hanya untuk mode --ascii, supaya output tetap
// murni ASCII. Mode unicode memakai garis braille (lihat Sparkline).
var sparkRampASCII = []rune(" .:-=+*#%@")

// Sparkline memadatkan deret nilai menjadi satu baris selebar width.
//
// Mode unicode menggambar garis braille satu baris (2x4 titik per sel),
// memakai interpolasi dan garis Bresenham yang sama dengan grafik harga
// utama — jadi bentuk trennya konsisten dan jauh lebih terbaca daripada
// blok terisi. Deret datar digambar di tengah baris.
//
// Mode ASCII jatuh ke ramp karakter lama (` .:-=+*#%@`), karena braille
// bukan ASCII.
func Sparkline(values []float64, width int, ascii bool) string {
	if width < 1 {
		return ""
	}
	vals := make([]float64, 0, len(values))
	for _, v := range values {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			continue
		}
		vals = append(vals, v)
	}
	if len(vals) < 2 {
		return ""
	}

	lo, hi := vals[0], vals[0]
	for _, v := range vals {
		if v < lo {
			lo = v
		}
		if v > hi {
			hi = v
		}
	}

	if ascii {
		return sparklineRamp(vals, width, lo, hi)
	}

	// Kanvas braille satu baris: width sel x 1 baris, 2x4 titik per sel.
	canvas := make([][]byte, width)
	for i := range canvas {
		canvas[i] = make([]byte, 1)
	}
	drawBrailleSeries(canvas, vals, lo, hi, width*2, 4)

	var b strings.Builder
	for x := 0; x < width; x++ {
		b.WriteRune(rune(0x2800 + int(canvas[x][0])))
	}
	return b.String()
}

// sparklineRamp adalah sparkline blok/ramp klasik untuk mode --ascii.
func sparklineRamp(values []float64, width int, lo, hi float64) string {
	ramp := sparkRampASCII
	var b strings.Builder
	for x := 0; x < width; x++ {
		idx := 0
		if width > 1 {
			idx = int(math.Round(float64(x) * float64(len(values)-1) / float64(width-1)))
		}
		level := len(ramp) / 2
		if hi > lo {
			level = int(math.Round((values[idx] - lo) / (hi - lo) * float64(len(ramp)-1)))
			level = max(0, min(level, len(ramp)-1))
		}
		b.WriteRune(ramp[level])
	}
	return b.String()
}
