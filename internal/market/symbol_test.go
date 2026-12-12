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
