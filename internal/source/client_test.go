package source

import (
	"strings"
	"testing"

	"github.com/MinatoAka/myhttp/browser"
)

func TestBrowserUAForPlatform(t *testing.T) {
	cases := map[string]struct {
		wantSub   string
		wantExact string
		notSub    string
	}{
		"android": {wantSub: "Android"},
		"ios":     {wantSub: "iPhone", wantExact: browser.SafariIOS.UserAgent},
		"windows": {wantSub: "Windows NT 10.0"},
		"darwin":  {wantSub: "Macintosh; Intel Mac OS X", notSub: "Windows NT"},
		"linux":   {wantSub: "X11; Linux x86_64", notSub: "Windows NT"},
	}
	for goos, tc := range cases {
		ua := browserUAFor(goos)
		if tc.wantSub != "" && !strings.Contains(ua, tc.wantSub) {
			t.Errorf("%s: UA %q tidak memuat %q", goos, ua, tc.wantSub)
		}
		if tc.wantExact != "" && ua != tc.wantExact {
			t.Errorf("%s: UA = %q, mau %q", goos, ua, tc.wantExact)
		}
		if tc.notSub != "" && strings.Contains(ua, tc.notSub) {
			t.Errorf("%s: UA %q masih memuat %q", goos, ua, tc.notSub)
		}
		// Versi Chrome harus ternormalisasi ke build stabil platformnya,
		// bukan preset .0.0.0; Safari iOS tidak punya token Chrome.
		if goos != "ios" {
			if want := "Chrome/" + chromeVersionFor(goos); !strings.Contains(ua, want) {
				t.Errorf("%s: UA %q tidak memuat %q", goos, ua, want)
			}
			if strings.Contains(ua, ".0.0.0") {
				t.Errorf("%s: UA %q masih memakai versi placeholder", goos, ua)
			}
		}
	}
}

func TestYahooProfileForPlatform(t *testing.T) {
	cases := map[string]string{ // goos -> Sec-CH-UA-Platform; "" = tidak wajib ada
		"android": `"Android"`,
		"ios":     "",
		"windows": `"Windows"`,
		"darwin":  `"macOS"`,
		"linux":   `"Linux"`,
	}
	for goos, wantPlatform := range cases {
		p := yahooProfileFor(goos)
		if p.UserAgent != browserUAFor(goos) {
			t.Errorf("%s: UA profile = %q, mau %q", goos, p.UserAgent, browserUAFor(goos))
		}
		if got := p.Headers.Get("Sec-CH-UA-Platform"); got != wantPlatform {
			t.Errorf("%s: Sec-CH-UA-Platform = %q, mau %q", goos, got, wantPlatform)
		}
		if got := p.Headers.Get("Accept"); got != "application/json" {
			t.Errorf("%s: Accept = %q", goos, got)
		}
		// Mayor di Client Hints harus sama dengan versi di UA.
		if goos != "ios" && !strings.Contains(p.Headers.Get("Sec-CH-UA"), `v="`+chromeMajor+`"`) {
			t.Errorf("%s: Sec-CH-UA = %q, mau memuat v=%q", goos, p.Headers.Get("Sec-CH-UA"), chromeMajor)
		}
	}
}
