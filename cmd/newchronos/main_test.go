package main

import (
	"reflect"
	"testing"
)

func TestNormalizeArgs(t *testing.T) {
	cases := []struct {
		in   []string
		want []string
	}{
		{[]string{"BTC", "--json"}, []string{"--json", "BTC"}},
		{[]string{"BTC", "--plain", "--no-color"}, []string{"--plain", "--no-color", "BTC"}},
		{[]string{"--theme", "light", "BTC"}, []string{"--theme", "light", "BTC"}},
		{[]string{"BTC", "--theme=light"}, []string{"--theme=light", "BTC"}},
		{[]string{"--symbol", "eth", "mini"}, []string{"--symbol", "eth", "mini"}},
		{[]string{"BTC", "--list-themes", "--mouse"}, []string{"--list-themes", "--mouse", "BTC"}},
		{[]string{"BTC", "--", "--json"}, []string{"BTC", "--json"}},
	}
	for _, c := range cases {
		if got := normalizeArgs(c.in); !reflect.DeepEqual(got, c.want) {
			t.Errorf("normalizeArgs(%v) = %v, mau %v", c.in, got, c.want)
		}
	}
}
