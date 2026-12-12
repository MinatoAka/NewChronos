// Package market berisi identitas pasar dan simbol.
//
// Kripto ditangani lewat Indodax dengan quote IDR/USDT, saham lokal lewat
// IDX. Tipe US sudah disiapkan supaya fase berikutnya tidak perlu membongkar
// model.
package market

import (
	"errors"
	"fmt"
	"strings"
)

// Market adalah jenis pasar.
type Market string

const (
	Crypto Market = "crypto"
	IDX    Market = "idx"
	US     Market = "us"
)

// Quote yang didukung untuk kripto. Indodax punya pair IDR dan USDT; USDC/USD
// tidak punya data candle, jadi sengaja ditolak.
const (
	QuoteIDR  = "IDR"
	QuoteUSDT = "USDT"
)

// Symbol adalah satu instrumen yang bisa dipetakan.
type Symbol struct {
	Market Market `json:"market"`
	Code   string `json:"code"`   // "BTC", "BBCA", "AAPL"
	Quote  string `json:"quote"`  // mata uang harga: "IDR"/"USDT" kripto, "IDR" saham IDX
	Native string `json:"native"` // "BTCIDR", "BBCA:JKT", "AAPL"
}

// String mengembalikan label ringkas yang dipakai di tab dan laporan.
func (s Symbol) String() string {
	switch s.Market {
	case Crypto:
		quote := s.Quote
		if quote == "" {
			quote = strings.TrimPrefix(s.Native, s.Code)
		}
		if quote == "" {
			quote = QuoteIDR
		}
		return s.Code + "/" + quote
	case IDX, US:
		// Saham cukup ditampilkan kodenya; bursa diketahui dari sumber/profil.
		return s.Code
	default:
		return s.Native
	}
}

// Canonical mengembalikan bentuk yang disimpan di config.json. Kripto memakai
// label pasangan (BTC/IDR), saham memakai ticker sumber (BBCA.JK) supaya
// pasar tetap jelas saat dibaca ulang.
func (s Symbol) Canonical() string {
	if s.Market == Crypto {
		return s.String()
	}
	return s.Native
}

// ParseMarket mengubah nama pasar dari config/flag menjadi Market.
func ParseMarket(raw string) (Market, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "", "crypto", "kripto":
		return Crypto, nil
	case "idx", "saham":
		return IDX, nil
	case "us":
		return US, nil
	default:
		return "", fmt.Errorf("pasar tidak dikenal: %q (pilih crypto atau idx)", raw)
	}
}

// DefaultSymbols adalah tab awal untuk pasar tertentu.
func DefaultSymbols(m Market) []string {
	switch m {
	case Crypto:
		return []string{"BTC/IDR", "ETH/IDR", "SOL/IDR"}
	case IDX:
		// Blue chip paling likuid; pengguna bebas mengganti di config/TUI.
		return []string{"BBCA.JK", "BBRI.JK", "TLKM.JK"}
	default:
		return nil
	}
}

// ErrUnsupported menandai simbol yang belum didukung.
var ErrUnsupported = errors.New("simbol tidak didukung")

// Parse menerima "btc", "BTCIDR", "BTC/IDR", "btc/usdt", atau "BTCUSDT".
// Simbol tanpa quote dianggap pasangan IDR.
func Parse(raw string) (Symbol, error) {
	v := strings.ToUpper(strings.TrimSpace(raw))
	v = strings.ReplaceAll(v, " ", "")
	if v == "" {
		return Symbol{}, errors.New("simbol kosong")
	}
	// Indodax hanya punya candle IDR dan USDT. "USD"/"USDC" sering dikira
	// quote, tapi ada juga koin dengan kode berakhiran USD (AUSD, TUSD), jadi
	// yang ditolak hanya bentuk quote eksplisit (slash) dan input persis
	// "USD"/"USDC".
	if v == "USD" || v == "USDC" {
		return Symbol{}, ErrUnsupported
	}

	var code, quote string
	switch {
	case strings.Contains(v, "/"):
		parts := strings.SplitN(v, "/", 2)
		code, quote = parts[0], parts[1]
	case strings.HasSuffix(v, QuoteUSDT):
		code, quote = strings.TrimSuffix(v, QuoteUSDT), QuoteUSDT
	case strings.HasSuffix(v, QuoteIDR):
		code, quote = strings.TrimSuffix(v, QuoteIDR), QuoteIDR
	default:
		code, quote = v, QuoteIDR
	}

	if !validQuote(quote) {
		return Symbol{}, ErrUnsupported
	}
	if !validCode(code) {
		return Symbol{}, errors.New("kode simbol tidak valid")
	}
	return Symbol{Market: Crypto, Code: code, Quote: quote, Native: code + quote}, nil
}

func validQuote(s string) bool {
	return s == QuoteIDR || s == QuoteUSDT
}

// ParseFor memilih parser sesuai pasar aktif. Simbol bersufiks bursa
// (BBCA.JK, BBCA:JKT) selalu dianggap saham IDX, jadi bisa dipakai tanpa
// mengubah config. Pasar US belum didukung.
func ParseFor(m Market, raw string) (Symbol, error) {
	v := strings.ToUpper(strings.TrimSpace(raw))
	v = strings.ReplaceAll(v, " ", "")
	if v == "" {
		return Symbol{}, errors.New("simbol kosong")
	}

	if code, ok := trimSuffix(v, ".JK", ":JKT", ":IDX"); ok {
		return idxSymbol(code)
	}
	if _, ok := trimSuffix(v, ".US", ":NSQ", ":NASDAQ", ":NYSE"); ok {
		return Symbol{}, fmt.Errorf("%w: pasar US belum didukung", ErrUnsupported)
	}

	switch m {
	case "", Crypto:
		return Parse(raw)
	case IDX:
		return idxSymbol(v)
	default:
		return Symbol{}, fmt.Errorf("%w: pasar %s", ErrUnsupported, m)
	}
}

// LooksIDX melaporkan apakah input memakai sufiks bursa IDX yang eksplisit
// (BBCA.JK, BBCA:JKT, BBCA:IDX). CLI memakainya untuk berpindah ke sesi saham
// tanpa mengubah config kripto pengguna.
func LooksIDX(raw string) bool {
	v := strings.ToUpper(strings.TrimSpace(raw))
	v = strings.ReplaceAll(v, " ", "")
	_, ok := trimSuffix(v, ".JK", ":JKT", ":IDX")
	return ok
}

func idxSymbol(code string) (Symbol, error) {
	if !validCode(code) {
		return Symbol{}, errors.New("kode saham tidak valid")
	}
	return Symbol{Market: IDX, Code: code, Quote: QuoteIDR, Native: code + ".JK"}, nil
}

func trimSuffix(v string, suffixes ...string) (string, bool) {
	for _, s := range suffixes {
		if strings.HasSuffix(v, s) {
			code := strings.TrimSuffix(v, s)
			if code != "" {
				return code, true
			}
		}
	}
	return "", false
}

func validCode(s string) bool {
	if len(s) < 2 || len(s) > 12 {
		return false
	}
	for _, r := range s {
		if (r < 'A' || r > 'Z') && (r < '0' || r > '9') {
			return false
		}
	}
	return true
}
