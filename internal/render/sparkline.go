package render

import (
	"math"
	"strings"
)

// Ramp sparkline. Karakter unicode selebar satu kolom; ramp ASCII hanya
// memakai karakter aman untuk terminal/font terbatas.
var (
	sparkRampUnicode = []rune("▁▂▃▄▅▆▇█")
	sparkRampASCII   = []rune(" .:-=+*#%@")
)

// Sparkline memadatkan deret nilai menjadi satu baris selebar width.
// Sampel diambil merata dari seluruh deret, jadi bentuk tren tetap terbaca
// walau deret jauh lebih panjang dari lebar. Deret datar digambar di tengah.
func Sparkline(values []float64, width int, ascii bool) string {
	if width < 1 || len(values) < 2 {
		return ""
	}
	ramp := sparkRampUnicode
	if ascii {
		ramp = sparkRampASCII
	}

	lo, hi := values[0], values[0]
	for _, v := range values {
		if v < lo {
			lo = v
		}
		if v > hi {
			hi = v
		}
	}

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
