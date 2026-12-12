//go:build linux || android

package tui

import "syscall"

// sysinfoUptime mengambil uptime dari syscall SYSINFO. Jalur utama di
// Android/Termux karena /proc/uptime sering dibatasi SELinux untuk app.
func sysinfoUptime() (float64, bool) {
	var si syscall.Sysinfo_t
	if err := syscall.Sysinfo(&si); err == nil && si.Uptime > 0 {
		return float64(si.Uptime), true
	}
	return 0, false
}

// rusageJiffies adalah fallback CPU proses (utime+stime dari
// getrusage) bila /proc/self/stat tidak terbaca.
func rusageJiffies() (uint64, bool) {
	var ru syscall.Rusage
	if err := syscall.Getrusage(syscall.RUSAGE_SELF, &ru); err != nil {
		return 0, false
	}
	sec := uint64(ru.Utime.Sec + ru.Stime.Sec)
	usec := uint64(ru.Utime.Usec + ru.Stime.Usec)
	return sec*tickHz + usec/10000, true
}
