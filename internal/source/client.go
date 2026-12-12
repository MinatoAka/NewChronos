package source

import (
	"fmt"
	"net/http"
	"runtime"
	"strings"
	"time"

	"github.com/MinatoAka/myhttp"
	"github.com/MinatoAka/myhttp/browser"
)

// chromeMajor adalah versi mayor Chrome yang dipakai semua UA.
// Dinormalkan ke rilis stabil terkini (159, 8 Des 2026) per platform
// — jangan pakai 142.0.0.0 bawaan preset library yang sudah tertinggal
// dan build-nya nol semua. Perbarui angka ini bersama rilis Chrome.
const chromeMajor = "159"

// chromeVersionFor mengembalikan versi Chrome lengkap untuk platform
// tertentu sesuai build stabil resminya.
func chromeVersionFor(goos string) string {
	switch goos {
	case "android":
		return chromeMajor + ".0.8154.80"
	case "windows", "darwin":
		return chromeMajor + ".0.8154.59"
	default: // linux dan OS lain memakai build Linux.
		return chromeMajor + ".0.8154.58"
	}
}

// normalizeChromeVersion mengganti token versi setelah "Chrome/" pada
// UA dengan versi stabil untuk platform-nya. UA tanpa token Chrome
// (Safari iOS) dibiarkan apa adanya.
func normalizeChromeVersion(ua, goos string) string {
	i := strings.Index(ua, "Chrome/")
	if i < 0 {
		return ua
	}
	start := i + len("Chrome/")
	version := chromeVersionFor(goos)
	if end := strings.IndexByte(ua[start:], ' '); end >= 0 {
		return ua[:start] + version + ua[start+end:]
	}
	return ua[:start] + version
}

// browserUAFor memilih User-Agent browser mengikuti platform tempat
// aplikasi berjalan, bukan satu UA generik untuk semua OS: Android
// (Termux) memakai profil AndroidChrome, iOS memakai SafariIOS, dan
// desktop memakai Chrome ala OS-nya. Bagian platform pada UA Chrome
// desktop ditukar dari preset Windows, lalu token versinya
// dinormalkan ke build stabil terkini (normalizeChromeVersion).
func browserUAFor(goos string) string {
	switch goos {
	case "android":
		return normalizeChromeVersion(browser.AndroidChrome.UserAgent, goos)
	case "ios":
		return browser.SafariIOS.UserAgent
	case "windows":
		return normalizeChromeVersion(browser.ChromeDesktop.UserAgent, goos)
	case "darwin":
		return normalizeChromeVersion(strings.Replace(browser.ChromeDesktop.UserAgent,
			"(Windows NT 10.0; Win64; x64)", "(Macintosh; Intel Mac OS X 10_15_7)", 1), goos)
	default: // linux dan OS lain: tampil sebagai Chrome Linux.
		return normalizeChromeVersion(strings.Replace(browser.ChromeDesktop.UserAgent,
			"(Windows NT 10.0; Win64; x64)", "(X11; Linux x86_64)", 1), goos)
	}
}

// currentBrowserUA adalah User-Agent untuk platform saat ini.
func currentBrowserUA() string { return browserUAFor(runtime.GOOS) }

// yahooProfileFor memilih profile browser Yahoo mengikuti platform:
// profil Android/Safari apa adanya dari myhttp, atau ChromeDesktop
// dengan token platform dan Sec-CH-UA-Platform yang disesuaikan
// OS-nya. Accept selalu application/json karena endpoint chart
// membalas JSON, bukan HTML.
func yahooProfileFor(goos string) browser.Profile {
	var p browser.Profile
	platform := ""
	switch goos {
	case "android":
		p = browser.AndroidChrome
	case "ios":
		p = browser.SafariIOS
	case "windows":
		p = browser.ChromeDesktop
	case "darwin":
		p = browser.ChromeDesktop
		platform = `"macOS"`
	default:
		p = browser.ChromeDesktop
		platform = `"Linux"`
	}
	p.UserAgent = browserUAFor(goos)
	p.Headers = p.Headers.Clone()
	if p.Headers == nil {
		p.Headers = make(http.Header)
	}
	if platform != "" {
		p.Headers.Set("Sec-CH-UA-Platform", platform)
	}
	// Samakan versi mayor di Client Hints dengan UA yang sudah
	// dinormalkan (profile Safari iOS tidak punya header ini).
	if p.Headers.Get("Sec-CH-UA") != "" {
		p.Headers.Set("Sec-CH-UA", fmt.Sprintf(
			`"Chromium";v="%s", "Google Chrome";v="%s", "Not_A Brand";v="99"`,
			chromeMajor, chromeMajor))
	}
	p.Headers.Set("Accept", "application/json")
	return p
}

// dohEndpoint adalah provider DNS over HTTPS yang dipakai client
// sumber. Cloudflare dipilih ketimbang default Quad9 bawaan myhttp
// karena jaringan anycast-nya biasanya menjawab lebih cepat.
const dohEndpoint = "https://cloudflare-dns.com/dns-query"

// secureDNSOptions mengaktifkan DNS over HTTPS dari myhttp ke
// dohEndpoint dengan fallback ke resolver sistem bila DoH gagal
// atau diblokir jaringan. Default menyala untuk semua client
// sumber, bukan opt-in. Fallback sengaja menyala: endpoint chart
// bersifat publik tanpa kredensial, jadi aplikasi tidak boleh
// macet hanya karena ISP memblokir DoH. Host berupa IP literal
// tetap dial langsung tanpa query DoH.
var secureDNSOptions = []myhttp.Option{
	myhttp.WithDNS(dohEndpoint),
	myhttp.WithDNSFallback(true),
}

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
	return myhttp.New(append([]myhttp.Option{
		myhttp.WithTimeout(timeout),
		myhttp.WithRetry(3, 500*time.Millisecond),
		myhttp.WithUserAgent(currentBrowserUA()),
	}, secureDNSOptions...)...)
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
// profile mengikuti platform jalan (UA + Client Hints konsisten,
// lihat yahooProfileFor) dan satu session yang cookie-nya
// persisten antar-request lewat jar di client myhttp di bawahnya.
// Retry dan DoH tetap dari transport myhttp tersebut.
func newYahooBrowser(timeout time.Duration) *browser.Browser {
	if timeout <= 0 {
		timeout = 20 * time.Second
	}
	sess := browser.NewSession()
	return browser.New(
		browser.WithProfile(yahooProfileFor(runtime.GOOS)),
		browser.WithSession(sess),
		browser.WithClient(myhttp.New(append([]myhttp.Option{
			myhttp.WithTimeout(timeout),
			myhttp.WithRetry(3, 500*time.Millisecond),
			myhttp.WithCookieJar(sess.Jar()),
		}, secureDNSOptions...)...)),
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
