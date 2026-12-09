// Package market berisi identitas pasar dan simbol.
//
// v1 hanya menangani kripto IDR lewat Indodax. Tipe Market sudah menyiapkan
// idx/us supaya fase 2 tidak perlu membongkar model.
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

// Symbol adalah satu instrumen yang bisa dipetakan.
type Symbol struct {
	Market Market `json:"market"`
	Code   string `json:"code"`   // "BTC", "BBCA", "AAPL"
	Native string `json:"native"` // "BTCIDR", "BBCA:JKT", "AAPL"
}

// String mengembalikan label ringkas yang dipakai di tab dan laporan.
func (s Symbol) String() string {
	switch s.Market {
	case Crypto:
		quote := strings.TrimPrefix(s.Native, s.Code)
		if quote == "" {
			quote = "IDR"
		}
		return s.Code + "/" + quote
	default:
		return s.Native
	}
}

// ErrUnsupported menandai simbol yang belum didukung v1.
var ErrUnsupported = errors.New("simbol tidak didukung v1 (kripto IDR saja)")

// Parse menerima "btc", "BTCIDR", "BTC/IDR", atau "btc/idr".
// Simbol tanpa quote dianggap pasangan IDR.
func Parse(raw string) (Symbol, error) {
	v := strings.ToUpper(strings.TrimSpace(raw))
	v = strings.ReplaceAll(v, " ", "")
	if v == "" {
		return Symbol{}, errors.New("simbol kosong")
	}

	switch {
	case strings.Contains(v, "/"):
		parts := strings.SplitN(v, "/", 2)
		code, quote := parts[0], parts[1]
		if quote != "IDR" {
			return Symbol{}, ErrUnsupported
		}
		if !validCode(code) {
			return Symbol{}, errors.New("kode simbol tidak valid")
		}
		return Symbol{Market: Crypto, Code: code, Native: code + "IDR"}, nil
	case strings.HasSuffix(v, "IDR"):
		code := strings.TrimSuffix(v, "IDR")
		if !validCode(code) {
			return Symbol{}, errors.New("kode simbol tidak valid")
		}
		return Symbol{Market: Crypto, Code: code, Native: code + "IDR"}, nil
	default:
		if !validCode(v) {
			return Symbol{}, errors.New("kode simbol tidak valid")
		}
		return Symbol{Market: Crypto, Code: v, Native: v + "IDR"}, nil
	}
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
