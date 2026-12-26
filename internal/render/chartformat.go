// Package render mengubah Report menjadi teks murni (atau berwarna) yang
// dipakai bersama oleh TUI, mode --plain, dan pratinjau.
package render

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/MinatoAka/NewChronos/internal/market"
)

func chartDate(raw string) (string, bool) {
	t, err := time.Parse("2006-01-02", raw)
	if err != nil {
		return raw, false
	}
	return fmt.Sprintf("%d %s %d", t.Day(), Month(int(t.Month())), t.Year()), true
}
func chartShortDate(raw string) string {
	t, err := time.Parse("2006-01-02", raw)
	if err != nil {
		if len(raw) > 5 {
			return raw[:5]
		}
		return raw
	}
	return fmt.Sprintf("%02d/%02d", t.Day(), int(t.Month()))
}
func compactMoney(v float64) string { return compactMoneyQuote(v, market.QuoteIDR) }

// compactLabel memilih format sumbu grafik sesuai pasar. Saham IDX memakai
// ribuan biasa ("5.900") karena "rb" terasa aneh untuk harga saham; kripto
// tetap rb/jt/M dan USDT memakai K/M.
func compactLabel(v float64, sym market.Symbol) string {
	if sym.Market == market.US {
		return MoneyQuote(v, sym.Quote)
	}
	if sym.Market == market.IDX {
		abs := math.Abs(v)
		if abs >= 1e6 {
			return trimFrac(v/1e6, 2) + " jt"
		}
		return groupThousands(strconv.FormatFloat(v, 'f', 0, 64))
	}
	return compactMoneyQuote(v, sym.Quote)
}

// compactMoneyQuote memadatkan label sumbu grafik. IDR memakai satuan
// rb/jt/M; USDT memakai K/M (tanpa "rb"/"jt") dan angka kecil tetap
// desimal adaptif supaya koin murah tidak jadi "0,00".
func compactMoneyQuote(v float64, quote string) string {
	abs := math.Abs(v)
	if quote == market.QuoteUSDT {
		switch {
		case abs >= 1e9:
			return trimFrac(v/1e9, 2) + " G"
		case abs >= 1e6:
			return trimFrac(v/1e6, 2) + " M"
		case abs >= 1e3:
			return trimFrac(v/1e3, 1) + " K"
		default:
			return MoneyQuote(v, quote)
		}
	}
	switch {
	case abs >= 1e9:
		return trimFrac(v/1e9, 2) + " M"
	case abs >= 1e6:
		return trimFrac(v/1e6, 1) + " jt"
	case abs >= 1e3:
		return trimFrac(v/1e3, 1) + " rb"
	default:
		// Nilai kecil memakai presisi adaptif MoneyQuote supaya koin
		// receh tidak menjadi "0" dari trimFrac 2 desimal.
		return MoneyQuote(v, quote)
	}
}
func trimFrac(v float64, prec int) string {
	s := fmt.Sprintf("%.*f", prec, v)
	s = strings.TrimRight(s, "0")
	s = strings.TrimRight(s, ".")
	return strings.Replace(s, ".", ",", 1)
}
