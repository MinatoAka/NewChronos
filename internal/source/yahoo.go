package source

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	chronoscalc "github.com/MinatoAka/chronos-calc/v2"
	"github.com/MinatoAka/myhttp/browser"

	"github.com/MinatoAka/NewChronos/internal/market"
)

// DefaultYahooURL adalah endpoint chart publik Yahoo Finance. Dipakai untuk
// saham IDX (.JK), saham US, dan ticker Yahoo universal lain: tanpa API key
// dan menyediakan adjclose.
const DefaultYahooURL = "https://query1.finance.yahoo.com/v8/finance/chart"

// alternateYahooURL dicoba kalau host pertama menolak (429/5xx).
const alternateYahooURL = "https://query2.finance.yahoo.com/v8/finance/chart"

// Yahoo mengambil candle harian saham IDX/US dari Yahoo Finance.
type Yahoo struct {
	Browser *browser.Browser
	BaseURL string

	// names menyimpan nama resmi yang sudah terlihat di meta respons
	// chart, supaya Name() tidak perlu request tambahan: meta chart
	// selalu memuat longName pada fetch candle yang sama.
	mu    sync.Mutex
	names map[string]string
}

func (s *Yahoo) rememberName(native, name string) {
	if name == "" {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.names == nil {
		s.names = make(map[string]string)
	}
	s.names[native] = name
}

func (s *Yahoo) cachedName(native string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.names[native]
}

// NewYahoo membuat adapter dengan timeout tertentu. Request lewat
// mode browser myhttp: profile ChromeDesktop + session cookie,
// dengan retry dari transport myhttp di bawahnya (lihat client.go).
func NewYahoo(timeout time.Duration) *Yahoo {
	return &Yahoo{Browser: newYahooBrowser(timeout)}
}

func (s *Yahoo) ID() string { return "yahoo" }

// Adjusted true karena Close diambil dari adjclose (split + dividen).
func (s *Yahoo) Adjusted() bool { return true }

type yahooResponse struct {
	Chart struct {
		Result []struct {
			Meta struct {
				Symbol    string `json:"symbol"`
				LongName  string `json:"longName"`
				ShortName string `json:"shortName"`
				Gmtoffset int64  `json:"gmtoffset"`
			} `json:"meta"`
			Timestamp  []int64 `json:"timestamp"`
			Indicators struct {
				Quote []struct {
					Open   []*float64 `json:"open"`
					High   []*float64 `json:"high"`
					Low    []*float64 `json:"low"`
					Close  []*float64 `json:"close"`
					Volume []*float64 `json:"volume"`
				} `json:"quote"`
				Adjclose []struct {
					Adjclose []*float64 `json:"adjclose"`
				} `json:"adjclose"`
			} `json:"indicators"`
		} `json:"result"`
		Error *struct {
			Code        string `json:"code"`
			Description string `json:"description"`
		} `json:"error"`
	} `json:"chart"`
}

// Candles mengambil candle harian dari Yahoo secara universal: Native
// dikirim apa adanya (BBCA.JK, AAPL, ^GSPC, 0700.HK, EURUSD=X), tanpa
// membatasi pasar. Routing sumber diatur loader; adapter ini tidak
// menyaring market. OHLC diskalakan dengan rasio adjclose/close supaya
// split tidak memutus grafik dan S&R.
func (s *Yahoo) Candles(ctx context.Context, req Request) ([]chronoscalc.Candle, error) {
	if !req.To.After(req.From) {
		return nil, errors.New("yahoo: rentang tanggal tidak valid")
	}

	var lastErr error
	for _, base := range s.endpoints() {
		rows, err := s.fetch(ctx, base, req)
		if err == nil {
			return rows, nil
		}
		lastErr = err
		if errors.Is(err, ErrNoData) {
			return nil, err
		}
	}
	return nil, lastErr
}

func (s *Yahoo) endpoints() []string {
	if s.BaseURL != "" {
		return []string{s.BaseURL}
	}
	return []string{DefaultYahooURL, alternateYahooURL}
}

// yahooQuoteResponse adalah bentuk respons endpoint quote Yahoo yang
// hanya dipakai untuk mengambil nama resmi satu simbol.
type yahooQuoteResponse struct {
	QuoteResponse struct {
		Result []struct {
			Symbol    string `json:"symbol"`
			LongName  string `json:"longName"`
			ShortName string `json:"shortName"`
		} `json:"result"`
		Error *struct {
			Code        string `json:"code"`
			Description string `json:"description"`
		} `json:"error"`
	} `json:"quoteResponse"`
}

// Name mengambil nama resmi satu simbol dari Yahoo (longName, fallback
// shortName). Ini jalur oportunistik: pertama endpoint quote, lalu
// meta chart sebagai cadangan. Semua host dicoba bergantian seperti
// Candles; kegagalan total mengembalikan error dan pemanggil cukup
// mengabaikannya — laporan tetap bisa dibuat tanpa nama resmi.
func (s *Yahoo) Name(ctx context.Context, sym market.Symbol) (string, error) {
	// Nama dari meta fetch chart sebelumnya (jalur normal loader:
	// Candles dulu, baru Name) — tanpa request tambahan apa pun.
	if name := s.cachedName(sym.Native); name != "" {
		return name, nil
	}
	var lastErr error
	for _, base := range s.endpoints() {
		name, err := s.fetchQuoteName(ctx, base, sym)
		if err == nil && name != "" {
			s.rememberName(sym.Native, name)
			return name, nil
		}
		if err != nil {
			lastErr = err
		}
	}
	for _, base := range s.endpoints() {
		name, err := s.fetchChartMetaName(ctx, base, sym)
		if err == nil && name != "" {
			s.rememberName(sym.Native, name)
			return name, nil
		}
		if err != nil {
			lastErr = err
		}
	}
	if lastErr != nil {
		return "", fmt.Errorf("yahoo: nama %s: %w", sym.Native, lastErr)
	}
	return "", fmt.Errorf("yahoo: nama %s tidak ditemukan", sym.Native)
}

func (s *Yahoo) fetchQuoteName(ctx context.Context, base string, sym market.Symbol) (string, error) {
	q := url.Values{}
	q.Set("symbols", sym.Native)
	body, err := s.get(ctx, quoteEndpoint(base)+"?"+q.Encode())
	if err != nil {
		return "", err
	}
	var resp yahooQuoteResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return "", fmt.Errorf("yahoo: parse JSON nama: %w", err)
	}
	if e := resp.QuoteResponse.Error; e != nil {
		return "", fmt.Errorf("yahoo: nama %s: %s (%s)", sym.Native, e.Description, e.Code)
	}
	for _, r := range resp.QuoteResponse.Result {
		if r.Symbol != "" && !strings.EqualFold(r.Symbol, sym.Native) {
			continue
		}
		if name := firstNonEmpty(r.LongName, r.ShortName); name != "" {
			return name, nil
		}
	}
	return "", nil
}

func (s *Yahoo) fetchChartMetaName(ctx context.Context, base string, sym market.Symbol) (string, error) {
	now := time.Now()
	q := url.Values{}
	q.Set("interval", "1d")
	q.Set("period1", strconv.FormatInt(now.Add(-10*24*time.Hour).Unix(), 10))
	q.Set("period2", strconv.FormatInt(now.Unix(), 10))
	q.Set("includeAdjustedClose", "false")
	target := strings.TrimSuffix(base, "/") + "/" + url.PathEscape(sym.Native) + "?" + q.Encode()
	body, err := s.get(ctx, target)
	if err != nil {
		return "", err
	}
	var resp yahooResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return "", fmt.Errorf("yahoo: parse JSON nama: %w", err)
	}
	if e := resp.Chart.Error; e != nil {
		return "", fmt.Errorf("yahoo: nama %s: %s (%s)", sym.Native, e.Description, e.Code)
	}
	if len(resp.Chart.Result) == 0 {
		return "", nil
	}
	meta := resp.Chart.Result[0].Meta
	return firstNonEmpty(meta.LongName, meta.ShortName), nil
}

// quoteEndpoint menurunkan endpoint quote dari base chart. Base kustom
// (mis. server tes tanpa path /v8/...) mendapat path quote di bawahnya.
func quoteEndpoint(chartBase string) string {
	if strings.Contains(chartBase, "/v8/finance/chart") {
		return strings.Replace(chartBase, "/v8/finance/chart", "/v7/finance/quote", 1)
	}
	return strings.TrimSuffix(chartBase, "/") + "/v7/finance/quote"
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

func (s *Yahoo) fetch(ctx context.Context, base string, req Request) ([]chronoscalc.Candle, error) {
	// PathEscape diterapkan pada string URL final, bukan u.Path: menulis
	// hasil escape ke u.Path membuat u.String() meng-escape "%" lagi
	// (%5E -> %255E) sehingga simbol seperti ^GSPC tidak ditemukan Yahoo.
	q := url.Values{}
	q.Set("interval", "1d")
	q.Set("period1", strconv.FormatInt(req.From.Unix(), 10))
	q.Set("period2", strconv.FormatInt(req.To.Unix(), 10))
	q.Set("includeAdjustedClose", "true")
	target := strings.TrimSuffix(base, "/") + "/" + url.PathEscape(req.Symbol.Native) + "?" + q.Encode()

	body, err := s.get(ctx, target)
	if err != nil {
		return nil, err
	}

	var resp yahooResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("yahoo: parse JSON: %w", err)
	}
	if e := resp.Chart.Error; e != nil {
		if e.Code == "Not Found" || e.Description == "No data found, symbol may be delisted" {
			return nil, fmt.Errorf("yahoo: %w untuk %s", ErrNoData, req.Symbol.Native)
		}
		return nil, fmt.Errorf("yahoo: %s (%s)", e.Description, e.Code)
	}
	if len(resp.Chart.Result) == 0 {
		return nil, fmt.Errorf("yahoo: %w untuk %s", ErrNoData, req.Symbol.Native)
	}

	res := resp.Chart.Result[0]
	// Meta chart selalu membawa nama resmi; simpan untuk Name()
	// supaya loader tidak perlu request quote terpisah.
	if name := firstNonEmpty(res.Meta.LongName, res.Meta.ShortName); name != "" {
		s.rememberName(req.Symbol.Native, name)
	}
	if len(res.Timestamp) == 0 || len(res.Indicators.Quote) == 0 {
		return nil, fmt.Errorf("yahoo: %w untuk %s", ErrNoData, req.Symbol.Native)
	}
	quote := res.Indicators.Quote[0]
	var adj []*float64
	if len(res.Indicators.Adjclose) > 0 {
		adj = res.Indicators.Adjclose[0].Adjclose
	}

	loc := time.UTC
	if res.Meta.Gmtoffset != 0 {
		loc = time.FixedZone("bursa", int(res.Meta.Gmtoffset))
	}

	out := make([]chronoscalc.Candle, 0, len(res.Timestamp))
	for i, ts := range res.Timestamp {
		closeRaw := at(quote.Close, i)
		if closeRaw <= 0 {
			continue
		}
		factor := 1.0
		if a := at(adj, i); a > 0 {
			factor = a / closeRaw
		}
		if factor <= 0 {
			factor = 1
		}
		open := at(quote.Open, i)
		high := at(quote.High, i)
		low := at(quote.Low, i)
		if open <= 0 {
			open = closeRaw
		}
		if high <= 0 {
			high = closeRaw
		}
		if low <= 0 {
			low = closeRaw
		}
		date := time.Unix(ts, 0).In(loc).Format(chronoscalc.DateLayout)
		out = append(out, chronoscalc.Candle{
			Date:   date,
			Pair:   req.Symbol.Native,
			Open:   open * factor,
			High:   high * factor,
			Low:    low * factor,
			Close:  closeRaw * factor,
			Volume: at(quote.Volume, i),
		})
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("yahoo: %w untuk %s", ErrNoData, req.Symbol.Native)
	}

	sort.SliceStable(out, func(i, j int) bool { return out[i].Date < out[j].Date })
	dedup := out[:0]
	for i, c := range out {
		if i > 0 && c.Date == out[i-1].Date {
			dedup[len(dedup)-1] = c
			continue
		}
		dedup = append(dedup, c)
	}
	return dedup, nil
}

// get mengambil satu URL lewat mode browser myhttp. Retry untuk
// error jaringan, HTTP 429, dan 5xx sepenuhnya di transport myhttp
// di bawah Browser (lihat client.go); fungsi ini hanya memetakan
// respons akhir ke body atau error.
func (s *Yahoo) get(ctx context.Context, target string) ([]byte, error) {
	doc, err := yahooBrowserFor(s.Browser).Get(ctx, target)
	if err != nil {
		return nil, fmt.Errorf("yahoo: %w", err)
	}
	body := []byte(doc.HTML)
	if doc.Status == http.StatusNotFound && len(bytes.TrimSpace(body)) > 0 && bytes.TrimSpace(body)[0] == '{' {
		// Yahoo membalas JSON error untuk ticker yang tidak ada; biarkan
		// parser memetakannya ke ErrNoData.
		return body, nil
	}
	if doc.Status != http.StatusOK {
		return nil, fmt.Errorf("yahoo: HTTP %d: %s", doc.Status, snippet(body))
	}
	if len(bytes.TrimSpace(body)) == 0 {
		return nil, errors.New("yahoo: respons kosong")
	}
	return body, nil
}

// at mengembalikan nilai ke-i, atau 0 kalau indeks di luar jangkauan/null.
func at(v []*float64, i int) float64 {
	if i < 0 || i >= len(v) || v[i] == nil {
		return 0
	}
	return *v[i]
}
