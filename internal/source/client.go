package source

import (
	"time"

	"github.com/MinatoAka/myhttp"
	"github.com/MinatoAka/myhttp/browser"
)

// browserUA adalah User-Agent normal ala browser. Dipakai apa adanya
// oleh transport myhttp supaya request terlihat seperti trafik web
// biasa, bukan UA khusus aplikasi.
const browserUA = "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/126.0.0.0 Safari/537.36"

// newSourceClient membuat HTTP client bersama untuk adapter sumber
// berbasis transport myhttp (github.com/MinatoAka/myhttp). Retry
// (error jaringan, HTTP 429, dan 5xx) ditangani transport myhttp
// saja; adapter tidak retry sendiri. Yahoo punya client khusus
// mode browser di newYahooBrowser plus fallback host
// query1 -> query2 di atasnya yang dipertahankan.
func newSourceClient(timeout time.Duration) *myhttp.Client {
	if timeout <= 0 {
		timeout = 20 * time.Second
	}
	return myhttp.New(
		myhttp.WithTimeout(timeout),
		myhttp.WithRetry(3, 500*time.Millisecond),
		myhttp.WithUserAgent(browserUA),
	)
}

// defaultSourceClient dipakai adapter yang Client-nya nil (zero value).
var defaultSourceClient = newSourceClient(0)

// httpClientFor mengembalikan client terpasang atau client default.
func httpClientFor(c *myhttp.Client) *myhttp.Client {
	if c != nil {
		return c
	}
	return defaultSourceClient
}

// newYahooBrowser membuat mode browser myhttp khusus Yahoo:
// profile ChromeDesktop (UA + Client Hints konsisten) dan satu
// session yang cookie-nya persisten antar-request lewat jar di
// client myhttp di bawahnya. Retry tetap dari transport myhttp;
// Accept profile ditimpa ke application/json karena endpoint
// chart memang membalas JSON, bukan HTML.
func newYahooBrowser(timeout time.Duration) *browser.Browser {
	if timeout <= 0 {
		timeout = 20 * time.Second
	}
	sess := browser.NewSession()
	profile := browser.ChromeDesktop
	profile.Headers = profile.Headers.Clone()
	profile.Headers.Set("Accept", "application/json")
	return browser.New(
		browser.WithProfile(profile),
		browser.WithSession(sess),
		browser.WithClient(myhttp.New(
			myhttp.WithTimeout(timeout),
			myhttp.WithRetry(3, 500*time.Millisecond),
			myhttp.WithCookieJar(sess.Jar()),
		)),
		browser.WithMaxBody(32<<20),
	)
}

// defaultYahooBrowser dipakai adapter Yahoo yang Browser-nya nil
// (zero value).
var defaultYahooBrowser = newYahooBrowser(0)

// yahooBrowserFor mengembalikan browser terpasang atau browser default.
func yahooBrowserFor(b *browser.Browser) *browser.Browser {
	if b != nil {
		return b
	}
	return defaultYahooBrowser
}
