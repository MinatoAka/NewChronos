package tui

import (
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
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

func TestThemeToggle(t *testing.T) {
	m := newTest(100, 30)
	if !m.theme.Dark {
		t.Fatal("default harus gelap")
	}
	m.runCommand("theme")
	if m.theme.Dark {
		t.Error("toggle harus jadi terang")
	}
	m.runCommand("theme")
	if !m.theme.Dark {
		t.Error("toggle kedua harus kembali gelap")
	}
}
