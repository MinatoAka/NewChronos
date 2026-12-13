// Package source mengambil candle dari penyedia data publik.
package source

import (
	"context"
	"time"

	chronoscalc "github.com/MinatoAka/chronos-calc/v2"

	"github.com/MinatoAka/NewChronos/internal/market"
)

// Request adalah permintaan candle untuk satu simbol.
type Request struct {
	Symbol   market.Symbol
	From, To time.Time
}

// Source adalah antarmuka penyedia data. Implementasi: Indodax (kripto)
// dan Yahoo (saham IDX).
type Source interface {
	ID() string
	Adjusted() bool
	Candles(ctx context.Context, req Request) ([]chronoscalc.Candle, error)
}

// Namer adalah antarmuka opsional sumber yang bisa memberi nama resmi
// satu simbol (Yahoo: longName). Loader memakainya secara oportunistik
// saat fetch baru: gagal atau kosong bukan error — nama lalu kosong
// dan tampilan jatuh ke katalog/kode seperti sebelumnya.
type Namer interface {
	Name(ctx context.Context, sym market.Symbol) (string, error)
}
