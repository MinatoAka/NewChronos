// Package market berisi identitas pasar dan simbol.
//
// v1 menangani kripto lewat Indodax, dengan quote IDR dan USDT. Tipe Market
// sudah menyiapkan idx/us supaya fase 2 tidak perlu membongkar model.
package market

import (
	"errors"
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
	Quote  string `json:"quote"`  // "IDR", "USDT"; kosong untuk saham fase 2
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
	default:
		return s.Native
	}
}

// ErrUnsupported menandai simbol yang belum didukung.
var ErrUnsupported = errors.New("simbol tidak didukung (kripto IDR/USDT saja)")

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
