package source

import (
	"time"

	"github.com/MinatoAka/myhttp"
)

// browserUA adalah User-Agent normal ala browser. Dipakai apa adanya
// oleh transport myhttp supaya request terlihat seperti trafik web
// biasa, bukan UA khusus aplikasi.
const browserUA = "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/126.0.0.0 Safari/537.36"

// newSourceClient membuat HTTP client bersama untuk adapter sumber
// berbasis transport myhttp (github.com/MinatoAka/myhttp). Retry
// (error jaringan, HTTP 429, dan 5xx) ditangani transport myhttp
// saja; adapter tidak retry sendiri. Yahoo punya fallback host
// query1 -> query2 di atasnya yang tetap dipertahankan.
//
// Cadangan bila endpoint Yahoo mulai menolak UA normal: mode
// browser dari myhttp (github.com/MinatoAka/myhttp/browser) bisa
// dipakai khusus untuk Yahoo tanpa mengubah adapter Indodax.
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
