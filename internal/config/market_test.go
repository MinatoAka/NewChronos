package config

import (
	"encoding/json"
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

// TestSymbolsStoredPerProfile memastikan simbol IDX/US tersimpan di
// profilnya sendiri di config.json, bukan hanya sesi: file tetap
// market=crypto dengan top-level symbols kripto, sementara
// profiles.stock.symbols dan profiles.us.symbols terisi sendiri.
func TestSymbolsStoredPerProfile(t *testing.T) {
	path := writeMarketConfig(t, `{
		"market": "crypto",
		"symbols": ["BTC/IDR"],
		"profile": "crypto"
	}`)
	if err := MergeSymbolsFor(path, market.IDX, []string{"BBCA", "TLKM.JK"}); err != nil {
		t.Fatal(err)
	}
	if err := MergeSymbolsFor(path, market.US, []string{"^GSPC", "AAPL"}); err != nil {
		t.Fatal(err)
	}
	if err := MergeSymbolsFor(path, market.Crypto, []string{"ETH/IDR"}); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Market != market.Crypto {
		t.Errorf("market file tidak boleh berubah dari crypto, dapat %s", cfg.Market)
	}
	if got := strings.Join(cfg.Symbols, ","); got != "BTC/IDR,ETH/IDR" {
		t.Errorf("symbols aktif (crypto) = %q", got)
	}
	if got := strings.Join(cfg.SymbolsFor(market.IDX), ","); got != "BBCA.JK,TLKM.JK" {
		t.Errorf("symbols IDX tersimpan = %q", got)
	}
	if got := strings.Join(cfg.SymbolsFor(market.US), ","); got != "^GSPC,AAPL" {
		t.Errorf("symbols US tersimpan = %q", got)
	}
	if got := strings.Join(cfg.Profiles["stock"].Symbols, ","); got != "BBCA.JK,TLKM.JK" {
		t.Errorf("profiles.stock.symbols = %q", got)
	}
	if got := strings.Join(cfg.Profiles["us"].Symbols, ","); got != "^GSPC,AAPL" {
		t.Errorf("profiles.us.symbols = %q", got)
	}

	// Hapus di profil IDX hanya menyentuh daftar IDX.
	if err := RemoveSymbolFor(path, market.IDX, "bbca"); err != nil {
		t.Fatal(err)
	}
	cfg, err = Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(cfg.SymbolsFor(market.IDX), ","); got != "TLKM.JK" {
		t.Errorf("symbols IDX setelah hapus = %q", got)
	}
	if got := strings.Join(cfg.Symbols, ","); got != "BTC/IDR,ETH/IDR" {
		t.Errorf("symbols crypto setelah hapus IDX = %q", got)
	}
	if got := strings.Join(cfg.SymbolsFor(market.US), ","); got != "^GSPC,AAPL" {
		t.Errorf("symbols US setelah hapus IDX = %q", got)
	}

	// UseMarket memakai daftar tersimpan profil tujuan, bukan hardcode.
	cfg.UseMarket(market.IDX)
	if got := strings.Join(cfg.Symbols, ","); got != "TLKM.JK" {
		t.Errorf("Symbols setelah UseMarket(idx) = %q, mau daftar tersimpan profil stock", got)
	}
}

// TestLoadProfileSymbolsSeed memastikan daftar di profiles.<profil>.symbols
// terbaca walau top-level symbols tidak ada untuk profil itu.
func TestLoadProfileSymbolsSeed(t *testing.T) {
	path := writeMarketConfig(t, `{
		"market": "crypto",
		"symbols": ["BTC/IDR"],
		"profiles": {
			"stock": {"symbols": ["GOTO.JK"]},
			"us": {"symbols": ["^DJI"]}
		}
	}`)
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(cfg.SymbolsFor(market.IDX), ","); got != "GOTO.JK" {
		t.Errorf("SymbolsFor(IDX) = %q", got)
	}
	if got := strings.Join(cfg.SymbolsFor(market.US), ","); got != "^DJI" {
		t.Errorf("SymbolsFor(US) = %q", got)
	}
	cfg.UseMarket(market.US)
	if got := strings.Join(cfg.Symbols, ","); got != "^DJI" {
		t.Errorf("Symbols setelah UseMarket(us) = %q", got)
	}
}

// TestProfileSymbolsCanonical memastikan skema diseragamkan: daftar
// profil (profiles.<profil>.symbols) satu-satunya sumber kanonik
// untuk semua pasar. Top-level "symbols" lama hanya fallback migrasi
// — dipakai Load/Merge saat profil belum punya daftar — dan dihapus
// dari file begitu daftar profilnya disimpan.
func TestProfileSymbolsCanonical(t *testing.T) {
	// File lama pola top-level saja: migrasi ke profil saat disimpan.
	path := writeMarketConfig(t, `{
		"market": "crypto",
		"symbols": ["BTC/IDR", "DOGE/IDR"],
		"profile": "crypto"
	}`)
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(cfg.Symbols, ","); got != "BTC/IDR,DOGE/IDR" {
		t.Fatalf("Load migrasi top-level lama: %q", got)
	}
	if err := MergeSymbolsFor(path, market.Crypto, []string{"XRP/IDR"}); err != nil {
		t.Fatal(err)
	}
	cfg, err = Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(cfg.Symbols, ","); got != "BTC/IDR,DOGE/IDR,XRP/IDR" {
		t.Errorf("setelah migrasi = %q", got)
	}
	assertNoTopLevelSymbols(t, path)

	// Kedua daftar ada dan berbeda: profil yang kanonik dan menang.
	path = writeMarketConfig(t, `{
		"market": "crypto",
		"symbols": ["BTC/IDR", "DOGE/IDR"],
		"profile": "crypto",
		"profiles": {"crypto": {"symbols": ["BTC/IDR", "SOL/IDR"]}}
	}`)
	cfg, err = Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(cfg.Symbols, ","); got != "BTC/IDR,SOL/IDR" {
		t.Fatalf("Load harus memakai daftar profil kanonik: %q", got)
	}
	if err := MergeSymbolsFor(path, market.Crypto, []string{"XRP/IDR"}); err != nil {
		t.Fatal(err)
	}
	cfg, err = Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(cfg.Symbols, ","); got != "BTC/IDR,SOL/IDR,XRP/IDR" {
		t.Errorf("merge harus dari daftar profil: %q", got)
	}
	assertNoTopLevelSymbols(t, path)

	if err := RemoveSymbolFor(path, market.Crypto, "SOL/IDR"); err != nil {
		t.Fatal(err)
	}
	cfg, err = Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(cfg.Symbols, ","); got != "BTC/IDR,XRP/IDR" {
		t.Errorf("setelah hapus: %q", got)
	}
}

func assertNoTopLevelSymbols(t *testing.T, path string) {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var top map[string]json.RawMessage
	if err := json.Unmarshal(b, &top); err != nil {
		t.Fatal(err)
	}
	if _, ok := top["symbols"]; ok {
		t.Errorf("top-level symbols harus hilang setelah migrasi ke profil:\n%s", b)
	}
}

// TestUseMarketPreservesActiveSymbols memastikan daftar aktif hasil
// edit (top-level pola lama) tidak tertimpa hardcode profil saat
// pindah pasar dan kembali lagi.
func TestUseMarketPreservesActiveSymbols(t *testing.T) {
	cfg := Default()
	cfg.Symbols = []string{"DOGE/IDR"}
	cfg.UseMarket(market.Crypto)
	if got := strings.Join(cfg.Symbols, ","); got != "DOGE/IDR" {
		t.Fatalf("UseMarket pasar sama tidak boleh menimpa Symbols: %q", got)
	}
	cfg.UseMarket(market.IDX)
	if got := cfg.Symbols[0]; got != "BBCA.JK" {
		t.Fatalf("UseMarket(idx) tanpa daftar tersimpan = %q, mau bawaan BBCA.JK", got)
	}
	cfg.UseMarket(market.Crypto)
	if got := strings.Join(cfg.Symbols, ","); got != "DOGE/IDR" {
		t.Errorf("kembali ke crypto harus daftar aktif semula: %q", got)
	}
}

func TestLoadRejectsMixedProfileSymbols(t *testing.T) {
	path := writeMarketConfig(t, `{
		"market": "crypto",
		"symbols": ["BTC/IDR"],
		"profiles": {"stock": {"symbols": ["^GSPC"]}}
	}`)
	if _, err := Load(path); err == nil {
		t.Fatal("simbol US di profil stock harus error")
	}
}
