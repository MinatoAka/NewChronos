package market

import "testing"

func TestParseForms(t *testing.T) {
	cases := []struct {
		in     string
		code   string
		quote  string
		native string
		label  string
	}{
		{"BTC", "BTC", "IDR", "BTCIDR", "BTC/IDR"},
		{"btc", "BTC", "IDR", "BTCIDR", "BTC/IDR"},
		{"BTCIDR", "BTC", "IDR", "BTCIDR", "BTC/IDR"},
		{"btc/idr", "BTC", "IDR", "BTCIDR", "BTC/IDR"},
		{" eth ", "ETH", "IDR", "ETHIDR", "ETH/IDR"},
		{"XRP/IDR", "XRP", "IDR", "XRPIDR", "XRP/IDR"},
		{"btc/usdt", "BTC", "USDT", "BTCUSDT", "BTC/USDT"},
		{"BTCUSDT", "BTC", "USDT", "BTCUSDT", "BTC/USDT"},
		{" eth/usdt ", "ETH", "USDT", "ETHUSDT", "ETH/USDT"},
		{"AUSD", "AUSD", "IDR", "AUSDIDR", "AUSD/IDR"},
		{"usdc/idr", "USDC", "IDR", "USDCIDR", "USDC/IDR"},
	}
	for _, c := range cases {
		sym, err := Parse(c.in)
		if err != nil {
			t.Fatalf("Parse(%q): %v", c.in, err)
		}
		if sym.Market != Crypto || sym.Code != c.code || sym.Quote != c.quote || sym.Native != c.native {
			t.Errorf("Parse(%q) = %+v", c.in, sym)
		}
		if got := sym.String(); got != c.label {
			t.Errorf("Parse(%q).String() = %q, mau %q", c.in, got, c.label)
		}
	}
}

// TestDisplayName memastikan judul panjang laporan memakai nama resmi
// bila ada, sementara String() (tab/header/config) tetap kode/pair.
func TestDisplayName(t *testing.T) {
	bbca, err := ParseFor(IDX, "BBCA.JK")
	if err != nil {
		t.Fatal(err)
	}
	if got := bbca.DisplayName(); got != "BBCA" {
		t.Errorf("tanpa nama resmi DisplayName = %q, mau BBCA", got)
	}
	bbca.Name = "Bank Central Asia Tbk."
	if got, want := bbca.DisplayName(), "Bank Central Asia Tbk. (BBCA)"; got != want {
		t.Errorf("DisplayName = %q, mau %q", got, want)
	}
	if got := bbca.String(); got != "BBCA" {
		t.Errorf("String() harus tetap kode: %q", got)
	}
	if got := bbca.Canonical(); got != "BBCA.JK" {
		t.Errorf("Canonical() tidak boleh ikut nama: %q", got)
	}

	// Nama yang sudah memuat kode dalam kurung tidak didobel.
	gspc, err := ParseFor(US, "^GSPC")
	if err != nil {
		t.Fatal(err)
	}
	gspc.Name = "S&P 500 (^GSPC)"
	if got := gspc.DisplayName(); got != "S&P 500 (^GSPC)" {
		t.Errorf("DisplayName indeks = %q", got)
	}

	// Kripto selalu pasangan, nama diabaikan.
	btc, err := Parse("BTC/IDR")
	if err != nil {
		t.Fatal(err)
	}
	btc.Name = "Bitcoin"
	if got := btc.DisplayName(); got != "BTC/IDR" {
		t.Errorf("DisplayName kripto = %q, mau BTC/IDR", got)
	}
}

func TestParseForIdx(t *testing.T) {
	cases := []struct {
		in     string
		code   string
		native string
		label  string
	}{
		{"BBCA", "BBCA", "BBCA.JK", "BBCA"},
		{"bbca", "BBCA", "BBCA.JK", "BBCA"},
		{"BBCA.JK", "BBCA", "BBCA.JK", "BBCA"},
		{"bbca.jk", "BBCA", "BBCA.JK", "BBCA"},
		{"TLKM:JKT", "TLKM", "TLKM.JK", "TLKM"},
		{"bbri:idx", "BBRI", "BBRI.JK", "BBRI"},
	}
	for _, c := range cases {
		sym, err := ParseFor(IDX, c.in)
		if err != nil {
			t.Fatalf("ParseFor(IDX, %q): %v", c.in, err)
		}
		if sym.Market != IDX || sym.Code != c.code || sym.Native != c.native || sym.Quote != QuoteIDR {
			t.Errorf("ParseFor(IDX, %q) = %+v", c.in, sym)
		}
		if got := sym.String(); got != c.label {
			t.Errorf("ParseFor(IDX, %q).String() = %q, mau %q", c.in, got, c.label)
		}
		if got := sym.Canonical(); got != c.native {
			t.Errorf("Canonical(%q) = %q, mau %q", c.in, got, c.native)
		}
	}

	if _, err := ParseFor(IDX, "BBCA/IDR"); err == nil {
		t.Error("simbol kripto tidak boleh diterima di pasar IDX")
	}
	if _, err := ParseFor(IDX, ""); err == nil {
		t.Error("simbol kosong harus error")
	}
	// Sufiks bursa tetap dikenali walau pasar global kripto.
	if sym, err := ParseFor(Crypto, "BBCA.JK"); err != nil || sym.Market != IDX {
		t.Errorf("sufiks .JK harus jadi IDX, dapat %+v err=%v", sym, err)
	}
}

func TestParseForUSYahooUniversal(t *testing.T) {
	cases := []struct{ in, native string }{
		{"AAPL", "AAPL"},
		{"aapl.us", "AAPL"},
		{"$MSFT", "MSFT"},
		{"NVDA:NASDAQ", "NVDA"},
		{"BRK.B", "BRK-B"},
		{"BRK-B", "BRK-B"},
		{"^GSPC", "^GSPC"},
		{"^DJI", "^DJI"},
		{"^IXIC", "^IXIC"},
		{"%5EDJI", "^DJI"},
		{"%5eixic", "^IXIC"},
		{"%5EGSPC", "^GSPC"},
		{"0700.HK", "0700.HK"},
		{"EURUSD=X", "EURUSD=X"},
	}
	for _, c := range cases {
		sym, err := ParseFor(US, c.in)
		if err != nil {
			t.Fatalf("ParseFor(US, %q): %v", c.in, err)
		}
		if sym.Market != US || sym.Native != c.native || sym.Quote != "USD" {
			t.Errorf("ParseFor(US, %q) = %+v, mau native %q", c.in, sym, c.native)
		}
		if got := sym.Canonical(); got != c.native {
			t.Errorf("Canonical(%q) = %q, mau %q", c.in, got, c.native)
		}
	}
	// Bentuk US eksplisit dikenali dari pasar mana pun.
	for _, in := range []string{"AAPL.US", "$AAPL", "MSFT:NASDAQ", "^GSPC", "^IXIC", "%5EDJI", "%5EGSPC", "0700.HK", "EURUSD=X", "BRK.B"} {
		sym, err := ParseFor(Crypto, in)
		if err != nil || sym.Market != US {
			t.Errorf("ParseFor(Crypto, %q) = %+v err=%v, mau US", in, sym, err)
		}
		if !LooksUS(in) {
			t.Errorf("LooksUS(%q) = false", in)
		}
	}
	if LooksUS("AAPL") || LooksBare("$AAPL") || LooksBare("AAPL.US") {
		t.Error("ticker polos tidak boleh terdeteksi US eksplisit")
	}
	if got := DefaultSymbols(US); len(got) != 3 || got[0] != "AAPL" {
		t.Errorf("DefaultSymbols(US) = %v", got)
	}
	// Lawan dari US untuk ticker polos yang gagal adalah saham IDX se kode.
	usSym, _ := ParseFor(US, "BBCA")
	if alt, ok := Opposite(usSym); !ok || alt.Market != IDX || alt.Native != "BBCA.JK" {
		t.Errorf("Opposite(BBCA US) = %+v ok=%v", alt, ok)
	}
}

func TestParseMarketAndDefaults(t *testing.T) {
	for in, want := range map[string]Market{
		"":       Crypto,
		"crypto": Crypto,
		"KRIPTO": Crypto,
		"idx":    IDX,
		"saham":  IDX,
		" IDX ":  IDX,
	} {
		got, err := ParseMarket(in)
		if err != nil || got != want {
			t.Errorf("ParseMarket(%q) = %q, %v; mau %q", in, got, err, want)
		}
	}
	if _, err := ParseMarket("forex"); err == nil {
		t.Error("pasar tak dikenal harus error")
	}
	if got := DefaultSymbols(IDX); len(got) != 3 || got[0] != "BBCA.JK" {
		t.Errorf("DefaultSymbols(IDX) = %v", got)
	}
	if got := DefaultSymbols(Crypto); len(got) != 3 || got[0] != "BTC/IDR" {
		t.Errorf("DefaultSymbols(Crypto) = %v", got)
	}
	for _, in := range []string{"BBCA.JK", "bbca.jk", "TLKM:JKT", "BBRI:IDX"} {
		if !LooksIDX(in) {
			t.Errorf("LooksIDX(%q) = false, mau true", in)
		}
	}
	for _, in := range []string{"BBCA", "BTC/IDR", "BTCUSDT", ".JK"} {
		if LooksIDX(in) {
			t.Errorf("LooksIDX(%q) = true, mau false", in)
		}
	}
}

func TestLooksBareAndOpposite(t *testing.T) {
	for _, in := range []string{"BBCA", "bbca", "BTC", "TLKM"} {
		if !LooksBare(in) {
			t.Errorf("LooksBare(%q) = false, mau true", in)
		}
	}
	for _, in := range []string{"", "BBCA.JK", "TLKM:JKT", "BTC/IDR", "eth/usdt", "BTCUSDT", "SOLIDR"} {
		if LooksBare(in) {
			t.Errorf("LooksBare(%q) = true, mau false", in)
		}
	}

	cryptoSym, err := Parse("BBCA")
	if err != nil {
		t.Fatal(err)
	}
	alt, ok := Opposite(cryptoSym)
	if !ok || alt.Market != IDX || alt.Native != "BBCA.JK" {
		t.Errorf("Opposite(BBCA/IDR) = %+v ok=%v", alt, ok)
	}
	back, ok := Opposite(alt)
	if !ok || back.Market != Crypto || back.Native != "BBCAIDR" {
		t.Errorf("Opposite(BBCA.JK) = %+v ok=%v", back, ok)
	}
}

func TestParseRejects(t *testing.T) {
	for _, in := range []string{
		"", "B", "USD", "USDC", "BTC/USD", "BTC/USDC",
		"BBCA:JKT", "BTC$IDR", "toolongsymbol",
	} {
		if _, err := Parse(in); err == nil {
			t.Errorf("Parse(%q) seharusnya error", in)
		}
	}
}
