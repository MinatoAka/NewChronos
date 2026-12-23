package tui

import (
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/MinatoAka/NewChronos/internal/market"
	"github.com/MinatoAka/NewChronos/internal/report"
)

// clearRenderCaches mematikan cache report/sidebar agar render
// berikutnya dihitung ulang — dipakai sebagai oracle pembanding:
// output dari cache harus identik dengan hitung ulang penuh.
func clearRenderCaches(m *Model) {
	for i := range m.tabs {
		m.tabs[i].linesOK = false
	}
	m.sideOK = false
}

func assertViewMatchesFresh(t *testing.T, m *Model, label string) {
	t.Helper()
	cached := m.View()
	fresh := m.View()
	if cached != fresh {
		t.Fatalf("%s: View kedua berbeda (cache tidak konsisten)", label)
	}
	clearRenderCaches(m)
	if fresh2 := m.View(); cached != fresh2 {
		t.Fatalf("%s: View dari cache berbeda dari hitung ulang", label)
	}
}

func TestViewCacheMatchesFreshRender(t *testing.T) {
	for _, size := range []struct{ w, h int }{{20, 8}, {63, 20}, {80, 24}, {100, 30}, {160, 48}} {
		m := New(Options{NoColor: true, Now: func() time.Time { return fixed }})
		m.Update(tea.WindowSizeMsg{Width: size.w, Height: size.h})
		assertViewMatchesFresh(t, m, "ukuran")
	}
	// Varian berwarna (escape sequence ikut dibandingkan).
	m := New(Options{Now: func() time.Time { return fixed }})
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	assertViewMatchesFresh(t, m, "berwarna")
}

func TestReportBoxTitleShortSymbolFullFirstLine(t *testing.T) {
	m := New(Options{NoColor: true, Market: market.IDX, Symbols: []string{"BBCA.JK"}, Now: func() time.Time { return fixed }})
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	tab := m.activeTab()
	if tab == nil {
		t.Fatal("tab aktif kosong")
	}
	// Garis atas kotak laporan hanya simbol singkat.
	border := ""
	for _, ln := range strings.Split(m.View(), "\n") {
		if strings.Contains(ln, "laporan ·") {
			border = ln
			break
		}
	}
	if !strings.Contains(border, "laporan · BBCA") || strings.Contains(border, "Bank BCA") {
		t.Fatalf("judul kotak harus simbol singkat, dapat %q", border)
	}
	// Baris pertama isi laporan tetap nama lengkap.
	if lines := m.reportLines(); len(lines) == 0 || !strings.Contains(lines[0], "Bank BCA (BBCA)") {
		t.Fatalf("baris pertama laporan harus nama lengkap, dapat %q", lines)
	}
}

func TestReportLinesCacheReuseAndInvalidation(t *testing.T) {
	m := newTest(100, 30)
	tab := m.activeTab()
	tab.ready, tab.loading = true, false
	tab.rep = report.Dummy(tab.sym, fixed)

	a := m.reportLines()
	b := m.reportLines()
	if len(a) == 0 || &a[0] != &b[0] {
		t.Fatal("reportLines kedua harus memakai cache yang sama")
	}

	// applyLoaded mengganti rep (repGen naik): harga baru harus tampil
	// dan hasil tetap sama dengan hitung ulang penuh.
	tab.seq = 7
	rep2 := report.Dummy(tab.sym, fixed)
	rep2.Close = 12345
	m.applyLoaded(loadedMsg{seq: 7, sym: tab.sym.String(), rep: rep2})
	if !strings.Contains(m.View(), "12.345") {
		t.Fatalf("View harus memuat harga baru 12.345:\n%s", m.View())
	}
	assertViewMatchesFresh(t, m, "applyLoaded")
}

func TestRenderCacheInvalidationScenarios(t *testing.T) {
	m := New(Options{Market: market.IDX, NoColor: true, Now: func() time.Time { return fixed }})
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	tab := m.activeTab()
	if tab == nil {
		t.Fatal("tab aktif kosong")
	}

	tab.scroll = 3
	assertViewMatchesFresh(t, m, "scroll")

	m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	assertViewMatchesFresh(t, m, "resize")

	before := m.View()
	m.theme = NewTheme("nord", false, false)
	assertViewMatchesFresh(t, m, "tema")
	if m.View() == before {
		t.Fatal("ganti tema harus mengubah output")
	}

	m.stats.osName = "Linux"
	m.stats.ramUsedMB = 999999
	m.stats.ramTotalMB = 1000000
	m.stats.ramOK = true
	assertViewMatchesFresh(t, m, "stats")

	m.showPrompt()
	assertViewMatchesFresh(t, m, "prompt")
	m.prompt.hide()

	m.flash = "halo toast"
	assertViewMatchesFresh(t, m, "toast")
}

func TestSidebarCacheDetectsChartChange(t *testing.T) {
	m := New(Options{NoColor: true, Now: func() time.Time { return fixed }})
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	tab := m.activeTab()
	if tab == nil || tab.rep.Chart == nil || len(tab.rep.Chart.Points) < 2 {
		t.Fatal("chart tab tidak siap untuk uji sparkline")
	}
	before := strings.Join(m.sidebarLines(26, 26), "\n")

	// Titik terakhir jatuh jauh: bentuk/warna sparkline berubah;
	// fingerprint sidebar harus menangkapnya tanpa repGen naik.
	pts := tab.rep.Chart.Points
	pts[len(pts)-1].Close = pts[0].Close / 2
	after := strings.Join(m.sidebarLines(26, 26), "\n")
	if after == before {
		t.Fatal("sidebar harus berubah sesudah titik chart terakhir berubah")
	}
	clearRenderCaches(m)
	if fresh := strings.Join(m.sidebarLines(26, 26), "\n"); fresh != after {
		t.Fatal("sidebar dari cache berbeda dari hitung ulang sesudah perubahan chart")
	}
}
