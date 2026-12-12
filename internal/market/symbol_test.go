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
