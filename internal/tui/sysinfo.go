package tui

import (
	"os"
	"runtime"
	"strconv"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

// Blok sysinfo mini ala neofetch di kaki sidebar: OS, RAM (bar ala
// neofetch dari /proc/meminfo), CPU proses+sistem, dan uptime. Semua
// dibaca lokal dari /proc (Linux/Android/Termux); di platform tanpa
// /proc barisnya hilang satu per satu, bukan error.

// tickHz adalah USER_HZ Linux pada umumnya (jiffies per detik).
const tickHz = 100

const statsInterval = time.Second

type statsTickMsg struct{}

// sysStats adalah sampel terakhir yang ditampilkan di sidebar.
type sysStats struct {
	osName     string
	ramUsedMB  uint64
	ramTotalMB uint64
	ramOK      bool
	uptimeSec  float64
	upOK       bool
	cpuProcPct float64
	cpuSysPct  float64
	cpuOK      bool
	cpuSysOK   bool
}

func statsTickCmd() tea.Cmd {
	return tea.Tick(statsInterval, func(time.Time) tea.Msg { return statsTickMsg{} })
}

// sampleStats mengambil sampel baru. CPU% butuh dua sampel: sampel
// pertama hanya jadi baseline, persennya valid mulai sampel kedua.
// CPU proses dan sistem disampel terpisah: di Android /proc/stat
// sering dibatasi SELinux, dan itu tidak boleh membatalkan CPU
// proses sendiri yang selalu bisa dibaca.
func (m *Model) sampleStats(now time.Time) {
	if m.stats.osName == "" {
		m.stats.osName = osReleaseName()
	}
	if b, err := os.ReadFile("/proc/meminfo"); err == nil {
		if used, total, ok := parseMeminfo(string(b)); ok {
			m.stats.ramUsedMB, m.stats.ramTotalMB, m.stats.ramOK = used, total, true
		}
	}
	if sec, ok := uptimeSeconds(now); ok {
		m.stats.uptimeSec, m.stats.upOK = sec, true
	}

	// CPU proses sendiri: /proc/self/stat, fallback getrusage.
	if jiffies, ok := procCPUJiffies(); ok {
		if m.statsProcBaseline && !m.statsProcPrevAt.IsZero() {
			if elapsed := now.Sub(m.statsProcPrevAt).Seconds(); elapsed > 0 &&
				jiffies >= m.statsPrevProc {
				m.stats.cpuProcPct = float64(jiffies-m.statsPrevProc) / (elapsed * tickHz) * 100
				m.stats.cpuOK = true
			}
		}
		m.statsPrevProc = jiffies
		m.statsProcPrevAt = now
		m.statsProcBaseline = true
	} else {
		m.statsProcBaseline = false
	}

	// CPU sistem: /proc/stat agregat bila terbaca.
	if b, err := os.ReadFile("/proc/stat"); err == nil {
		if busy, total, ok := parseSysJiffies(string(b)); ok {
			if m.statsSysBaseline && !m.statsSysPrevAt.IsZero() {
				if elapsed := now.Sub(m.statsSysPrevAt).Seconds(); elapsed > 0 &&
					total > m.statsPrevTotal && busy >= m.statsPrevBusy {
					m.stats.cpuSysPct = float64(busy-m.statsPrevBusy) /
						float64(total-m.statsPrevTotal) * 100
					m.stats.cpuSysOK = true
				}
			}
			m.statsPrevBusy, m.statsPrevTotal = busy, total
			m.statsSysPrevAt = now
			m.statsSysBaseline = true
			return
		}
	}
	m.statsSysBaseline = false
}

// uptimeSeconds mengambil uptime dengan tiga jalur ala BotIndodax:
// SYSINFO (paling andal di Android) -> /proc/uptime -> now - btime.
func uptimeSeconds(now time.Time) (float64, bool) {
	if sec, ok := sysinfoUptime(); ok {
		return sec, true
	}
	if b, err := os.ReadFile("/proc/uptime"); err == nil {
		if sec, ok := parseUptime(string(b)); ok && sec > 0 {
			return sec, true
		}
	}
	if b, err := os.ReadFile("/proc/stat"); err == nil {
		if btime, ok := parseBtime(string(b)); ok {
			if sec := now.Unix() - btime; sec > 0 {
				return float64(sec), true
			}
		}
	}
	return 0, false
}

// parseBtime membaca detik boot epoch dari baris "btime" /proc/stat.
func parseBtime(s string) (int64, bool) {
	for _, line := range strings.Split(s, "\n") {
		if strings.HasPrefix(line, "btime ") {
			fields := strings.Fields(line)
			if len(fields) >= 2 {
				v, err := strconv.ParseInt(fields[1], 10, 64)
				return v, err == nil && v > 0
			}
			return 0, false
		}
	}
	return 0, false
}

// procCPUJiffies membaca utime+stime proses sendiri dari
// /proc/self/stat; bila gagal, dari getrusage.
func procCPUJiffies() (uint64, bool) {
	if b, err := os.ReadFile("/proc/self/stat"); err == nil {
		if jiffies, ok := parseProcJiffies(string(b)); ok {
			return jiffies, true
		}
	}
	return rusageJiffies()
}

// osReleaseName membaca PRETTY_NAME dari /etc/os-release bila ada,
// selain itu memakai GOOS/GOARCH runtime.
func osReleaseName() string {
	if b, err := os.ReadFile("/etc/os-release"); err == nil {
		for _, line := range strings.Split(string(b), "\n") {
			if strings.HasPrefix(line, "PRETTY_NAME=") {
				name := strings.Trim(strings.TrimPrefix(line, "PRETTY_NAME="), `"`)
				if name != "" {
					return name
				}
			}
		}
	}
	goos := runtime.GOOS
	if goos != "" {
		goos = strings.ToUpper(goos[:1]) + goos[1:]
	}
	arch := runtime.GOARCH
	if arch == "arm64" {
		arch = "aarch64"
	}
	return strings.TrimSpace(goos + " " + arch)
}

func parseMeminfo(s string) (usedMB, totalMB uint64, ok bool) {
	var totalKB, availKB uint64
	for _, line := range strings.Split(s, "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		kb, err := strconv.ParseUint(fields[1], 10, 64)
		if err != nil || len(fields) < 3 || fields[2] != "kB" {
			continue
		}
		switch fields[0] {
		case "MemTotal:":
			totalKB = kb
		case "MemAvailable:":
			availKB = kb
		}
	}
	if totalKB == 0 {
		return 0, 0, false
	}
	used := totalKB - availKB
	if availKB > totalKB {
		used = 0
	}
	return used / 1024, totalKB / 1024, true
}

func parseUptime(s string) (float64, bool) {
	fields := strings.Fields(s)
	if len(fields) == 0 {
		return 0, false
	}
	v, err := strconv.ParseFloat(fields[0], 64)
	return v, err == nil && v >= 0
}

// parseProcJiffies menjumlah utime+stime (field 14+15) /proc/self/stat.
// Nama proses di dalam tanda kurung bisa berisi spasi, jadi parsing
// dimulai setelah ") " terakhir.
func parseProcJiffies(s string) (uint64, bool) {
	idx := strings.LastIndex(s, ") ")
	if idx < 0 {
		return 0, false
	}
	// Sisa mulai dari field 3 (state); utime field 14 -> indeks 11.
	fields := strings.Fields(s[idx+2:])
	if len(fields) < 13 {
		return 0, false
	}
	utime, err1 := strconv.ParseUint(fields[11], 10, 64)
	stime, err2 := strconv.ParseUint(fields[12], 10, 64)
	if err1 != nil || err2 != nil {
		return 0, false
	}
	return utime + stime, true
}

// parseSysJiffies mengembalikan (busy, total) baris "cpu " agregat
// /proc/stat: busy = total − idle − iowait.
func parseSysJiffies(s string) (busy, total uint64, ok bool) {
	for _, line := range strings.Split(s, "\n") {
		if !strings.HasPrefix(line, "cpu ") {
			continue
		}
		fields := strings.Fields(line)[1:]
		if len(fields) < 5 {
			return 0, 0, false
		}
		vals := make([]uint64, len(fields))
		for i, f := range fields {
			v, err := strconv.ParseUint(f, 10, 64)
			if err != nil {
				return 0, 0, false
			}
			vals[i] = v
		}
		var idle uint64
		for _, v := range vals {
			total += v
		}
		idle = vals[3] + vals[4] // idle + iowait
		if total < idle {
			return 0, 0, false
		}
		return total - idle, total, true
	}
	return 0, 0, false
}

// --- format tampilan ---

func formatUptime(sec float64) string {
	total := int(sec)
	d := total / 86400
	h := (total % 86400) / 3600
	m := (total % 3600) / 60
	switch {
	case d > 0:
		return strconv.Itoa(d) + "d " + strconv.Itoa(h) + "j"
	case h > 0:
		return strconv.Itoa(h) + "j " + strconv.Itoa(m) + "m"
	default:
		return strconv.Itoa(m) + "m"
	}
}

// formatGB memformat MB menjadi GB satu desimal ala Indonesia
// (koma desimal, ",0" dibuang): 3145 -> "3,1", 8192 -> "8".
func formatGB(mb uint64) string {
	s := strconv.FormatFloat(float64(mb)/1024, 'f', 1, 64)
	s = strings.Replace(s, ".", ",", 1)
	return strings.TrimSuffix(s, ",0")
}

// ramBar menggambar bar neofetch selebar cells: ▰ terisi sesuai
// persen, ▱ sisanya. Tema ASCII memakai #/-.
func (m *Model) ramBar(pct float64, cells int) string {
	if cells < 1 {
		cells = 1
	}
	filled := int(pct/100*float64(cells) + 0.5)
	if filled < 0 {
		filled = 0
	}
	if filled > cells {
		filled = cells
	}
	full, empty := "▰", "▱"
	if m.theme.ASCII {
		full, empty = "#", "-"
	}
	return m.theme.Accent.Render(strings.Repeat(full, filled)) +
		m.theme.Muted.Render(strings.Repeat(empty, cells-filled))
}

// sysInfoLines menyusun blok neofetch mini; nil bila tidak ada data.
func (m *Model) sysInfoLines(width int) []string {
	s := m.stats
	hasRows := s.osName != "" || s.ramOK || s.cpuOK || s.upOK
	if !hasRows {
		return nil
	}
	label := func(name string) string {
		// Label diselaraskan selebar 4 kolom: "OS  ", "RAM ", dst.
		for len(name) < 4 {
			name += " "
		}
		return m.theme.Muted.Render(name)
	}
	out := []string{m.theme.Accent.Bold(true).Render("◆ sys")}
	if s.osName != "" {
		out = append(out, label("OS")+truncate(s.osName, maxInt(width-4, 1)))
	}
	if s.ramOK && s.ramTotalMB > 0 {
		pct := float64(s.ramUsedMB) / float64(s.ramTotalMB) * 100
		size := strconv.Itoa(int(pct+0.5)) + "% · " + formatGB(s.ramTotalMB) + " GB"
		cells := width - 4 - 1 - len(size)
		if cells > 10 {
			cells = 10
		}
		if cells < 3 {
			cells = 3
		}
		out = append(out, label("RAM")+m.ramBar(pct, cells)+" "+size)
	}
	if s.cpuOK {
		line := label("CPU") + strconv.Itoa(int(s.cpuProcPct+0.5)) + "% proc"
		if s.cpuSysOK {
			line += " · " + strconv.Itoa(int(s.cpuSysPct+0.5)) + "% sys"
		}
		out = append(out, line)
	}
	if s.upOK {
		out = append(out, label("UP")+formatUptime(s.uptimeSec))
	}
	return out
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
