package render

import (
	"math"
	"strconv"
	"strings"

	"github.com/MinatoAka/NewChronos/internal/market"
)

// Money memformat angka uang IDR dengan pemisah ribuan Indonesia dan presisi
// adaptif: harga besar tanpa desimal, koin receh sampai 6 desimal.
func Money(v float64) string { return MoneyQuote(v, market.QuoteIDR) }

// MoneyQuote memilih presisi berdasarkan quote. Semua quote memakai
// desimal adaptif (koin/forex murah bisa <0,0001) dan membuang nol di
// belakang koma supaya tampilan tidak berisik; bedanya hanya kedalaman
// presisi: USD mempertahankan 4 desimal untuk nilai <10 (forex seperti
// EURUSD=X 1,0852 tidak boleh jadi "1,09"), IDR/USDT berhenti di 2
// desimal untuk nilai >=1.
func MoneyQuote(v float64, quote string) string {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return "n/a"
	}
	abs := math.Abs(v)
	var prec int
	switch quote {
	case market.QuoteUSDT:
		switch {
		case abs != 0 && abs < 0.0001:
			prec = 8
		case abs != 0 && abs < 0.01:
			prec = 6
		case abs != 0 && abs < 1:
			prec = 4
		default:
			prec = 2
		}
	case market.QuoteUSD:
		switch {
		case abs != 0 && abs < 0.0001:
			prec = 8
		case abs != 0 && abs < 0.01:
			prec = 6
		case abs < 10:
			prec = 4
		default:
			prec = 2
		}
	default: // IDR dan quote lain yang tidak dikenal.
		switch {
		case abs != 0 && abs < 0.0001:
			prec = 8
		case abs != 0 && abs < 0.01:
			prec = 6
		case abs != 0 && abs < 1:
			prec = 4
		case abs < 1000 && abs != 0:
			prec = 2
		}
	}
	return groupThousands(trimZeros(strconv.FormatFloat(v, 'f', prec, 64)))
}

// trimZeros membuang nol berlebih di belakang koma beserta titiknya,
// dan menormalkan "-0" (hasil pembulatan nilai negatif yang sangat
// kecil) menjadi "0".
func trimZeros(s string) string {
	if !strings.Contains(s, ".") {
		return s
	}
	s = strings.TrimRight(s, "0")
	s = strings.TrimSuffix(s, ".")
	if s == "-0" {
		return "0"
	}
	return s
}

// Pct memformat persen. Signed menambahkan "+" untuk nilai positif.
// Nilai yang membulat menjadi 0,0 selalu tampil tanpa tanda.
func Pct(v float64, signed bool) string {
	s := strconv.FormatFloat(math.Abs(v), 'f', 1, 64)
	s = strings.Replace(s, ".", ",", 1)
	if s == "0,0" {
		return "0,0%"
	}
	switch {
	case v < 0:
		return "-" + s + "%"
	case signed && v > 0:
		return "+" + s + "%"
	default:
		return s + "%"
	}
}

func groupThousands(s string) string {
	neg := strings.HasPrefix(s, "-")
	s = strings.TrimPrefix(s, "-")
	intPart, frac, hasFrac := strings.Cut(s, ".")
	var b strings.Builder
	if neg {
		b.WriteByte('-')
	}
	for i, r := range intPart {
		if i > 0 && (len(intPart)-i)%3 == 0 {
			b.WriteByte('.')
		}
		b.WriteRune(r)
	}
	if hasFrac {
		b.WriteByte(',')
		b.WriteString(frac)
	}
	return b.String()
}

// MoneyMarket membungkus Money dengan pengetahuan market (dipakai nanti saat
// presisi kripto dibedakan dari saham).
func MoneyMarket(v float64, _ market.Market) string { return Money(v) }

var monthShort = [...]string{
	"Jan", "Feb", "Mar", "Apr", "Mei", "Jun",
	"Jul", "Agu", "Sep", "Okt", "Nov", "Des",
}

// Month memakai singkatan Indonesia.
func Month(m int) string {
	if m < 1 || m > 12 {
		return "???"
	}
	return monthShort[m-1]
}
