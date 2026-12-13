package tui

import (
	"fmt"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/MinatoAka/NewChronos/internal/render"
	"github.com/MinatoAka/NewChronos/internal/report"
	"github.com/MinatoAka/NewChronos/internal/version"
)

var fixed = time.Date(2026, 12, 10, 9, 30, 0, 0, time.UTC)

func newTest(width, height int) *Model {
	m := New(Options{NoColor: true, Now: func() time.Time { return fixed }})
	m.Update(tea.WindowSizeMsg{Width: width, Height: height})
	return m
}

func runes(s string) tea.KeyMsg {
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)}
}

func TestViewHasExactHeight(t *testing.T) {
	for _, tc := range []struct{ w, h int }{
		{20, 8}, {40, 12}, {60, 20}, {80, 24}, {100, 30}, {160, 48},
	} {
		m := newTest(tc.w, tc.h)
		view := m.View()
		if got := strings.Count(view, "\n") + 1; got != tc.h {
			t.Errorf("%dx%d: View punya %d baris, mau %d", tc.w, tc.h, got, tc.h)
		}
	}
}

func TestPaletteOpenClose(t *testing.T) {
	m := newTest(100, 30)
	m.Update(tea.KeyMsg{Type: tea.KeyCtrlP})
	if !m.pal.open {
		t.Fatal("ctrl+p harus membuka palette")
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if m.pal.open {
		t.Fatal("esc harus menutup palette")
	}
}

func TestPaletteFilterAndRun(t *testing.T) {
	m := newTest(100, 30)
	m.Update(tea.KeyMsg{Type: tea.KeyCtrlP})
	for _, r := range "bantuan" {
		m.Update(runes(string(r)))
	}
	if len(m.pal.filtered) != 1 || m.pal.filtered[0].id != "help" {
		t.Fatalf("filter bantuan = %+v", m.pal.filtered)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if !m.help || m.pal.open {
		t.Errorf("enter harus menjalankan help dan menutup palette (help=%v open=%v)", m.help, m.pal.open)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if m.help {
		t.Error("esc harus menutup bantuan")
	}
}

func TestLeaderCloseTab(t *testing.T) {
	m := newTest(100, 30)
	if len(m.tabs) != 3 {
		t.Fatalf("tab awal = %d", len(m.tabs))
	}
	m.Update(tea.KeyMsg{Type: tea.KeyCtrlX})
	if !m.leader {
		t.Fatal("ctrl+x harus masuk mode leader")
	}
	m.Update(runes("w"))
	if len(m.tabs) != 2 {
		t.Fatalf("setelah leader w tab = %d, mau 2", len(m.tabs))
	}
	if m.leader {
		t.Error("leader harus konsumsi satu tombol")
	}

	m.tabs = m.tabs[:1]
	m.active = 0
	m.Update(tea.KeyMsg{Type: tea.KeyCtrlX})
	m.Update(runes("w"))
	if len(m.tabs) != 1 {
		t.Errorf("tab terakhir tidak boleh hilang, dapat %d", len(m.tabs))
	}
	if !m.flashErr {
		t.Error("menutup tab terakhir harus memunculkan pesan error")
	}
}

func TestTabCycle(t *testing.T) {
	m := newTest(100, 30)
	m.Update(tea.KeyMsg{Type: tea.KeyTab})
	if m.active != 1 {
		t.Errorf("tab aktif = %d, mau 1", m.active)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyShiftTab})
	if m.active != 0 {
		t.Errorf("tab aktif = %d, mau 0", m.active)
	}
}

func TestOpenSymbolViaLeader(t *testing.T) {
	m := newTest(100, 30)
	m.Update(tea.KeyMsg{Type: tea.KeyCtrlX})
	m.Update(runes("n"))
	if !m.prompt.open {
		t.Fatal("leader n harus membuka prompt simbol")
	}
	for _, r := range "xrp" {
		m.Update(runes(string(r)))
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m.prompt.open {
		t.Error("enter harus menutup prompt")
	}
	if len(m.tabs) != 4 {
		t.Fatalf("tab = %d, mau 4", len(m.tabs))
	}
	if got := m.tabs[m.active].sym.Native; got != "XRPIDR" {
		t.Errorf("tab aktif = %s", got)
	}
}

func TestOpenSymbolInvalid(t *testing.T) {
	m := newTest(100, 30)
	m.prompt.show()
	m.prompt.input.SetValue("bukan/simbol")
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if !m.flashErr {
		t.Error("simbol tidak valid harus memunculkan error")
	}
	if len(m.tabs) != 3 {
		t.Errorf("tab tidak boleh bertambah, dapat %d", len(m.tabs))
	}
}

func TestSidebarHiddenWhenNarrow(t *testing.T) {
	m := newTest(50, 20)
	if _, sideW := m.panes(50); sideW != 0 {
		t.Errorf("sidebar harus tersembunyi di 50 kolom, sideW=%d", sideW)
	}
	if _, sideW := m.panes(100); sideW == 0 {
		t.Error("sidebar harus tampil di 100 kolom")
	}
}

func TestSidebarFooter(t *testing.T) {
	m := newTest(100, 30)
	const innerH = 28
	lines := m.sidebarLines(24, innerH)
	if len(lines) != innerH {
		t.Fatalf("sidebar lines = %d, mau %d", len(lines), innerH)
	}
	if got := lines[len(lines)-1]; !strings.Contains(got, "AKa Project™") {
		t.Errorf("baris terakhir = %q, mau credit AKa Project™", got)
	}
	if got := lines[len(lines)-2]; !strings.Contains(got, "v"+version.Version) {
		t.Errorf("baris kedua terakhir = %q, mau versi v%s", got, version.Version)
	}
}

func TestScrollClamped(t *testing.T) {
	m := newTest(80, 12)
	tab := m.activeTab()
	for i := 0; i < 200; i++ {
		m.Update(runes("j"))
	}
	lines := m.reportLines()
	wantMax := len(lines) - (12 - 2 - 2)
	if wantMax < 0 {
		wantMax = 0
	}
	if tab.scroll != wantMax {
		t.Errorf("scroll = %d, mau %d", tab.scroll, wantMax)
	}
	m.Update(runes("g"))
	if tab.scroll != 0 {
		t.Errorf("g harus ke atas, scroll=%d", tab.scroll)
	}
}

func TestASCIIViewIsPureASCII(t *testing.T) {
	m := New(Options{NoColor: true, ASCII: true, Now: func() time.Time { return fixed }})
	m.Update(tea.WindowSizeMsg{Width: 90, Height: 28})
	for _, view := range []string{
		m.View(),
		func() string { m.Update(tea.KeyMsg{Type: tea.KeyCtrlP}); return m.View() }(),
		func() string { m.Update(tea.KeyMsg{Type: tea.KeyEsc}); m.help = true; return m.View() }(),
	} {
		for _, r := range view {
			if r > 127 {
				t.Fatalf("mode ASCII masih memuat %q", r)
			}
		}
	}
}

func TestRefreshResetsScroll(t *testing.T) {
	m := newTest(80, 12)
	m.scrollTo(5)
	if m.activeTab().scroll == 0 {
		t.Skip("konten tidak cukup panjang untuk test scroll")
	}
	m.Update(tea.KeyMsg{Type: tea.KeyCtrlX})
	m.Update(runes("r"))
	if got := m.activeTab().scroll; got != 0 {
		t.Errorf("refresh harus reset scroll, dapat %d", got)
	}
	if got := m.activeTab().rep.CacheAge; got != 0 {
		t.Errorf("refresh harus set cache age 0, dapat %v", got)
	}
}

func TestThemePickerPreviewAndApply(t *testing.T) {
	m := newTest(100, 30)
	if m.theme.Name != "dark" || !m.theme.Dark {
		t.Fatalf("tema awal = %+v", m.theme)
	}
	m.runCommand("theme")
	if !m.themePick.open {
		t.Fatal("perintah tema harus membuka picker")
	}
	m.Update(tea.KeyMsg{Type: tea.KeyDown})
	if m.theme.Name != "light" || m.theme.Dark {
		t.Errorf("preview harus ikut kursor: %+v", m.theme)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m.themePick.open || m.theme.Name != "light" {
		t.Errorf("enter harus menerapkan light (name=%q open=%v)", m.theme.Name, m.themePick.open)
	}
	if got := strings.Count(m.View(), "\n") + 1; got != 30 {
		t.Errorf("view setelah ganti tema = %d baris", got)
	}
}

func TestThemePickerCancelRestores(t *testing.T) {
	m := newTest(100, 30)
	m.runCommand("theme")
	m.Update(tea.KeyMsg{Type: tea.KeyDown})
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if m.theme.Name != "dark" {
		t.Errorf("esc harus mengembalikan dark, dapat %q", m.theme.Name)
	}
}

func TestKeyOverride(t *testing.T) {
	m := New(Options{
		NoColor: true,
		Keys:    map[string]string{"leader": "ctrl+a"},
		Now:     func() time.Time { return fixed },
	})
	m.Update(tea.KeyMsg{Type: tea.KeyCtrlX})
	if m.leader {
		t.Error("ctrl+x harus nonaktif setelah override")
	}
	m.Update(tea.KeyMsg{Type: tea.KeyCtrlA})
	if !m.leader {
		t.Error("ctrl+a harus menjadi leader")
	}
}

func TestMouseWheelScrolls(t *testing.T) {
	m := newTest(80, 12)
	m.scrollTo(1 << 30)
	start := m.activeTab().scroll
	if start < 4 {
		t.Skip("konten tidak cukup panjang untuk test scroll")
	}
	m.Update(tea.MouseMsg{Button: tea.MouseButtonWheelUp})
	if got := m.activeTab().scroll; got != start-3 {
		t.Errorf("wheel up: scroll %d, mau %d", got, start-3)
	}
	m.Update(tea.MouseMsg{Button: tea.MouseButtonWheelDown})
	if got := m.activeTab().scroll; got != start {
		t.Errorf("wheel down: scroll %d, mau %d", got, start)
	}
}

func hasBraille(s string) bool {
	for _, r := range s {
		if r >= 0x2800 && r <= 0x28FF {
			return true
		}
	}
	return false
}

// TestSeasonDonutFollowsSidebar memastikan donat pindah tempat: di sisi
// kiri blok insight saat sidebar tersembunyi, dan hilang dari laporan
// utama saat sidebar tampil (karena pindah ke sidebar).
func TestSeasonDonutFollowsSidebar(t *testing.T) {
	prepare := func(m *Model) {
		tab := m.activeTab()
		tab.ready, tab.loading = true, false
		tab.rep = report.Dummy(tab.sym, fixed)
	}
	insightLine := func(lines []string) (string, bool) {
		for _, ln := range lines {
			if strings.Contains(ln, "Paling cuan") {
				return ln, true
			}
		}
		return "", false
	}

	narrow := newTest(50, 24) // sidebar tersembunyi (<63 kolom)
	prepare(narrow)
	ln, ok := insightLine(narrow.reportLines())
	if !ok {
		t.Fatal("baris insight tidak ditemukan")
	}
	if !hasBraille(ln) {
		t.Errorf("tanpa sidebar donat harus di kiri insight, dapat %q", ln)
	}

	wide := newTest(100, 30) // sidebar tampil
	prepare(wide)
	ln, ok = insightLine(wide.reportLines())
	if !ok {
		t.Fatal("baris insight tidak ditemukan")
	}
	if hasBraille(ln) {
		t.Errorf("dengan sidebar laporan utama tidak boleh memuat donat, dapat %q", ln)
	}
}

func TestSidebarDonut(t *testing.T) {
	m := newTest(100, 30)
	tab := m.activeTab()
	tab.ready, tab.loading = true, false
	tab.rep = report.Dummy(tab.sym, fixed)

	joined := strings.Join(m.sidebarLines(24, 44), "\n")
	if !strings.Contains(joined, "KONSISTEN") {
		t.Fatalf("sidebar tanpa blok KONSISTEN:\n%s", joined)
	}
	ins := tab.rep.Insight
	want := fmt.Sprintf("%s · win %.0f%%", render.Month(int(ins.SteadyMonth)), ins.SteadyWin)
	if !strings.Contains(joined, want) {
		t.Errorf("sidebar tidak memuat %q:\n%s", want, joined)
	}
	if !hasBraille(joined) {
		t.Errorf("donat sidebar harus braille:\n%s", joined)
	}
}

func TestSidebarDonutASCII(t *testing.T) {
	m := New(Options{NoColor: true, ASCII: true, Now: func() time.Time { return fixed }})
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	tab := m.activeTab()
	tab.ready, tab.loading = true, false
	tab.rep = report.Dummy(tab.sym, fixed)

	joined := strings.Join(m.sidebarLines(24, 44), "\n")
	if hasBraille(joined) {
		t.Fatalf("sidebar ASCII memuat braille:\n%s", joined)
	}
	if !strings.Contains(joined, "KONSISTEN") {
		t.Errorf("sidebar ASCII tanpa blok KONSISTEN:\n%s", joined)
	}
	if !strings.Contains(joined, "#") {
		t.Errorf("donat ASCII harus berupa bar '#'/'-' saat ini:\n%s", joined)
	}
}

func TestToastShowsMessage(t *testing.T) {
	m := newTest(100, 30)
	m.setFlash("cache ditulis", false)
	view := m.View()
	if !strings.Contains(view, "cache ditulis") {
		t.Error("toast harus memuat pesan flash")
	}
	if got := strings.Count(view, "\n") + 1; got != 30 {
		t.Errorf("toast mengubah tinggi view: %d baris", got)
	}
}

func TestSidebarSparkline(t *testing.T) {
	m := newTest(100, 30)
	lines := m.sidebarLines(24, 28)
	found := false
	for _, ln := range lines {
		for _, r := range ln {
			if r >= '\u2800' && r <= '\u28ff' {
				found = true
				break
			}
		}
	}
	if !found {
		t.Errorf("sidebar harus memuat sparkline tren:\n%s", strings.Join(lines, "\n"))
	}
	if got := m.tabSparkline(m.activeTab(), 3); got != "" {
		t.Errorf("sparkline terlalu sempit (<4) harus kosong, dapat %q", got)
	}
}

func TestStaleSidebarAndToast(t *testing.T) {
	newStale := func(age time.Duration) *Model {
		m := New(Options{
			NoColor:  true,
			Now:      func() time.Time { return fixed },
			CacheTTL: time.Minute,
		})
		m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
		tab := m.activeTab()
		tab.ready = true
		tab.loading = false
		tab.rep.CacheAge = age
		return m
	}

	stale := newStale(2 * time.Minute)
	if !stale.isStale(stale.activeTab()) {
		t.Fatal("umur 2m dengan TTL 1m harus stale")
	}
	joined := strings.Join(stale.sidebarLines(24, 28), "\n")
	if !strings.Contains(joined, "stale") || !strings.Contains(joined, "⚠") {
		t.Errorf("sidebar stale harus ada peringatan:\n%s", joined)
	}

	fresh := newStale(30 * time.Second)
	if fresh.isStale(fresh.activeTab()) {
		t.Fatal("umur 30s dengan TTL 1m tidak boleh stale")
	}
	if strings.Contains(strings.Join(fresh.sidebarLines(24, 28), "\n"), "status    stale") {
		t.Error("sidebar segar tidak boleh menampilkan status stale")
	}
}
