// Package render mengubah Report menjadi teks murni (atau berwarna) yang
// dipakai bersama oleh TUI, mode --plain, dan pratinjau.
package render

import "math"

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
