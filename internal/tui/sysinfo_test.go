package tui

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/MinatoAka/NewChronos/internal/version"
)

func TestParseSysinfoSources(t *testing.T) {
	used, total, ok := parseMeminfo("MemTotal:       8192000 kB\nMemFree:        1000000 kB\nMemAvailable:   4096000 kB\n")
	if !ok || used != 4000 || total != 8000 {
		t.Errorf("meminfo = used %d total %d ok %v, mau 4000/8000/true", used, total, ok)
	}
	if _, _, ok := parseMeminfo("tidak ada\n"); ok {
		t.Error("meminfo kosong tidak boleh ok")
	}

	if sec, ok := parseUptime("12345.60 99999.1\n"); !ok || sec != 12345.60 {
		t.Errorf("uptime = %v ok %v", sec, ok)
	}

	// utime+stime ada di field 14+15; setelah ')' indeksnya 11 dan 12.
	jiffies, ok := parseProcJiffies("42 (new chronos) S 1 2 3 4 5 6 7 8 9 10 200 50 0\n")
	if !ok || jiffies != 250 {
		t.Errorf("proc jiffies = %d ok %v, mau 250", jiffies, ok)
	}

	busy, totalJ, ok := parseSysJiffies("cpu  100 0 100 800 0 0 0 0 0 0\ncpu0 1 1 1 1 1\n")
	if !ok || busy != 200 || totalJ != 1000 {
		t.Errorf("sys jiffies busy=%d total=%d ok=%v, mau 200/1000", busy, totalJ, ok)
	}

	if bt, ok := parseBtime("cpu  1 2 3\nbtime 1700000000\n"); !ok || bt != 1700000000 {
		t.Errorf("btime = %d ok %v", bt, ok)
	}
	if _, ok := parseBtime("cpu  1 2 3\n"); ok {
		t.Error("btime kosong tidak boleh ok")
	}
}

func TestSysinfoFormats(t *testing.T) {
	for in, want := range map[float64]string{
		90000: "1d 1j",
		11000: "3j 3m",
		600:   "10m",
		0:     "0m",
	} {
		if got := formatUptime(in); got != want {
			t.Errorf("formatUptime(%v) = %q, mau %q", in, got, want)
		}
	}
	for in, want := range map[uint64]string{
		3145: "3,1",
		8192: "8",
		512:  "0,5",
	} {
		if got := formatGB(in); got != want {
			t.Errorf("formatGB(%d) = %q, mau %q", in, got, want)
		}
	}
}

func TestSidebarShowsNeofetchMini(t *testing.T) {
	m := newTest(100, 30)
	m.stats = sysStats{
		osName:     "Linux arm64",
		ramUsedMB:  3145,
		ramTotalMB: 8192,
		ramOK:      true,
		uptimeSec:  11000,
		upOK:       true,
		cpuOK:      true,
		cpuSysOK:   true,
		cpuProcPct: 2,
		cpuSysPct:  11,
	}
	lines := m.sidebarLines(24, 28)
	joined := strings.Join(lines, "\n")
	for _, want := range []string{"◆ sys", "Linux arm64", "RAM", "38% · 3,1 GB", "▰", "▱", "2% proc", "11% sys", "3j 3m"} {
		if !strings.Contains(joined, want) {
			t.Errorf("sidebar tidak memuat %q:\n%s", want, joined)
		}
	}
	if got := lines[len(lines)-1]; !strings.Contains(got, "AKa Project") {
		t.Errorf("baris terakhir = %q, mau credit", got)
	}
	if got := lines[len(lines)-2]; !strings.Contains(got, "v"+version.Version) {
		t.Errorf("baris kedua terakhir = %q, mau versi", got)
	}
}

func TestSampleStatsReadsProc(t *testing.T) {
	if _, err := os.Stat("/proc/meminfo"); err != nil {
		t.Skip("tanpa /proc")
	}
	m := newTest(100, 30)
	m.sampleStats(time.Now())
	if !m.stats.ramOK || !m.stats.upOK || m.stats.osName == "" {
		t.Fatalf("sampel pertama belum lengkap: %+v", m.stats)
	}
	// Sampel kedua dengan baseline harus menghasilkan CPU%. Baseline
	// dimundurkan manual supaya tidak bergantung counter kernel bergerak
	// (di sandbox /proc/stat bisa praktis beku dalam milidetik).
	if m.statsPrevProc > 10 {
		m.statsPrevProc -= 10
	} else {
		m.statsPrevProc = 0
	}
	m.statsPrevBusy -= 10
	m.statsPrevTotal -= 100
	m.statsProcPrevAt = time.Now().Add(-time.Second)
	m.statsSysPrevAt = time.Now().Add(-time.Second)
	m.sampleStats(time.Now())
	if !m.stats.cpuOK {
		t.Errorf("cpuOK harus true setelah sampel kedua: %+v", m.stats)
	}
}
