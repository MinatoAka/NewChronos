package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"github.com/MinatoAka/NewChronos/internal/config"
	"github.com/MinatoAka/NewChronos/internal/market"
)

// chartStub adalah stubLoader yang juga bisa menerima perubahan chart days.
type chartStub struct {
	stubLoader
	days int
}

func (s *chartStub) SetChartDays(days int) { s.days = days }

func writeConfig(t *testing.T, body string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestPaletteChartDaysAppliesAndSaves(t *testing.T) {
	path := writeConfig(t, `{
  "profile": "crypto",
  "symbols": ["BTC/IDR"],
  "profiles": {"crypto": {"chart_days": 90}}
}`)
	load := &chartStub{}
	m := New(Options{
		NoColor:    true,
		Loader:     load,
		ConfigPath: path,
		Profile:    "crypto",
		ChartDays:  90,
		Now:        func() time.Time { return fixed },
	})
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})

	m.Update(tea.KeyMsg{Type: tea.KeyCtrlP})
	for _, r := range "chart days" {
		m.Update(runes(string(r)))
	}
	if len(m.pal.filtered) != 1 || m.pal.filtered[0].id != "chartdays" {
		t.Fatalf("filter chart days = %+v", m.pal.filtered)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if !m.daysPrompt.open {
		t.Fatal("enter harus membuka prompt chart days")
	}
	if view := m.View(); !strings.Contains(view, "Chart days") {
		t.Errorf("View harus menampilkan prompt chart days:\n%s", view)
	}

	for _, r := range "180" {
		m.Update(runes(string(r)))
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})

	if m.chartDays != 180 {
		t.Errorf("chartDays model = %d, mau 180", m.chartDays)
	}
	if load.days != 180 {
		t.Errorf("loader.SetChartDays = %d, mau 180", load.days)
	}
	if !m.tabs[0].loading {
		t.Error("tab harus dimuat ulang setelah chart days berubah")
	}

	cfg, err := config.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Active().ChartDays != 180 {
		t.Errorf("chart_days tersimpan = %d, mau 180", cfg.Active().ChartDays)
	}
}

func TestChartDaysPromptFitsTerminal(t *testing.T) {
	for _, tc := range []struct{ w, h int }{{40, 14}, {60, 20}, {100, 30}} {
		m := newTest(tc.w, tc.h)
		m.daysPrompt.show()
		view := m.View()
		lines := strings.Split(view, "\n")
		if len(lines) != tc.h {
			t.Errorf("%dx%d: tinggi %d, mau %d", tc.w, tc.h, len(lines), tc.h)
		}
		for i, ln := range lines {
			if w := ansi.StringWidth(ln); w > tc.w {
				t.Errorf("%dx%d: baris %d lebar %d > %d: %q", tc.w, tc.h, i, w, tc.w, ln)
				break
			}
		}
	}
}

func TestChartDaysRejectsOutOfRange(t *testing.T) {
	m := newTest(100, 30)
	m.daysPrompt.show()
	for _, r := range "999" {
		m.Update(runes(string(r)))
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m.chartDays != 0 {
		t.Errorf("nilai di luar rentang tidak boleh diterapkan, dapat %d", m.chartDays)
	}
	if !m.flashErr || !strings.Contains(m.flash, "10..365") {
		t.Errorf("harus ada pesan galat, flash=%q err=%v", m.flash, m.flashErr)
	}
}

func TestCloseTabRemovesSymbolFromConfig(t *testing.T) {
	path := writeConfig(t, `{
  "symbols": ["BTC/IDR", "XRP/IDR"],
  "profiles": {"crypto": {"chart_days": 90}}
}`)
	m := New(Options{
		NoColor:    true,
		Symbols:    []string{"BTC/IDR", "XRP/IDR"},
		ConfigPath: path,
		Now:        func() time.Time { return fixed },
	})
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})

	// tutup tab aktif (XRP, tab kedua)
	m.active = 1
	m.closeTab()

	cfg, err := config.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(cfg.Symbols, ","); got != "BTC/IDR" {
		t.Errorf("symbols setelah tutup tab = %q", got)
	}

	// tab terakhir tidak bisa ditutup, jadi simbolnya tetap tersimpan
	m.closeTab()
	cfg, err = config.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(cfg.Symbols, ","); got != "BTC/IDR" {
		t.Errorf("tab terakhir tidak boleh menghapus simbol, dapat %q", got)
	}
}

func TestOpenSymbolPersistsToConfig(t *testing.T) {
	path := writeConfig(t, `{
  "symbols": ["BTC/IDR"],
  "profiles": {"crypto": {"chart_days": 90}}
}`)
	m := New(Options{NoColor: true, Symbols: []string{"BTC/IDR"}, ConfigPath: path, Now: func() time.Time { return fixed }})
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})

	sym, err := market.Parse("XRP")
	if err != nil {
		t.Fatal(err)
	}
	m.openSymbol(sym)
	// membuka simbol yang sama tidak boleh menduplikasi
	m.openSymbol(sym)

	cfg, err := config.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(cfg.Symbols, ","); got != "BTC/IDR,XRP/IDR" {
		t.Errorf("symbols tersimpan = %q", got)
	}
}
