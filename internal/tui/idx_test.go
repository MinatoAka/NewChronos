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

func TestCryptoPromptOpensIdxSymbolSessionOnly(t *testing.T) {
	path := writeConfig(t, `{
  "symbols": ["BTC/IDR"],
  "profile": "crypto"
}`)
	m := New(Options{
		NoColor:    true,
		Symbols:    []string{"BTC/IDR"},
		ConfigPath: path,
		Profile:    "crypto",
		Now:        func() time.Time { return fixed },
	})
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})

	if !strings.Contains(m.prompt.description, "BBCA.JK") {
		t.Errorf("deskripsi prompt kripto harus mencontohkan saham bersufiks: %q", m.prompt.description)
	}

	m.prompt.show()
	for _, r := range "bbca.jk" {
		m.Update(runes(string(r)))
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})

	if len(m.tabs) != 2 || m.tabs[1].sym.Market != market.IDX || m.tabs[1].sym.Native != "BBCA.JK" {
		t.Fatalf("tab saham eksplisit harus terbuka di sesi kripto: %+v", m.tabs)
	}

	// Tab lintas pasar tidak ditulis ke config kripto.
	cfg, err := config.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(cfg.Symbols, ","); got != "BTC/IDR" {
		t.Errorf("symbols config kripto tercampur saham: %q", got)
	}

	// Menutupnya juga tidak menyentuh config.
	m.active = 1
	m.closeTab()
	cfg, err = config.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(cfg.Symbols, ","); got != "BTC/IDR" {
		t.Errorf("symbols setelah tutup tab saham: %q", got)
	}
}

func TestStaleUsesMarketTTL(t *testing.T) {
	ttls := map[market.Market]time.Duration{market.Crypto: 5 * time.Minute, market.IDX: time.Hour}

	idx := New(Options{NoColor: true, Market: market.IDX, Symbols: []string{"BBCA.JK"}, CacheTTL: 5 * time.Minute, CacheTTLs: ttls, Now: func() time.Time { return fixed }})
	idx.tabs[0].rep.CacheAge = 9 * time.Minute
	if idx.isStale(idx.activeTab()) {
		t.Error("tab saham umur 9m tidak boleh stale dengan TTL stock 60m")
	}

	crypto := New(Options{NoColor: true, Symbols: []string{"BTC/IDR"}, CacheTTL: 5 * time.Minute, CacheTTLs: ttls, Now: func() time.Time { return fixed }})
	crypto.tabs[0].rep.CacheAge = 9 * time.Minute
	if !crypto.isStale(crypto.activeTab()) {
		t.Error("tab kripto umur 9m harus stale dengan TTL crypto 5m")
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
