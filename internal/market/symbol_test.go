package market

import "testing"

func TestParseForms(t *testing.T) {
	cases := []struct {
		in     string
		code   string
		native string
		label  string
	}{
		{"BTC", "BTC", "BTCIDR", "BTC/IDR"},
		{"btc", "BTC", "BTCIDR", "BTC/IDR"},
		{"BTCIDR", "BTC", "BTCIDR", "BTC/IDR"},
		{"btc/idr", "BTC", "BTCIDR", "BTC/IDR"},
		{" eth ", "ETH", "ETHIDR", "ETH/IDR"},
		{"XRP/IDR", "XRP", "XRPIDR", "XRP/IDR"},
	}
	for _, c := range cases {
		sym, err := Parse(c.in)
		if err != nil {
			t.Fatalf("Parse(%q): %v", c.in, err)
		}
		if sym.Market != Crypto || sym.Code != c.code || sym.Native != c.native {
			t.Errorf("Parse(%q) = %+v", c.in, sym)
		}
		if got := sym.String(); got != c.label {
			t.Errorf("Parse(%q).String() = %q, mau %q", c.in, got, c.label)
		}
	}
}

func TestParseRejects(t *testing.T) {
	for _, in := range []string{"", "B", "BTC/USD", "BBCA:JKT", "BTC$IDR", "toolongsymbol"} {
		if _, err := Parse(in); err == nil {
			t.Errorf("Parse(%q) seharusnya error", in)
		}
	}
}
