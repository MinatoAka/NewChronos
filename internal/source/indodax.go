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
	"time"

	chronoscalc "github.com/MinatoAka/chronos-calc/v2"

	"github.com/MinatoAka/NewChronos/internal/market"
	"github.com/MinatoAka/NewChronos/internal/version"
)

// DefaultIndodaxURL adalah endpoint chart publik Indodax. Sejak Desember 2026
// endpoint lama /tradingview/history hanya membalas "OK"; v2 memakai tf=1D.
const DefaultIndodaxURL = "https://indodax.com/tradingview/history_v2"

// ErrNoData berarti permintaan valid tetapi tidak ada candle.
var ErrNoData = errors.New("tidak ada data")

// Indodax mengambil candle harian dari chart web Indodax.
type Indodax struct {
	Client  *http.Client
	BaseURL string
}

// NewIndodax membuat adapter dengan timeout tertentu.
func NewIndodax(timeout time.Duration) *Indodax {
	if timeout <= 0 {
		timeout = 20 * time.Second
	}
	return &Indodax{
		Client:  &http.Client{Timeout: timeout},
		BaseURL: DefaultIndodaxURL,
	}
}

func (s *Indodax) ID() string { return "indodax" }

func (s *Indodax) Adjusted() bool { return false }

type indodaxRow struct {
	Time   int64       `json:"Time"`
	Open   float64     `json:"Open"`
	High   float64     `json:"High"`
	Low    float64     `json:"Low"`
	Close  float64     `json:"Close"`
	Volume json.Number `json:"Volume"`
}

// Candles mengambil candle harian. Respons v2 berupa array objek dengan Time
// dalam detik UTC; Volume bisa berupa string.
func (s *Indodax) Candles(ctx context.Context, req Request) ([]chronoscalc.Candle, error) {
	if req.Symbol.Market != market.Crypto {
		return nil, fmt.Errorf("indodax: hanya mendukung kripto, bukan %s", req.Symbol.Market)
	}
	if !req.To.After(req.From) {
		return nil, errors.New("indodax: rentang tanggal tidak valid")
	}

	u, err := url.Parse(s.baseURL())
	if err != nil {
		return nil, fmt.Errorf("indodax: url tidak valid: %w", err)
	}
	q := u.Query()
	q.Set("symbol", req.Symbol.Native)
	q.Set("tf", "1D")
	q.Set("from", strconv.FormatInt(req.From.Unix(), 10))
	q.Set("to", strconv.FormatInt(req.To.Unix(), 10))
	u.RawQuery = q.Encode()

	hreq, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, err
	}
	hreq.Header.Set("User-Agent", "NewChronos/"+version.Version+" (terminal; +https://github.com/MinatoAka/NewChronos)")
	hreq.Header.Set("Accept", "application/json")

	client := s.Client
	if client == nil {
		client = http.DefaultClient
	}
	resp, err := client.Do(hreq)
	if err != nil {
		return nil, fmt.Errorf("indodax: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 32<<20))
	if err != nil {
		return nil, fmt.Errorf("indodax: baca respons: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("indodax: HTTP %d: %s", resp.StatusCode, snippet(body))
	}
	body = bytes.TrimSpace(body)
	if len(body) == 0 || body[0] != '[' {
		return nil, fmt.Errorf("indodax: respons tak dikenal: %s", snippet(body))
	}

	var rows []indodaxRow
	if err := json.Unmarshal(body, &rows); err != nil {
		return nil, fmt.Errorf("indodax: parse JSON: %w", err)
	}
	if len(rows) == 0 {
		return nil, fmt.Errorf("indodax: %w untuk %s", ErrNoData, req.Symbol.Native)
	}

	out := make([]chronoscalc.Candle, 0, len(rows))
	for _, r := range rows {
		sec := r.Time
		if sec > 1e12 { // sebagian sumber mengirim milidetik
			sec /= 1000
		}
		date := time.Unix(sec, 0).UTC().Format(chronoscalc.DateLayout)

		vol, err := strconv.ParseFloat(r.Volume.String(), 64)
		if err != nil {
			vol = 0
		}
		if r.Close <= 0 || r.Open <= 0 || r.High <= 0 || r.Low <= 0 {
			return nil, fmt.Errorf("indodax: candle %s tidak valid (OHLC harus > 0)", date)
		}
		out = append(out, chronoscalc.Candle{
			Date:   date,
			Pair:   req.Symbol.Native,
			Open:   r.Open,
			High:   r.High,
			Low:    r.Low,
			Close:  r.Close,
			Volume: vol,
		})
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

func (s *Indodax) baseURL() string {
	if s.BaseURL != "" {
		return s.BaseURL
	}
	return DefaultIndodaxURL
}

func snippet(b []byte) string {
	s := string(bytes.TrimSpace(b))
	if len(s) > 120 {
		s = s[:120] + "…"
	}
	if s == "" {
		return "(kosong)"
	}
	return s
}
