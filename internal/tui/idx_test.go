package tui

import (
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/MinatoAka/NewChronos/internal/config"
	"github.com/MinatoAka/NewChronos/internal/market"
)

func TestIdxOpenSymbolPersistsCanonical(t *testing.T) {
	path := writeConfig(t, `{
  "market": "idx",
  "symbols": ["BBCA.JK"],
  "profile": "stock"
}`)
	m := New(Options{
		NoColor:    true,
		Market:     market.IDX,
		Symbols:    []string{"BBCA.JK"},
		ConfigPath: path,
		Profile:    "stock",
		Now:        func() time.Time { return fixed },
	})
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})

	if got := m.tabs[0].sym.Native; got != "BBCA.JK" {
		t.Fatalf("tab awal = %q", got)
	}
	if !strings.Contains(m.prompt.description, "Saham IDX") {
		t.Errorf("deskripsi prompt = %q", m.prompt.description)
	}

	// Ticker polos harus diparse sebagai saham IDX dan disimpan kanonik.
	m.prompt.show()
	for _, r := range "tlkm" {
		m.Update(runes(string(r)))
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if len(m.tabs) != 2 || m.tabs[1].sym.Native != "TLKM.JK" {
		t.Fatalf("tab setelah buka = %+v", m.tabs)
	}

	cfg, err := config.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(cfg.Symbols, ","); got != "BBCA.JK,TLKM.JK" {
		t.Errorf("symbols = %q", got)
	}

	// Tutup tab menghapus simbol yang sama meski input awal pakai ticker polos.
	m.active = 1
	m.closeTab()
	cfg, err = config.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(cfg.Symbols, ","); got != "BBCA.JK" {
		t.Errorf("setelah tutup = %q", got)
	}
}

func TestCryptoPromptRejectsIdxSymbol(t *testing.T) {
	m := New(Options{
		NoColor: true,
		Symbols: []string{"BTC/IDR"},
		Now:     func() time.Time { return fixed },
	})
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	before := len(m.tabs)

	m.prompt.show()
	for _, r := range "bbca.jk" {
		m.Update(runes(string(r)))
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})

	if len(m.tabs) != before {
		t.Fatalf("simbol IDX tidak boleh membuka tab di sesi kripto: %+v", m.tabs)
	}
	if !m.flashErr || !strings.Contains(m.flash, "--market idx") {
		t.Errorf("flash = %q err=%v", m.flash, m.flashErr)
	}
}

func TestIdxNoPersistKeepsConfig(t *testing.T) {
	path := writeConfig(t, `{
  "market": "idx",
  "symbols": ["BBCA.JK"],
  "profile": "stock"
}`)
	m := New(Options{
		NoColor:    true,
		Market:     market.IDX,
		Symbols:    []string{"BBCA.JK"},
		ConfigPath: path,
		Profile:    "stock",
		NoPersist:  true,
		Now:        func() time.Time { return fixed },
	})
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	m.prompt.show()
	for _, r := range "tlkm" {
		m.Update(runes(string(r)))
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})

	cfg, err := config.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(cfg.Symbols, ","); got != "BBCA.JK" {
		t.Errorf("NoPersist harus membiarkan config, dapat %q", got)
	}
}
