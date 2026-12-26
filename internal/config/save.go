// Package config memuat config.json dan menyediakan default yang aman.
package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"

	"github.com/MinatoAka/NewChronos/internal/market"
)

// Save menulis preferensi yang diubah dari TUI ke path agar tersimpan untuk
// sesi berikutnya. Hanya tema yang ditulis; field lain tetap dari file asli.
func (c *Config) Save(path string) error {
	if path == "" {
		return nil
	}
	raw, err := loadRaw(path)
	if err != nil {
		return err
	}
	raw.Theme = c.Theme
	return writeRaw(path, raw)
}

// AddSymbol menambahkan satu simbol ke daftar symbols di config.json.
func AddSymbol(path, symbol string) error {
	return MergeSymbols(path, []string{symbol})
}

// MergeSymbols adalah varian kripto dari MergeSymbolsFor.
func MergeSymbols(path string, symbols []string) error {
	return MergeSymbolsFor(path, market.Crypto, symbols)
}

// rawProfileSymbols mengembalikan daftar simbol sumber untuk satu
// pasar dari file mentah, plus pasar efektif file untuk keputusan
// migrasi. Sumber kanoniknya daftar profil; top-level "symbols"
// lama hanya fallback untuk pasar aktif file yang profilnya belum
// punya daftar, dan dihapus dari file saat profil itu disimpan.
func rawProfileSymbols(raw rawConfig, mkt market.Market) (target []string, effective market.Market, empty bool) {
	effective = market.Crypto
	empty = raw.Market == "" && len(raw.Symbols) == 0
	for _, p := range raw.Profiles {
		if len(p.Symbols) > 0 {
			empty = false
		}
	}
	if raw.Market != "" {
		if m, err := market.ParseMarket(raw.Market); err == nil {
			effective = m
		}
	}
	name := defaultProfileName(mkt)
	profile, hasProfile := raw.Profiles[name]
	if hasProfile && len(profile.Symbols) > 0 {
		return append([]string(nil), profile.Symbols...), effective, empty
	}
	if effective == mkt && len(raw.Symbols) > 0 {
		return append([]string(nil), raw.Symbols...), effective, empty
	}
	return nil, effective, empty
}

// MergeSymbolsFor menambahkan simbol yang belum ada ke daftar profil
// pasarnya di config.json (profiles.<profil>.symbols — satu-satunya
// tempat kanonik untuk semua pasar) tanpa menghapus simbol lain dan
// tanpa mengubah urutan yang sudah tersimpan. Perbandingan memakai
// ParseFor, jadi "BBCA" == "BBCA.JK" pada pasar IDX dan "btc" ==
// "BTC/IDR" pada pasar kripto. Kalau sumbernya masih top-level lama
// (migrasi), field top-level itu dihapus dari file setelah daftar
// profilnya ditulis; pasar/top-level profil lain tidak disentuh.
func MergeSymbolsFor(path string, mkt market.Market, symbols []string) error {
	if path == "" || len(symbols) == 0 {
		return nil
	}
	raw, err := loadRaw(path)
	if err != nil {
		return err
	}
	target, effective, empty := rawProfileSymbols(raw, mkt)
	changed := false
	for _, sym := range symbols {
		found := false
		for _, s := range target {
			if sameSymbolFor(mkt, s, sym) {
				found = true
				break
			}
		}
		if !found {
			// Simpan bentuk kanonik supaya pasar tetap jelas saat dibaca ulang.
			if parsed, err := market.ParseFor(mkt, sym); err == nil {
				sym = parsed.Canonical()
			}
			target = append(target, sym)
			changed = true
		}
	}
	if !changed {
		return nil
	}
	if raw.Profiles == nil {
		raw.Profiles = make(map[string]rawProfile)
	}
	name := defaultProfileName(mkt)
	p := raw.Profiles[name]
	p.Symbols = append([]string(nil), target...)
	raw.Profiles[name] = p
	if mkt == effective {
		// Migrasi selesai: jangan sisakan daftar ganda di top-level.
		raw.Symbols = nil
	} else if empty && mkt != market.Crypto {
		// File yang baru dibuat dari simbol saham harus tetap
		// terbaca sebagai pasarnya, bukan default kripto.
		raw.Market = string(mkt)
	}
	return writeRaw(path, raw)
}

// RemoveSymbol adalah varian kripto dari RemoveSymbolFor.
func RemoveSymbol(path, symbol string) error {
	return RemoveSymbolFor(path, market.Crypto, symbol)
}

// RemoveSymbolFor menghapus simbol dari daftar profil pasarnya di
// config.json. Simbol lain tetap pada urutannya; simbol yang tidak ada
// tidak menghasilkan error. Pasar/top-level file tidak pernah diganti
// oleh penghapusan di profil lain.
func RemoveSymbolFor(path string, mkt market.Market, symbol string) error {
	if path == "" {
		return nil
	}
	raw, err := loadRaw(path)
	if err != nil {
		return err
	}
	target, effective, _ := rawProfileSymbols(raw, mkt)
	var kept []string
	changed := false
	for _, s := range target {
		if sameSymbolFor(mkt, s, symbol) {
			changed = true
			continue
		}
		kept = append(kept, s)
	}
	if !changed {
		return nil
	}
	if raw.Profiles == nil {
		raw.Profiles = make(map[string]rawProfile)
	}
	name := defaultProfileName(mkt)
	p := raw.Profiles[name]
	p.Symbols = append([]string(nil), kept...)
	raw.Profiles[name] = p
	if mkt == effective {
		// Migrasi selesai: jangan sisakan daftar ganda di top-level.
		raw.Symbols = nil
	}
	return writeRaw(path, raw)
}

// SetChartDays menulis chart_days untuk profil tertentu di config.json,
// membuat entri profil bila belum ada. Profil lain tidak disentuh.
func SetChartDays(path, profile string, days int) error {
	if path == "" || profile == "" {
		return nil
	}
	raw, err := loadRaw(path)
	if err != nil {
		return err
	}
	if raw.Profiles == nil {
		raw.Profiles = make(map[string]rawProfile)
	}
	p := raw.Profiles[profile]
	p.ChartDays = days
	raw.Profiles[profile] = p
	return writeRaw(path, raw)
}

// loadRaw membaca config mentah. File yang belum ada dianggap config kosong,
// jadi preferensi TUI tetap bisa disimpan sebelum config.json dibuat.
func loadRaw(path string) (rawConfig, error) {
	var raw rawConfig
	b, err := os.ReadFile(path)
	switch {
	case err == nil:
		if err := json.Unmarshal(b, &raw); err != nil {
			return raw, fmt.Errorf("%s: %w", path, err)
		}
	case errors.Is(err, fs.ErrNotExist):
		// mulai dari kosong
	default:
		return raw, fmt.Errorf("%s: %w", path, err)
	}
	return raw, nil
}
func writeRaw(path string, raw rawConfig) error {
	out, err := json.MarshalIndent(raw, "", "  ")
	if err != nil {
		return err
	}
	out = append(out, '\n')
	return os.WriteFile(path, out, 0o644)
}
