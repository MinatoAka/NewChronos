package source

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"

	chronoscalc "github.com/MinatoAka/chronos-calc/v2"

	"github.com/MinatoAka/NewChronos/internal/version"
)

// DefaultYahooURL adalah endpoint chart publik Yahoo Finance. Dipakai untuk
// saham IDX (.JK), saham US, dan ticker Yahoo universal lain: tanpa API key
// dan menyediakan adjclose.
const DefaultYahooURL = "https://query1.finance.yahoo.com/v8/finance/chart"

// alternateYahooURL dicoba kalau host pertama menolak (429/5xx).
const alternateYahooURL = "https://query2.finance.yahoo.com/v8/finance/chart"

// Yahoo mengambil candle harian saham IDX/US dari Yahoo Finance.
type Yahoo struct {
	Client  *http.Client
	BaseURL string
	// Backoff opsional; nil berarti tanpa jeda (dipakai tes offline).
	Backoff func(attempt int) time.Duration
}

// NewYahoo membuat adapter dengan timeout tertentu.
func NewYahoo(timeout time.Duration) *Yahoo {
	if timeout <= 0 {
		timeout = 20 * time.Second
	}
	return &Yahoo{
		Client: &http.Client{Timeout: timeout},
		Backoff: func(attempt int) time.Duration {
			return time.Duration(attempt) * 400 * time.Millisecond
		},
	}
}

func (s *Yahoo) ID() string { return "yahoo" }

// Adjusted true karena Close diambil dari adjclose (split + dividen).
func (s *Yahoo) Adjusted() bool { return true }

type yahooResponse struct {
	Chart struct {
		Result []struct {
			Meta struct {
				Symbol    string `json:"symbol"`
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

func (s *Yahoo) get(ctx context.Context, target string) ([]byte, error) {
	client := s.Client
	if client == nil {
		client = http.DefaultClient
	}
	var lastErr error
	for attempt := 0; attempt < 2; attempt++ {
		if attempt > 0 {
			if err := sleepCtx(ctx, s.backoff(attempt)); err != nil {
				return nil, err
			}
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("User-Agent", "NewChronos/"+version.Version+" (terminal; +https://github.com/MinatoAka/NewChronos)")
		req.Header.Set("Accept", "application/json")

		resp, err := client.Do(req)
		if err != nil {
			lastErr = fmt.Errorf("yahoo: %w", err)
			continue
		}
		body, readErr := io.ReadAll(io.LimitReader(resp.Body, 32<<20))
		resp.Body.Close()
		if readErr != nil {
			lastErr = fmt.Errorf("yahoo: baca respons: %w", readErr)
			continue
		}
		if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500 {
			lastErr = fmt.Errorf("yahoo: HTTP %d: %s", resp.StatusCode, snippet(body))
			continue
		}
		if resp.StatusCode == http.StatusNotFound && len(bytes.TrimSpace(body)) > 0 && bytes.TrimSpace(body)[0] == '{' {
			// Yahoo membalas JSON error untuk ticker yang tidak ada; biarkan
			// parser memetakannya ke ErrNoData.
			return body, nil
		}
		if resp.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("yahoo: HTTP %d: %s", resp.StatusCode, snippet(body))
		}
		if len(bytes.TrimSpace(body)) == 0 {
			return nil, errors.New("yahoo: respons kosong")
		}
		return body, nil
	}
	return nil, lastErr
}

func (s *Yahoo) backoff(attempt int) time.Duration {
	if s.Backoff == nil {
		return 0
	}
	return s.Backoff(attempt)
}

func sleepCtx(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return nil
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

// at mengembalikan nilai ke-i, atau 0 kalau indeks di luar jangkauan/null.
func at(v []*float64, i int) float64 {
	if i < 0 || i >= len(v) || v[i] == nil {
		return 0
	}
	return *v[i]
}
