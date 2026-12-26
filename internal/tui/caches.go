// Package tui adalah shell Bubble Tea: tab simbol, sidebar, command palette,
// bantuan, dan status bar. Isi laporan dirender oleh package render supaya
// mode TUI dan --plain memakai teks yang sama.
package tui

// mixHash FNV-1a manual tanpa alokasi: cukup untuk membedakan
// keadaan tab/log antar-frame; perubahan isi rep produksi selalu
// menaikkan repGen.
func mixHash(h *uint64, v uint64) {
	for i := 0; i < 8; i++ {
		*h ^= (v >> (8 * i)) & 0xff
		*h *= 1099511628211
	}
}

// mixHashStr FNV-1a manual tanpa alokasi untuk string.
func mixHashStr(h *uint64, s string) {
	for i := 0; i < len(s); i++ {
		*h ^= uint64(s[i])
		*h *= 1099511628211
	}
	*h ^= 0xff
	*h *= 1099511628211
}

// mixHashBool menambahkan bool ke hash.
func mixHashBool(h *uint64, b bool) {
	if b {
		*h ^= 1
	}
	*h *= 1099511628211
}

// logFingerprint menghasilkan hash FNV-1a dari daftar log baris.
// Digunakan untuk mendeteksi perubahan log di antar-frame.
func logFingerprint(log []string) uint64 {
	h := uint64(1469598103934665603)
	mixHash(&h, uint64(len(log)))
	for _, l := range log {
		mixHashStr(&h, l)
	}
	return h
}
