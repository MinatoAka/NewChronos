package tui

import (
	"github.com/MinatoAka/NewChronos/internal/market"
)

// profileLabel adalah nama tab profil untuk satu pasar. Nama tampilnya
// Crypto/IDX/US mengikuti pasternya; kunci profil internal di config
// untuk IDX tetap "stock" supaya config lama tidak rusak.
func profileLabel(mkt market.Market) string {
	switch mkt {
	case market.IDX:
		return "IDX"
	case market.US:
		return "US"
	default:
		return "Crypto"
	}
}

// defaultProfileName adalah nama profil config bawaan untuk satu pasar.
func defaultProfileName(mkt market.Market) string {
	switch mkt {
	case market.IDX:
		return "stock"
	case market.US:
		return "us"
	default:
		return "crypto"
	}
}

// nextProfile berputar Crypto -> IDX -> US -> Crypto.
func nextProfile(mkt market.Market) market.Market {
	switch mkt {
	case market.Crypto:
		return market.IDX
	case market.IDX:
		return market.US
	default:
		return market.Crypto
	}
}
