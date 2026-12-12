package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/MinatoAka/NewChronos/internal/market"
)

func writeMarketConfig(t *testing.T, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLoadIdxDefaults(t *testing.T) {
	path := writeMarketConfig(t, `{"market": "idx"}`)
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Market != market.IDX {
		t.Errorf("market = %q", cfg.Market)
	}
	if cfg.Profile != "stock" {
		t.Errorf("profil = %q, mau stock", cfg.Profile)
	}
	if got := strings.Join(cfg.Symbols, ","); got != "BBCA.JK,BBRI.JK,TLKM.JK" {
		t.Errorf("symbols default = %q", got)
	}
	if cfg.Active().CacheTTL != cfg.Profiles["stock"].CacheTTL {
		t.Error("profil aktif harus stock")
	}
}

func TestLoadIdxExplicitSymbols(t *testing.T) {
	path := writeMarketConfig(t, `{
		"market": "idx",
		"symbols": ["bbca", "TLKM.JK", "asii:jkt"]
	}`)
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(cfg.Symbols, ","); got != "bbca,TLKM.JK,asii:jkt" {
		t.Errorf("symbols = %q (isi config tidak boleh ditulis ulang)", got)
	}
}

func TestLoadIdxMixedProfileNormalizes(t *testing.T) {
	// Config lama kripto yang hanya ditambah market=idx: profil bawaan lawan
	// pasar harus diganti stock, bukan tertukar kripto.
	path := writeMarketConfig(t, `{"market": "idx", "profile": "crypto", "symbols": ["BBCA.JK"]}`)
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Profile != "stock" {
		t.Errorf("profil = %q, mau stock", cfg.Profile)
	}
	if cfg.Active().CacheTTL != cfg.Profiles["stock"].CacheTTL {
		t.Error("profil aktif harus stock")
	}
}

func TestUseMarketSameMarketNormalizesProfile(t *testing.T) {
	cfg := Default()
	cfg.Market = market.IDX
	cfg.Profile = "crypto"
	cfg.UseMarket(market.IDX)
	if cfg.Profile != "stock" {
		t.Errorf("profil = %q, mau stock", cfg.Profile)
	}
}

func TestLoadIdxRejectsCryptoSymbol(t *testing.T) {
	path := writeMarketConfig(t, `{"market": "idx", "symbols": ["BTC/IDR"]}`)
	if _, err := Load(path); err == nil {
		t.Fatal("simbol kripto di pasar idx harus error")
	}
}

func TestLoadRejectsIdxSymbolInCryptoConfig(t *testing.T) {
	path := writeMarketConfig(t, `{"symbols": ["BBCA.JK"]}`)
	_, err := Load(path)
	if err == nil || !strings.Contains(err.Error(), "pasar idx") {
		t.Errorf("err = %v", err)
	}
}

func TestLoadUSDefaults(t *testing.T) {
	path := writeMarketConfig(t, `{"market": "us"}`)
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Profile != "us" {
		t.Errorf("profil = %q, mau us", cfg.Profile)
	}
	if got := strings.Join(cfg.Symbols, ","); got != "AAPL,MSFT,NVDA" {
		t.Errorf("symbols = %q", got)
	}

	path = writeMarketConfig(t, `{"market": "us", "symbols": ["AAPL", "^GSPC", "0700.HK"]}`)
	cfg, err = Load(path)
	if err != nil {
		t.Fatalf("simbol Yahoo universal harus valid: %v", err)
	}
	if cfg.Profile != "us" {
		t.Errorf("profil eksplisit = %q, mau us", cfg.Profile)
	}
}

func TestUseMarket(t *testing.T) {
	cfg := Default()
	cfg.UseMarket(market.IDX)
	if cfg.Market != market.IDX || cfg.Profile != "stock" {
		t.Errorf("market/profil = %q/%q", cfg.Market, cfg.Profile)
	}
	if len(cfg.Symbols) == 0 || cfg.Symbols[0] != "BBCA.JK" {
		t.Errorf("symbols = %v", cfg.Symbols)
	}
	cfg.UseMarket(market.Crypto)
	if cfg.Market != market.Crypto || cfg.Profile != "crypto" {
		t.Errorf("kembali ke crypto = %q/%q", cfg.Market, cfg.Profile)
	}
	cfg.UseMarket(market.US)
	if cfg.Market != market.US || cfg.Profile != "us" {
		t.Errorf("ke us = %q/%q", cfg.Market, cfg.Profile)
	}
	if len(cfg.Symbols) == 0 || cfg.Symbols[0] != "AAPL" {
		t.Errorf("symbols us = %v", cfg.Symbols)
	}
}

func TestMergeRemoveSymbolsForIdx(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	if err := MergeSymbolsFor(path, market.IDX, []string{"BBCA"}); err != nil {
		t.Fatal(err)
	}
	// Bentuk lain untuk simbol yang sama tidak boleh menambah duplikat.
	if err := MergeSymbolsFor(path, market.IDX, []string{"bbca.jk", "TLKM"}); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(cfg.Symbols, ","); got != "BBCA.JK,TLKM.JK" {
		t.Errorf("symbols = %q", got)
	}

	if err := RemoveSymbolFor(path, market.IDX, "bbca.jk"); err != nil {
		t.Fatal(err)
	}
	cfg, err = Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(cfg.Symbols, ","); got != "TLKM.JK" {
		t.Errorf("setelah hapus = %q", got)
	}
}
