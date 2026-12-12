package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSaveCreatesCleanConfig(t *testing.T) {
	p := filepath.Join(t.TempDir(), "config.json")
	cfg := &Config{Theme: "nord"}
	if err := cfg.Save(p); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), "null") {
		t.Fatalf("file baru tidak boleh berisi null:\n%s", b)
	}
	if !strings.Contains(string(b), `"theme": "nord"`) {
		t.Fatalf("theme hilang:\n%s", b)
	}
	// file harus tetap bisa di-load sebagai config valid (default + tema)
	loaded, err := Load(p)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Theme != "nord" {
		t.Fatalf("tema tidak terbaca: %q", loaded.Theme)
	}
}

func TestAddSymbolAppendsWithoutLosingFields(t *testing.T) {
	p := filepath.Join(t.TempDir(), "config.json")
	orig := `{
  "theme": "nord",
  "symbols": ["BTC/IDR", "ETH/IDR"],
  "profiles": {"crypto": {"chart_days": 90}}
}`
	if err := os.WriteFile(p, []byte(orig), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := AddSymbol(p, "XRP/IDR"); err != nil {
		t.Fatal(err)
	}
	// simbol setara (btc) tidak boleh menambah duplikat
	if err := AddSymbol(p, "btc"); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load(p)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(cfg.Symbols, ","); got != "BTC/IDR,ETH/IDR,XRP/IDR" {
		t.Errorf("symbols = %q", got)
	}
	if cfg.Theme != "nord" {
		t.Errorf("tema hilang: %q", cfg.Theme)
	}
	if cfg.Active().ChartDays != 90 {
		t.Errorf("chart_days hilang: %d", cfg.Active().ChartDays)
	}
}

func TestSetChartDaysWritesActiveProfile(t *testing.T) {
	p := filepath.Join(t.TempDir(), "config.json")
	orig := `{
  "theme": "gruvbox",
  "symbols": ["BTC/IDR"],
  "profiles": {"crypto": {"chart_days": 90}}
}`
	if err := os.WriteFile(p, []byte(orig), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := SetChartDays(p, "crypto", 180); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load(p)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Active().ChartDays != 180 {
		t.Errorf("chart_days = %d, mau 180", cfg.Active().ChartDays)
	}
	if cfg.Theme != "gruvbox" {
		t.Errorf("tema hilang: %q", cfg.Theme)
	}
	if len(cfg.Symbols) != 1 || cfg.Symbols[0] != "BTC/IDR" {
		t.Errorf("symbols berubah: %v", cfg.Symbols)
	}
}

func TestMergeSymbolsSeedsFromTabs(t *testing.T) {
	p := filepath.Join(t.TempDir(), "config.json")
	if err := MergeSymbols(p, []string{"BTC/IDR", "ETH/IDR", "XRP/IDR"}); err != nil {
		t.Fatal(err)
	}
	if err := MergeSymbols(p, []string{"XRP/IDR", "SOL/IDR"}); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(p)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(cfg.Symbols, ","); got != "BTC/IDR,ETH/IDR,XRP/IDR,SOL/IDR" {
		t.Errorf("symbols = %q", got)
	}
}

func TestRemoveSymbolKeepsOthers(t *testing.T) {
	p := filepath.Join(t.TempDir(), "config.json")
	if err := MergeSymbols(p, []string{"BTC/IDR", "ETH/IDR", "XRP/IDR"}); err != nil {
		t.Fatal(err)
	}
	// bentuk kanonik lain untuk simbol yang sama tetap terhapus
	if err := RemoveSymbol(p, "eth"); err != nil {
		t.Fatal(err)
	}
	// simbol yang tidak ada tidak mengubah apa pun
	if err := RemoveSymbol(p, "SOL/IDR"); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load(p)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(cfg.Symbols, ","); got != "BTC/IDR,XRP/IDR" {
		t.Errorf("symbols = %q", got)
	}
}

func TestSetChartDaysCreatesMissingProfile(t *testing.T) {
	p := filepath.Join(t.TempDir(), "config.json")
	if err := SetChartDays(p, "crypto", 45); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(p)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Active().ChartDays != 45 {
		t.Errorf("chart_days = %d, mau 45", cfg.Active().ChartDays)
	}
}
