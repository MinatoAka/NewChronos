package source

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/MinatoAka/NewChronos/internal/market"
)

func btc(t *testing.T) market.Symbol {
	t.Helper()
	sym, err := market.Parse("BTC")
	if err != nil {
		t.Fatal(err)
	}
	return sym
}

func TestIndodaxCandles(t *testing.T) {
	var gotQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.RawQuery
		if ua := r.Header.Get("User-Agent"); ua != currentBrowserUA() {
			t.Errorf("User-Agent = %q", ua)
		}
		w.Header().Set("Content-Type", "application/json")
		// Sengaja tidak urut + satu tanggal duplikat (yang terakhir menang).
		w.Write([]byte(`[
			{"Time":1796083200,"Open":2,"High":3,"Low":1,"Close":2.5,"Volume":"10.5"},
			{"Time":1795910400,"Open":1,"High":2,"Low":0.5,"Close":1.5,"Volume":"4"},
			{"Time":1796083200,"Open":2,"High":4,"Low":1,"Close":3.5,"Volume":"11"}
		]`))
	}))
	defer srv.Close()

	s := &Indodax{Client: newSourceClient(0), BaseURL: srv.URL}
	rows, err := s.Candles(context.Background(), Request{
		Symbol: btc(t),
		From:   time.Unix(1795910400, 0),
		To:     time.Unix(1796169600, 0),
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 {
		t.Fatalf("baris = %d, mau 2 (dedup)", len(rows))
	}
	if rows[0].Date != "2026-11-29" || rows[1].Date != "2026-12-01" {
		t.Errorf("tanggal = %s, %s", rows[0].Date, rows[1].Date)
	}
	if rows[1].Close != 3.5 || rows[1].Volume != 11 {
		t.Errorf("duplikat harus menang terakhir: %+v", rows[1])
	}
	if !strings.Contains(gotQuery, "tf=1D") || !strings.Contains(gotQuery, "symbol=BTCIDR") {
		t.Errorf("query = %q", gotQuery)
	}
	if !strings.Contains(gotQuery, "from=1795910400") {
		t.Errorf("from harus dalam detik: %q", gotQuery)
	}
}

func TestIndodaxErrors(t *testing.T) {
	cases := map[string]struct {
		status  int
		body    string
		wantSub string
	}{
		"http":   {http.StatusBadGateway, "gateway down", "HTTP 502"},
		"teks":   {http.StatusOK, "OK", "tak dikenal"},
		"html":   {http.StatusOK, "<html>blocked</html>", "tak dikenal"},
		"kosong": {http.StatusOK, "[]", "tidak ada data"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tc.status)
				w.Write([]byte(tc.body))
			}))
			defer srv.Close()
			s := &Indodax{Client: newSourceClient(0), BaseURL: srv.URL}
			_, err := s.Candles(context.Background(), Request{
				Symbol: btc(t),
				From:   time.Unix(1795910400, 0),
				To:     time.Unix(1796169600, 0),
			})
			if err == nil || !strings.Contains(err.Error(), tc.wantSub) {
				t.Fatalf("error = %v, mau memuat %q", err, tc.wantSub)
			}
		})
	}
}

func TestIndodaxRejectsNonCrypto(t *testing.T) {
	s := NewIndodax(time.Second)
	sym := market.Symbol{Market: market.IDX, Code: "BBCA", Native: "BBCA"}
	_, err := s.Candles(context.Background(), Request{Symbol: sym, From: time.Now(), To: time.Now().Add(time.Hour)})
	if err == nil {
		t.Fatal("saham harus ditolak di M1")
	}
}
