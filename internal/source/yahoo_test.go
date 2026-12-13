package source

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/MinatoAka/NewChronos/internal/market"
)

func idx(t *testing.T, raw string) market.Symbol {
	t.Helper()
	sym, err := market.ParseFor(market.IDX, raw)
	if err != nil {
		t.Fatal(err)
	}
	return sym
}

func TestYahooCandles(t *testing.T) {
	var gotPath, gotQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath, gotQuery = r.URL.Path, r.URL.RawQuery
		ua := r.Header.Get("User-Agent")
		if ua != currentBrowserUA() {
			t.Errorf("User-Agent = %q", ua)
		}
		// Profile Chrome mengirim Client Hints; Safari iOS tidak.
		if strings.Contains(ua, "Chrome/") && r.Header.Get("Sec-CH-UA") == "" {
			t.Error("header Sec-CH-UA dari profile browser tidak terkirim")
		}
		if accept := r.Header.Get("Accept"); accept != "application/json" {
			t.Errorf("Accept = %q", accept)
		}
		w.Header().Set("Content-Type", "application/json")
		// Sengaja tidak urut; satu baris null harus dilewati.
		w.Write([]byte(`{"chart":{"result":[{
			"meta":{"symbol":"BBCA.JK","gmtoffset":25200},
			"timestamp":[1796954400,1794448800,1796000000],
			"indicators":{
				"quote":[{"open":[100,null,200],"high":[110,null,210],"low":[90,null,190],"close":[100,null,200],"volume":[1000,null,2000]}],
				"adjclose":[{"adjclose":[50,null,100]}]
			}
		}],"error":null}}`))
	}))
	defer srv.Close()

	s := &Yahoo{Browser: newYahooBrowser(0), BaseURL: srv.URL}
	rows, err := s.Candles(context.Background(), Request{
		Symbol: idx(t, "BBCA"),
		From:   time.Unix(1794448800, 0),
		To:     time.Unix(1796954400, 0),
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 {
		t.Fatalf("baris = %d, mau 2 (null dilewati)", len(rows))
	}
	if rows[0].Date != "2026-11-30" || rows[1].Date != "2026-12-11" {
		t.Errorf("tanggal = %s, %s", rows[0].Date, rows[1].Date)
	}
	// adjclose/close = 0,5: OHLC ikut diskalakan supaya split konsisten.
	if rows[1].Open != 50 || rows[1].High != 55 || rows[1].Low != 45 || rows[1].Close != 50 {
		t.Errorf("OHLC adjusted = %+v", rows[1])
	}
	if rows[1].Volume != 1000 || rows[1].Pair != "BBCA.JK" {
		t.Errorf("volume/pair = %+v", rows[1])
	}

	if gotPath != "/BBCA.JK" {
		t.Errorf("path = %q", gotPath)
	}
	for _, want := range []string{"interval=1d", "period1=1794448800", "period2=1796954400", "includeAdjustedClose=true"} {
		if !strings.Contains(gotQuery, want) {
			t.Errorf("query %q tidak memuat %q", gotQuery, want)
		}
	}
}

func TestYahooBrowserSessionCookie(t *testing.T) {
	// Cookie dari respons pertama harus ikut terkirim pada request
	// berikutnya lewat session yang sama (mode browser myhttp).
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if calls.Add(1) == 2 {
			if c := r.Header.Get("Cookie"); !strings.Contains(c, "nc_test=1") {
				t.Errorf("request kedua tanpa cookie session: %q", c)
			}
		} else {
			http.SetCookie(w, &http.Cookie{Name: "nc_test", Value: "1", Path: "/"})
		}
		w.Write([]byte(`{"chart":{"result":[{"meta":{"gmtoffset":25200},"timestamp":[1796954400],
			"indicators":{"quote":[{"open":[1],"high":[1],"low":[1],"close":[1],"volume":[1]}],"adjclose":[{"adjclose":[1]}]}}],"error":null}}`))
	}))
	defer srv.Close()

	s := &Yahoo{Browser: newYahooBrowser(0), BaseURL: srv.URL}
	for i := 0; i < 2; i++ {
		if _, err := s.Candles(context.Background(), Request{
			Symbol: idx(t, "BBCA"),
			From:   time.Unix(1796000000, 0),
			To:     time.Unix(1796954400, 0),
		}); err != nil {
			t.Fatal(err)
		}
	}
}

func TestYahooFallbackOHLC(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"chart":{"result":[{
			"meta":{"gmtoffset":25200},
			"timestamp":[1796954400],
			"indicators":{"quote":[{"open":[null],"high":[null],"low":[null],"close":[10],"volume":[null]}],"adjclose":[{"adjclose":[null]}]}
		}],"error":null}}`))
	}))
	defer srv.Close()

	s := &Yahoo{Browser: newYahooBrowser(0), BaseURL: srv.URL}
	rows, err := s.Candles(context.Background(), Request{
		Symbol: idx(t, "BBCA"),
		From:   time.Unix(1796000000, 0),
		To:     time.Unix(1796954400, 0),
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 || rows[0].Open != 10 || rows[0].High != 10 || rows[0].Low != 10 || rows[0].Close != 10 {
		t.Errorf("OHLC fallback = %+v", rows)
	}
}

func TestYahooRetries429(t *testing.T) {
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if calls.Add(1) == 1 {
			http.Error(w, "too many", http.StatusTooManyRequests)
			return
		}
		w.Write([]byte(`{"chart":{"result":[{"meta":{"gmtoffset":25200},"timestamp":[1796954400],
			"indicators":{"quote":[{"open":[1],"high":[1],"low":[1],"close":[1],"volume":[1]}],"adjclose":[{"adjclose":[1]}]}}],"error":null}}`))
	}))
	defer srv.Close()

	s := &Yahoo{Browser: newYahooBrowser(0), BaseURL: srv.URL}
	rows, err := s.Candles(context.Background(), Request{
		Symbol: idx(t, "BBCA"),
		From:   time.Unix(1796000000, 0),
		To:     time.Unix(1796954400, 0),
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 || calls.Load() != 2 {
		t.Errorf("retry 429: rows=%d calls=%d", len(rows), calls.Load())
	}
}

func TestYahooErrors(t *testing.T) {
	cases := map[string]struct {
		status   int
		body     string
		wantData bool
		wantSub  string
	}{
		"no data":  {http.StatusOK, `{"chart":{"result":null,"error":{"code":"Not Found","description":"No data found, symbol may be delisted"}}}`, true, "tidak ada data"},
		"404 json": {http.StatusNotFound, `{"chart":{"result":null,"error":{"code":"Not Found","description":"No data found, symbol may be delisted"}}}`, true, "tidak ada data"},
		"http":     {http.StatusNotFound, "nope", false, "HTTP 404"},
		"kosong":   {http.StatusOK, ``, false, "respons kosong"},
		"rusak":    {http.StatusOK, `{`, false, "parse JSON"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tc.status)
				w.Write([]byte(tc.body))
			}))
			defer srv.Close()

			s := &Yahoo{Browser: newYahooBrowser(0), BaseURL: srv.URL}
			_, err := s.Candles(context.Background(), Request{
				Symbol: idx(t, "BBCA"),
				From:   time.Unix(1796000000, 0),
				To:     time.Unix(1796954400, 0),
			})
			if err == nil {
				t.Fatal("harus error")
			}
			if tc.wantData != errors.Is(err, ErrNoData) {
				t.Errorf("ErrNoData = %v, err = %v", errors.Is(err, ErrNoData), err)
			}
			if !strings.Contains(err.Error(), tc.wantSub) {
				t.Errorf("error %q tidak memuat %q", err, tc.wantSub)
			}
		})
	}
}

func TestYahooUniversalNative(t *testing.T) {
	// Adapter tidak menyaring pasar: Native dikirim apa adanya, termasuk
	// ticker US/index dan simbol di luar IDX/US.
	var gotPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.EscapedPath()
		w.Write([]byte(`{"chart":{"result":[{"meta":{"gmtoffset":-18000},"timestamp":[1796954400],
			"indicators":{"quote":[{"open":[10],"high":[11],"low":[9],"close":[10],"volume":[100]}],"adjclose":[{"adjclose":[10]}]}}],"error":null}}`))
	}))
	defer srv.Close()

	// Bentuk URL browser "%5EDJI" harus dinormalkan parser menjadi
	// "^DJI", lalu di-escape lagi menjadi %5E di path request chart.
	dji, err := market.ParseFor(market.US, "%5EDJI")
	if err != nil {
		t.Fatalf("ParseFor %%5EDJI: %v", err)
	}

	s := &Yahoo{Browser: newYahooBrowser(0), BaseURL: srv.URL}
	for _, tc := range []struct {
		sym  market.Symbol
		path string
	}{
		{market.Symbol{Market: market.US, Code: "AAPL", Quote: "USD", Native: "AAPL"}, "/AAPL"},
		{market.Symbol{Market: market.US, Code: "^GSPC", Quote: "USD", Native: "^GSPC"}, "/%5EGSPC"},
		{dji, "/%5EDJI"},
	} {
		rows, err := s.Candles(context.Background(), Request{
			Symbol: tc.sym,
			From:   time.Unix(1796000000, 0),
			To:     time.Unix(1796954400, 0),
		})
		if err != nil {
			t.Fatalf("%s: %v", tc.sym.Native, err)
		}
		if len(rows) != 1 || gotPath != tc.path {
			t.Errorf("%s: rows=%d path=%q, mau path %q", tc.sym.Native, len(rows), gotPath, tc.path)
		}
	}
}

// TestYahooNameFromQuote memastikan nama resmi diambil dari endpoint
// quote Yahoo (longName), dengan shortName sebagai fallback.
func TestYahooNameFromQuote(t *testing.T) {
	cases := map[string]struct {
		result string
		want   string
	}{
		"longName": {
			`[{"symbol":"BBCA.JK","longName":"Bank Central Asia Tbk.","shortName":"Bank Central Asia"}]`,
			"Bank Central Asia Tbk.",
		},
		"shortName": {
			`[{"symbol":"BBCA.JK","longName":"","shortName":"Bank Central Asia"}]`,
			"Bank Central Asia",
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			var gotSymbols string
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if !strings.Contains(r.URL.Path, "/v7/finance/quote") {
					t.Errorf("path nama = %q, mau endpoint quote", r.URL.Path)
					http.NotFound(w, r)
					return
				}
				gotSymbols = r.URL.Query().Get("symbols")
				w.Write([]byte(`{"quoteResponse":{"result":` + tc.result + `,"error":null}}`))
			}))
			defer srv.Close()

			s := &Yahoo{Browser: newYahooBrowser(0), BaseURL: srv.URL}
			got, err := s.Name(context.Background(), idx(t, "BBCA.JK"))
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Errorf("Name = %q, mau %q", got, tc.want)
			}
			if gotSymbols != "BBCA.JK" {
				t.Errorf("query symbols = %q", gotSymbols)
			}
		})
	}
}

// TestYahooNameFallsBackToChartMeta: kalau endpoint quote menolak
// (mis. 401 tanpa crumb), meta chart dipakai sebagai cadangan.
func TestYahooNameFallsBackToChartMeta(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "/v7/finance/quote") {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		w.Write([]byte(`{"chart":{"result":[{"meta":{"symbol":"BBCA.JK","longName":"Bank Central Asia Tbk.","shortName":"Bank Central Asia","gmtoffset":25200},"timestamp":[],"indicators":{"quote":[],"adjclose":[]}}],"error":null}}`))
	}))
	defer srv.Close()

	s := &Yahoo{Browser: newYahooBrowser(0), BaseURL: srv.URL}
	got, err := s.Name(context.Background(), idx(t, "BBCA.JK"))
	if err != nil {
		t.Fatal(err)
	}
	if got != "Bank Central Asia Tbk." {
		t.Errorf("Name dari meta chart = %q", got)
	}
}

// TestYahooNameIgnoresOtherSymbol: hasil quote untuk ticker lain
// tidak boleh dipakai sebagai nama simbol yang diminta.
func TestYahooNameIgnoresOtherSymbol(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "/v7/finance/quote") {
			w.Write([]byte(`{"quoteResponse":{"result":[{"symbol":"BBRI.JK","longName":"Bank Rakyat Indonesia"}],"error":null}}`))
			return
		}
		w.Write([]byte(`{"chart":{"result":[{"meta":{"symbol":"BBRI.JK","gmtoffset":25200},"timestamp":[],"indicators":{"quote":[],"adjclose":[]}}],"error":null}}`))
	}))
	defer srv.Close()

	s := &Yahoo{Browser: newYahooBrowser(0), BaseURL: srv.URL}
	if _, err := s.Name(context.Background(), idx(t, "BBCA.JK")); err == nil {
		t.Fatal("nama ticker lain harus ditolak")
	}
}
