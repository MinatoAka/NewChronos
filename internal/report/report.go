// Package report mendefinisikan model laporan yang dipakai renderer TUI,
// mode plain, dan JSON.
//
// Tipe blok di sini masih model tampilan lokal. Saat M2–M4 masuk, adapter
// chronos-calc akan mengisi blok yang sama; bentuk JSON-nya sengaja stabil
// supaya mode --json tidak berubah-ubah.
package report

import (
	"time"

	"github.com/MinatoAka/NewChronos/internal/market"
)

// SMAValue adalah satu periode SMA. Available=false berarti data kurang.
type SMAValue struct {
	Period    int     `json:"period"`
	Value     float64 `json:"value,omitempty"`
	Available bool    `json:"available"`
}

// EMAState adalah pasangan EMA cepat/lambat plus label tren.
type EMAState struct {
	Fast      int     `json:"fast"`
	Slow      int     `json:"slow"`
	FastValue float64 `json:"fast_value"`
	SlowValue float64 `json:"slow_value"`
	Trend     string  `json:"trend"` // "Bullish" | "Bearish" | "Netral"
}

// CrossState adalah cross EMA yang masih segar.
// Nil berarti tidak ada cross (bukan error).
type CrossState struct {
	Kind      string `json:"kind"` // "golden" | "death"
	BarsAgo   int    `json:"bars_ago"`
	PriceSide string `json:"price_side"` // "atas" | "bawah"
}

// SRLevel adalah satu level support/resistance.
type SRLevel struct {
	Price       float64 `json:"price"`
	Label       string  `json:"label"` // "R2", "R1", "S1", "S2"
	DistancePct float64 `json:"distance_pct"`
	// Touches adalah jumlah swing yang tergabung di level ini. Dipakai
	// sebagai penanda kekuatan: makin sering disentuh, makin relevan.
	Touches int `json:"touches"`
}

// SRBlock adalah hasil S&R mingguan.
type SRBlock struct {
	Weeks int `json:"weeks"`
	// TolerancePct adalah jarak minimum level dari harga (%).
	TolerancePct float64 `json:"tolerance_pct"`
	// ClusterTolerancePct adalah lebar penggabungan swing berdekatan (%).
	ClusterTolerancePct float64   `json:"cluster_tolerance_pct"`
	Levels              []SRLevel `json:"levels"`
}

// ChartPoint adalah satu candle pada grafik harga.
type ChartPoint struct {
	Date  string  `json:"date"`
	Close float64 `json:"close"`
}

// ChartBlock adalah deret harga terakhir untuk grafik garis. Fast/Slow
// sejajar dengan Points dan hanya diisi kalau datanya cukup.
type ChartBlock struct {
	Days int `json:"days"`
	// EMAFast/EMASlow adalah periode overlay; 0 berarti tidak ada overlay.
	EMAFast int          `json:"ema_fast,omitempty"`
	EMASlow int          `json:"ema_slow,omitempty"`
	Points  []ChartPoint `json:"points"`
	Fast    []float64    `json:"ema_fast_series,omitempty"`
	Slow    []float64    `json:"ema_slow_series,omitempty"`
}

// SeasonRow adalah satu bulan pada seasonality.
type SeasonRow struct {
	Month   time.Month `json:"month"`
	Mean    float64    `json:"mean"`
	Median  float64    `json:"median"`
	Winrate float64    `json:"winrate"`
	N       int        `json:"n"`
}

// SeasonBlock adalah seasonality bulanan.
type SeasonBlock struct {
	Years  int         `json:"years"`
	Months int         `json:"months"` // jumlah return bulanan yang dihitung
	Rows   []SeasonRow `json:"rows"`
}

// Insight adalah rangkuman seasonality. Flag Has* menandai apakah metriknya
// bisa dihitung (mis. semua bulan rugi → tidak ada "paling cuan").
type Insight struct {
	BestMonth   time.Month `json:"best_month,omitempty"`
	BestMean    float64    `json:"best_mean,omitempty"`
	HasBest     bool       `json:"has_best"`
	WorstMonth  time.Month `json:"worst_month,omitempty"`
	WorstMean   float64    `json:"worst_mean,omitempty"`
	HasWorst    bool       `json:"has_worst"`
	SteadyMonth time.Month `json:"steady_month,omitempty"`
	SteadyWin   float64    `json:"steady_winrate,omitempty"`
	HasSteady   bool       `json:"has_steady"`
}

// Report adalah satu laporan lengkap untuk satu simbol.
// Blok yang tidak tersedia bernilai nil dan alasannya masuk Notes.
type Report struct {
	Symbol    market.Symbol `json:"symbol"`
	Source    string        `json:"source"`
	Profile   string        `json:"profile"`
	AsOf      string        `json:"as_of"`
	Close     float64       `json:"close"`
	ChangePct float64       `json:"change_pct"`
	Adjusted  bool          `json:"adjusted"`
	CacheAge  time.Duration `json:"cache_age_ns"`

	SMA    []SMAValue   `json:"sma"`
	EMA    *EMAState    `json:"ema,omitempty"`
	Cross  *CrossState  `json:"cross,omitempty"`
	Chart  *ChartBlock  `json:"chart,omitempty"`
	SR     *SRBlock     `json:"sr,omitempty"`
	Season *SeasonBlock `json:"seasonality,omitempty"`

	// Alasan blok tidak tersedia (mis. "belum aktif", "data belum cukup").
	// Renderer memakai default kalau kosong.
	SMAReason    string `json:"sma_reason,omitempty"`
	EMAReason    string `json:"ema_reason,omitempty"`
	CrossReason  string `json:"cross_reason,omitempty"`
	ChartReason  string `json:"chart_reason,omitempty"`
	SRReason     string `json:"sr_reason,omitempty"`
	SeasonReason string `json:"season_reason,omitempty"`

	Insight Insight  `json:"insight"`
	Notes   []string `json:"notes"`
}
