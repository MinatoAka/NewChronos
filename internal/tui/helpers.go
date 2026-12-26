package tui

// onOff mengubah bool menjadi "on" atau "off".
func onOff(v bool) string {
	if v {
		return "on"
	}
	return "off"
}

// clampInt mengembalikan v jika lo <= v <= hi, nilai terkecil jika v < lo,
// atau nilai terbesar jika v > hi.
func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
