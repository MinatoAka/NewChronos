//go:build !linux && !android

package tui

// Di platform non-Linux/Android tidak ada SYSINFO/getrusage gaya
// Linux; uptime dan CPU proses jatuh ke jalur /proc yang tersedia
// (umumnya tidak ada, barisnya hilang).
func sysinfoUptime() (float64, bool) { return 0, false }

func rusageJiffies() (uint64, bool) { return 0, false }
