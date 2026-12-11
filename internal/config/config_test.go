package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDefaultValid(t *testing.T) {
	cfg := Default()
	if err := cfg.Validate(); err != nil {
		t.Fatalf("default harus valid: %v", err)
	}
	if cfg.Active().Name != "crypto" {
		t.Errorf("profil aktif = %q", cfg.Active().Name)
	}
	if got := cfg.Active().SRTolerancePct; got != 2.0 {
		t.Errorf("toleransi S&R default = %v, mau 2.0", got)
	}
	if got := cfg.Active().SRClusterTolerancePct; got != 2.0 {
		t.Errorf("cluster tolerance default = %v, mau 2.0", got)
	}
}

func TestLoadMissingUsesDefault(t *testing.T) {
	cfg, err := Load(filepath.Join(t.TempDir(), "tidak-ada.json"))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.CachePath != "cache.json" || len(cfg.Symbols) != 3 {
		t.Errorf("default tidak terpakai: %+v", cfg)
	}
}

func TestLoadOverride(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	err := os.WriteFile(path, []byte(`{
		"cache": "data/c.json",
		"symbols": ["btc", "eth"],
		"profile": "crypto",
		"history_days": 2000,
		"profiles": {"crypto": {"sma": [10, 30, 90], "ema_fast": 10, "ema_slow": 30,
			"sr_tolerance_pct": 1.25, "sr_cluster_tolerance_pct": 3.5, "cache_ttl_minutes": 2}}
	}`), 0o644)
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	p := cfg.Active()
	if cfg.CachePath != "data/c.json" || len(cfg.Symbols) != 2 {
		t.Errorf("override dasar gagal: %+v", cfg)
	}
	if len(p.SMA) != 3 || p.EMAFast != 10 || p.EMASlow != 30 || p.SRTolerancePct != 1.25 || p.SRClusterTolerancePct != 3.5 {
		t.Errorf("override profil gagal: %+v", p)
	}
	if p.SRWeeks != 52 || p.SeasonYears != 5 {
		t.Errorf("field yang tidak disebut harus tetap default: %+v", p)
	}
}

func TestLoadInvalid(t *testing.T) {
	cases := map[string]string{
		"json":      `{`,
		"simbol":    `{"symbols": ["BTC/USD"]}`,
		"profil":    `{"profile": "tidak-ada"}`,
		"sma":       `{"profiles": {"crypto": {"sma": [50, 20]}}}`,
		"ema":       `{"profiles": {"crypto": {"ema_fast": 50, "ema_slow": 20}}}`,
		"history":   `{"history_days": 100}`,
		"toleransi": `{"profiles": {"crypto": {"sr_tolerance_pct": 0.5}}}`,
		"cluster":   `{"profiles": {"crypto": {"sr_cluster_tolerance_pct": 0.5}}}`,
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "config.json")
			if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
				t.Fatal(err)
			}
			if _, err := Load(path); err == nil {
				t.Fatalf("config %q harus ditolak", body)
			} else if !strings.Contains(err.Error(), "config") {
				t.Errorf("error kurang jelas: %v", err)
			}
		})
	}
}

func TestLoadLegacyToleranceOnly(t *testing.T) {
	// Config lama tanpa sr_cluster_tolerance_pct harus tetap memakai satu
	// angka untuk jarak minimum dan lebar cluster.
	path := filepath.Join(t.TempDir(), "config.json")
	err := os.WriteFile(path, []byte(`{
		"profiles": {"crypto": {"sr_tolerance_pct": 1.25}}
	}`), 0o644)
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	p := cfg.Active()
	if p.SRClusterTolerancePct != 1.25 {
		t.Errorf("cluster = %v, harus mengikuti toleransi 1.25", p.SRClusterTolerancePct)
	}
}

func TestLoadKeyOverride(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	err := os.WriteFile(path, []byte(`{
		"keys": {"leader": "ctrl+a", "help": "h"}
	}`), 0o644)
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Keys["leader"] != "ctrl+a" || cfg.Keys["help"] != "h" {
		t.Errorf("keys = %+v", cfg.Keys)
	}
}

func TestLoadRejectsBadKeys(t *testing.T) {
	for name, body := range map[string]string{
		"aksi":   `{"keys": {"tidak_ada": "x"}}`,
		"kosong": `{"keys": {"leader": "  "}}`,
	} {
		path := filepath.Join(t.TempDir(), name+".json")
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := Load(path); err == nil {
			t.Errorf("%s: config harus ditolak", name)
		}
	}
}

func TestLoadChartDays(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	err := os.WriteFile(path, []byte(`{
		"profiles": {"crypto": {"chart_days": 45}}
	}`), 0o644)
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := cfg.Active().ChartDays; got != 45 {
		t.Errorf("chart_days = %d, mau 45", got)
	}
}

func TestRejectBadChartDays(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	err := os.WriteFile(path, []byte(`{
		"profiles": {"crypto": {"chart_days": 5}}
	}`), 0o644)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); err == nil || !strings.Contains(err.Error(), "chart_days") {
		t.Errorf("chart_days di bawah batas harus ditolak: %v", err)
	}
}
