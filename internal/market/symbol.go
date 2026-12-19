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
// tidak punya data candle, jadi sengaja ditolak. QuoteUSD adalah quote
// saham/ticker Yahoo universal (pasar US), bukan quote kripto.
const (
	QuoteIDR  = "IDR"
	QuoteUSDT = "USDT"
	QuoteUSD  = "USD"
)

// Symbol adalah satu instrumen yang bisa dipetakan.
type Symbol struct {
	Market Market `json:"market"`
	Code   string `json:"code"`   // "BTC", "BBCA", "AAPL"
	Quote  string `json:"quote"`  // mata uang harga: "IDR"/"USDT" kripto, "IDR" saham IDX, "USD" saham US
	Native string `json:"native"` // "BTCIDR", "BBCA:JKT", "AAPL"
	// Name adalah nama resmi dari sumber data (mis. longName Yahoo:
	// "Bank Central Asia Tbk.", "Apple Inc."). Kosong untuk kripto,
	// input manual, dan cache lama — tampilan lalu jatuh ke katalog/
	// kode seperti sebelumnya. Tidak pernah ikut Canonical(), jadi
	// config.json tetap hanya menyimpan ticker.
	Name string `json:"name,omitempty"`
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

// DisplayName mengembalikan judul panjang untuk di dalam laporan:
// nama resmi lebih dulu, ticker menyusul dalam tanda kurung —
// misalnya "Bank Central Asia Tbk. (BBCA)" atau "S&P 500 (^GSPC)".
// Tanpa nama resmi (atau untuk kripto) hasilnya sama dengan String().
func (s Symbol) DisplayName() string {
	if s.Market == Crypto || strings.TrimSpace(s.Name) == "" {
		return s.String()
	}
	name := strings.TrimSpace(s.Name)
	code := s.String()
	if strings.EqualFold(name, code) || strings.Contains(name, "("+code+")") {
		return name
	}
	return name + " (" + code + ")"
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
	case US:
		return []string{"AAPL", "MSFT", "NVDA"}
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

// normalizeSymbolInput menyeragamkan input simbol dari CLI/TUI. Selain
// uppercase dan membuang spasi, bentuk URL browser "%5EDJI" diterima
// sebagai "^DJI" karena tanda ^ pada indeks Yahoo (Dow, S&P 500, Nasdaq)
// selalu ter-escape menjadi %5E di URL quote Yahoo.
func normalizeSymbolInput(raw string) string {
	v := strings.ToUpper(strings.TrimSpace(raw))
	v = strings.ReplaceAll(v, " ", "")
	return strings.ReplaceAll(v, "%5E", "^")
}

// ParseFor memilih parser sesuai pasar aktif. Simbol bersufiks bursa
// (BBCA.JK, BBCA:JKT) selalu dianggap saham IDX dan bentuk Yahoo universal
// (AAPL.US, $AAPL, AAPL:NASDAQ, ^GSPC, %5EDJI, 0700.HK, EURUSD=X) selalu
// dianggap pasar US, jadi bisa dipakai tanpa mengubah config.
func ParseFor(m Market, raw string) (Symbol, error) {
	v := normalizeSymbolInput(raw)
	if v == "" {
		return Symbol{}, errors.New("simbol kosong")
	}

	if code, ok := trimSuffix(v, ".JK", ":JKT", ":IDX"); ok {
		return idxSymbol(code)
	}
	if code, ok := trimSuffix(v, ".US", ":NSQ", ":NASDAQ", ":NYSE"); ok {
		return usSymbol(code)
	}
	if strings.HasPrefix(v, "$") {
		return usSymbol(strings.TrimPrefix(v, "$"))
	}
	// Bentuk Yahoo universal yang tidak mungkin berarti kripto/IDX:
	// indeks (^GSPC), forex (=X), dan sufiks bursa asing/kelas saham
	// (0700.HK, BRK.B). Sufiks .JK sudah ditangani di atas.
	if strings.HasPrefix(v, "^") || strings.HasSuffix(v, "=X") || strings.Contains(v, ".") {
		return usSymbol(v)
	}

	switch m {
	case "", Crypto:
		return Parse(raw)
	case IDX:
		return idxSymbol(v)
	case US:
		return usSymbol(v)
	default:
		return Symbol{}, fmt.Errorf("%w: pasar %s", ErrUnsupported, m)
	}
}

// LooksIDX melaporkan apakah input memakai sufiks bursa IDX yang eksplisit
// (BBCA.JK, BBCA:JKT, BBCA:IDX). CLI memakainya untuk berpindah ke sesi saham
// tanpa mengubah config kripto pengguna. Indeks gabungan seperti IHSG
// (^JKSE) sengaja tidak termasuk di sini: semua ticker bertanda ^
// digolongkan sebagai saham gabungan universal di jalur Yahoo.
func LooksIDX(raw string) bool {
	v := normalizeSymbolInput(raw)
	_, ok := trimSuffix(v, ".JK", ":JKT", ":IDX")
	return ok
}

// LooksUS melaporkan apakah input memakai penanda Yahoo yang eksplisit
// (AAPL.US, AAPL:NASDAQ, $AAPL, ^GSPC, 0700.HK, EURUSD=X). Ticker polos
// seperti AAPL hanya US bila pasar aktifnya US, karena bentuk itu juga bisa
// berarti kode IDX/kripto.
func LooksUS(raw string) bool {
	v := normalizeSymbolInput(raw)
	if strings.HasPrefix(v, "$") || strings.HasPrefix(v, "^") || strings.HasSuffix(v, "=X") {
		return true
	}
	if _, ok := trimSuffix(v, ".US", ":NSQ", ":NASDAQ", ":NYSE"); ok {
		return true
	}
	// Sufiks titik selain .JK (0700.HK, BRK.B) hanya masuk akal di Yahoo.
	return strings.Contains(v, ".") && !LooksIDX(v)
}

// LooksBare melaporkan apakah input hanya kode polos tanpa penanda pasar
// (tanpa sufiks bursa, tanpa "/" dan tanpa sufiks quote kripto). Ticker polos
// itulah yang maknanya mengikuti pasar sesi — dan yang bisa dicoba sebagai
// pasar lawan saat sumber sesi tidak punya data.
func LooksBare(raw string) bool {
	v := normalizeSymbolInput(raw)
	if v == "" || LooksIDX(v) || LooksUS(v) || strings.Contains(v, "/") {
		return false
	}
	return !strings.HasSuffix(v, QuoteUSDT) && !strings.HasSuffix(v, QuoteIDR)
}

// Opposite mengembalikan simbol yang sama di pasar lawan: kripto menjadi
// saham IDX berkode sama, saham IDX menjadi kripto quote IDR berkode sama.
func Opposite(s Symbol) (Symbol, bool) {
	switch s.Market {
	case Crypto:
		alt, err := idxSymbol(s.Code)
		return alt, err == nil
	case IDX:
		alt, err := Parse(s.Code)
		return alt, err == nil
	case US:
		alt, err := idxSymbol(s.Code)
		return alt, err == nil
	}
	return Symbol{}, false
}

// usSymbol membuat simbol untuk profil Yahoo universal (saham US dan
// ticker Yahoo lain): Native dikirim apa adanya ke Yahoo, misalnya AAPL,
// ^GSPC, 0700.HK, atau EURUSD=X. Kelas saham BRK.B dinormalkan ke BRK-B.
func usSymbol(code string) (Symbol, error) {
	code = strings.TrimPrefix(strings.ToUpper(strings.TrimSpace(code)), "$")
	code = strings.ReplaceAll(code, "%5E", "^")
	if idx := strings.LastIndex(code, "."); idx > 0 && len(code)-idx-1 == 1 {
		code = code[:idx] + "-" + code[idx+1:]
	}
	if !validYahooCode(code) {
		return Symbol{}, errors.New("simbol Yahoo tidak valid")
	}
	return Symbol{Market: US, Code: code, Quote: QuoteUSD, Native: code}, nil
}

func validYahooCode(s string) bool {
	if len(s) < 1 || len(s) > 20 {
		return false
	}
	body := s
	if strings.HasSuffix(body, "=X") {
		body = strings.TrimSuffix(body, "=X")
	} else if strings.Contains(body, "=") {
		return false
	}
	if body == "" {
		return false
	}
	for i, r := range body {
		switch {
		case r >= 'A' && r <= 'Z', r >= '0' && r <= '9':
		case r == '^' && i == 0:
		case (r == '-' || r == '.') && i > 0 && i < len(body)-1:
		default:
			return false
		}
	}
	return true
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
