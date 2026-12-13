package tui

import (
	"sort"
	"strings"

	"github.com/MinatoAka/NewChronos/internal/market"
)

// symbolSuggestion adalah satu item saran di prompt "Buka simbol".
// ticker adalah teks yang dibuka saat saran dipilih; name adalah nama
// manusiawinya supaya pengguna tidak harus hafal kode (mis. mengetik
// "dow" menemukan ^DJI); keywords adalah alias tambahan yang ikut
// dicari, huruf kecil semua.
type symbolSuggestion struct {
	ticker   string
	name     string
	keywords string
}

// symbolCatalog mengembalikan katalog saran untuk satu profil saja.
// Katalog tiap profil dipisah tegas di fungsi sendiri (catalogCrypto,
// catalogIDX, catalogUS) supaya daftarnya tidak tercampur dan gampang
// dirawat. Urutan penting: item di atas lebih dulu ditampilkan dan
// menang saat skor pencocokan sama.
func symbolCatalog(mkt market.Market) []symbolSuggestion {
	switch mkt {
	case market.IDX:
		return catalogIDX()
	case market.US:
		return catalogUS()
	default:
		return catalogCrypto()
	}
}

// catalogIDX adalah saran saham IDX tunggal (jalur Yahoo, sufiks .JK).
// Indeks gabungannya, IHSG (^JKSE), tidak di sini — seperti semua ticker
// bertanda ^, ia digolongkan sebagai saham gabungan universal di
// catalogUS.
func catalogIDX() []symbolSuggestion {
	return []symbolSuggestion{
		{"BBCA.JK", "Bank BCA", "bca bank central asia"},
		{"BBRI.JK", "Bank BRI", "bri bank rakyat indonesia"},
		{"BMRI.JK", "Bank Mandiri", "mandiri bank"},
		{"BBNI.JK", "Bank BNI", "bni bank negara indonesia"},
		{"TLKM.JK", "Telkom Indonesia", "telkom telekomunikasi"},
		{"ASII.JK", "Astra International", "astra asii otomotif"},
		{"GOTO.JK", "GoTo Gojek Tokopedia", "goto gojek tokopedia"},
		{"AMMN.JK", "Amman Mineral", "amman mineral tambang tembaga"},
		{"BYAN.JK", "Bayan Resources", "bayan batubara"},
		{"ITMG.JK", "Indo Tambangraya", "itmg batubara tambang"},
		{"PTBA.JK", "Bukit Asam", "ptba bukit asam batubara tambang"},
		{"MEDC.JK", "Medco Energi", "medco energi minyak gas"},
		{"UNTR.JK", "United Tractors", "untr united tractors"},
		{"ICBP.JK", "Indofood CBP", "icbp indofood cbp mi instan"},
		{"INDF.JK", "Indofood Sukses Makmur", "indf indofood"},
		{"KLBF.JK", "Kalbe Farma", "klbf kalbe farmasi obat"},
		{"GGRM.JK", "Gudang Garam", "ggrm gudang garam rokok"},
		{"HMSP.JK", "HM Sampoerna", "hmsp sampoerna rokok"},
		{"EXCL.JK", "XL Axiata", "excl xl axiata telekomunikasi"},
		{"ISAT.JK", "Indosat Ooredoo", "isat indosat ooredoo telekomunikasi"},
		{"SMGR.JK", "Semen Indonesia", "smgr semen indonesia"},
		{"INTP.JK", "Indocement", "intp indocement semen"},
		{"JSMR.JK", "Jasa Marga", "jsmr jasa marga jalan tol"},
		{"PGAS.JK", "Perusahaan Gas Negara", "pgas perusahaan gas negara"},
		{"ANTM.JK", "Aneka Tambang", "antm aneka tambang emas"},
		{"INCO.JK", "Vale Indonesia", "inco vale nikel tambang"},
		{"TINS.JK", "Timah", "tins timah tambang"},
		{"MDKA.JK", "Merdeka Copper Gold", "mdka merdeka copper emas tambang"},
		{"BRPT.JK", "Barito Pacific", "brpt barito pacific petrokimia"},
		{"BREN.JK", "Barito Renewables", "bren barito renewables energi"},
		{"TPIA.JK", "Chandra Asri", "tpia chandra asri petrokimia"},
		{"AMRT.JK", "Sumber Alfaria (Alfamart)", "amrt alfamart sumber alfaria ritel"},
		{"ACES.JK", "Ace Hardware", "aces ace hardware ritel"},
		{"ERAA.JK", "Erajaya", "eraa erajaya ritel ponsel"},
		{"MAPI.JK", "Mitra Adiperkasa", "mapi mitra adiperkasa ritel"},
		{"MYOR.JK", "Mayora Indah", "myor mayora makanan"},
		{"ROTI.JK", "Nippon Indosari", "roti nippon indosari sari roti"},
		{"SIDO.JK", "Sido Muncul", "sido sido muncul herbal"},
		{"KAEF.JK", "Kimia Farma", "kaef kimia farma farmasi"},
		{"CPIN.JK", "Charoen Pokphand", "cpin charoen pokphand pakan ayam"},
		{"JPFA.JK", "Japfa Comfeed", "jpfa japfa comfeed pakan ayam"},
		{"AALI.JK", "Astra Agro Lestari", "aali astra agro sawit perkebunan"},
		{"LSIP.JK", "PP London Sumatra", "lsip london sumatra sawit perkebunan"},
		{"BSDE.JK", "Bumi Serpong Damai", "bsde bumi serpong damai bsd properti"},
		{"CTRA.JK", "Ciputra Development", "ctra ciputra properti"},
		{"SMRA.JK", "Summarecon Agung", "smra summarecon properti"},
	}
}

// catalogUS adalah saran profil US/Yahoo universal. Semua indeks
// gabungan bertanda ^ ditaruh paling atas — termasuk ^GSPC (S&P 500),
// ^DJI (Dow), ^IXIC (Nasdaq), dan ^JKSE (IHSG dari BEI) — karena
// ticker indeks di Yahoo memang selalu berbentuk universal begitu,
// bukan saham tunggal berkode bursa seperti .JK.
func catalogUS() []symbolSuggestion {
	return []symbolSuggestion{
		// Indeks gabungan, ditandai awalan ^ di Yahoo.
		{"^GSPC", "S&P 500", "sp500 s&p500 snp500 standard poor"},
		{"^DJI", "Dow Jones (Dow 30)", "dow jones industrial average dow30 dow 30"},
		{"^IXIC", "Nasdaq Composite", "nasdaq composite nasdaq"},
		{"^NDX", "Nasdaq-100", "nasdaq 100 nasdaq100 ndx"},
		{"^RUT", "Russell 2000", "russell 2000 rut small cap"},
		{"^NYA", "NYSE Composite", "nyse composite nya"},
		{"^VIX", "CBOE Volatility Index", "vix volatility ketakutan fear index"},
		{"^JKSE", "IHSG (IDX Composite)", "ihsg jkse jakarta composite bei bursa efek indonesia gabungan universal"},
		{"^FTSE", "FTSE 100", "ftse 100 london inggris uk"},
		{"^N225", "Nikkei 225", "nikkei 225 n225 jepang japan"},
		{"^HSI", "Hang Seng", "hang seng hsi hong kong"},
		{"^GDAXI", "DAX 40", "dax jerman germany gdaxi"},
		{"^FCHI", "CAC 40", "cac 40 fchi paris perancis france"},
		{"^KS11", "KOSPI", "kospi ks11 korea selatan"},
		{"^AXJO", "S&P/ASX 200", "asx 200 axjo australia"},
		{"^GSPTSE", "S&P/TSX Composite", "tsx gsptse kanada canada"},
		{"^BSESN", "SENSEX", "sensex bsesn india bse"},
		{"^BVSP", "Bovespa", "bovespa bvsp brasil brazil"},
		{"^STOXX50E", "Euro Stoxx 50", "euro stoxx 50 stoxx50e eropa europe"},
		// Saham tunggal AS.
		{"AAPL", "Apple", "apple iphone aapl"},
		{"MSFT", "Microsoft", "microsoft windows msft"},
		{"NVDA", "Nvidia", "nvidia nvda gpu ai"},
		{"AMZN", "Amazon", "amazon amzn belanja online"},
		{"GOOGL", "Alphabet (Google)", "google alphabet googl youtube"},
		{"META", "Meta Platforms", "meta facebook meta instagram whatsapp"},
		{"TSLA", "Tesla", "tesla tsla mobil listrik ev"},
		{"BRK-B", "Berkshire Hathaway", "berkshire hathaway buffett brk.b brk-b"},
		{"AVGO", "Broadcom", "broadcom avgo chip"},
		{"LLY", "Eli Lilly", "eli lilly lly farmasi obat"},
		{"JPM", "JPMorgan Chase", "jpmorgan chase bank jpm"},
		{"BAC", "Bank of America", "bank of america bac boa"},
		{"WFC", "Wells Fargo", "wells fargo bank wfc"},
		{"GS", "Goldman Sachs", "goldman sachs bank investasi"},
		{"V", "Visa", "visa kartu pembayaran"},
		{"MA", "Mastercard", "mastercard kartu pembayaran"},
		{"AXP", "American Express", "american express amex axp"},
		{"UNH", "UnitedHealth", "unitedhealth unh asuransi kesehatan"},
		{"XOM", "Exxon Mobil", "exxon mobil xom minyak energi"},
		{"CVX", "Chevron", "chevron cvx minyak energi"},
		{"HD", "Home Depot", "home depot hd ritel perkakas"},
		{"WMT", "Walmart", "walmart wmt ritel supermarket"},
		{"COST", "Costco", "costco cost grosir ritel"},
		{"PG", "Procter & Gamble", "procter gamble pg sabun konsumen"},
		{"JNJ", "Johnson & Johnson", "johnson & johnson jnj farmasi"},
		{"KO", "Coca-Cola", "coca cola coke ko minuman"},
		{"PEP", "PepsiCo", "pepsico pepsi pep minuman makanan"},
		{"MCD", "McDonald's", "mcdonalds mcd restoran burger"},
		{"NFLX", "Netflix", "netflix nflx streaming film"},
		{"DIS", "Walt Disney", "disney walt dis hiburan film"},
		{"ADBE", "Adobe", "adobe adbe photoshop perangkat lunak"},
		{"CRM", "Salesforce", "salesforce crm perangkat lunak"},
		{"CSCO", "Cisco", "cisco csco jaringan"},
		{"ORCL", "Oracle", "oracle orcl basis data perangkat lunak"},
		{"AMD", "AMD", "amd advanced micro devices chip prosesor"},
		{"INTC", "Intel", "intel intc chip prosesor komputer"},
		{"QCOM", "Qualcomm", "qualcomm qcom chip ponsel"},
		{"TXN", "Texas Instruments", "texas instruments txn chip"},
		{"PLTR", "Palantir", "palantir pltr data ai perangkat lunak"},
		{"HON", "Honeywell", "honeywell hon industri"},
		{"LIN", "Linde", "linde lin gas industri"},
		{"CAT", "Caterpillar", "caterpillar cat alat berat konstruksi"},
		{"BA", "Boeing", "boeing ba pesawat antariksa"},
		{"GE", "GE Aerospace", "general electric ge aerospace mesin jet"},
		{"F", "Ford Motor", "ford mobil f motor otomotif"},
		{"GM", "General Motors", "general motors gm mobil otomotif"},
		{"UBER", "Uber", "uber ojek online transportasi"},
		{"ABNB", "Airbnb", "airbnb abnb penginapan travel"},
		{"SHOP", "Shopify", "shopify shop dagangonline e-commerce"},
		{"SPOT", "Spotify", "spotify spot musik streaming"},
		{"PYPL", "PayPal", "paypal pypl pembayaran online"},
		{"COIN", "Coinbase", "coinbase coin kripto exchange"},
		{"MSTR", "MicroStrategy (Strategy)", "microstrategy strategy mstr bitcoin"},
		// Forex dan kripto versi Yahoo.
		{"EURUSD=X", "Euro vs Dolar AS", "eurusd euro forex dolar"},
		{"GBPUSD=X", "Pound vs Dolar AS", "gbpusd pound sterling forex dolar"},
		{"USDJPY=X", "Dolar AS vs Yen", "usdjpy yen forex dolar jepang"},
		{"BTC-USD", "Bitcoin (Yahoo)", "bitcoin btc yahoo dolar"},
		{"ETH-USD", "Ethereum (Yahoo)", "ethereum eth yahoo dolar"},
	}
}

// catalogCrypto adalah saran pasangan Indodax (IDR).
func catalogCrypto() []symbolSuggestion {
	return []symbolSuggestion{
		{"BTC/IDR", "Bitcoin", "bitcoin btc"},
		{"ETH/IDR", "Ethereum", "ethereum ether eth"},
		{"SOL/IDR", "Solana", "solana sol"},
		{"XRP/IDR", "Ripple (XRP)", "ripple xrp"},
		{"DOGE/IDR", "Dogecoin", "dogecoin doge meme"},
		{"ADA/IDR", "Cardano", "cardano ada"},
		{"BNB/IDR", "BNB (Binance Coin)", "binance coin bnb"},
		{"LINK/IDR", "Chainlink", "chainlink link oracle"},
		{"DOT/IDR", "Polkadot", "polkadot dot"},
		{"LTC/IDR", "Litecoin", "litecoin ltc"},
		{"BCH/IDR", "Bitcoin Cash", "bitcoin cash bch"},
		{"AVAX/IDR", "Avalanche", "avalanche avax"},
		{"NEAR/IDR", "Near Protocol", "near protocol near"},
		{"ATOM/IDR", "Cosmos", "cosmos atom kripto"},
		{"UNI/IDR", "Uniswap", "uniswap uni dex"},
		{"XLM/IDR", "Stellar", "stellar xlm lumen"},
		{"TRX/IDR", "Tron", "tron trx"},
		{"ETC/IDR", "Ethereum Classic", "ethereum classic etc"},
	}
}

// suggestionName mencari nama katalog untuk ticker tertentu (tanpa
// membedakan huruf besar/kecil). Kosong kalau tidak ada di katalog.
func suggestionName(mkt market.Market, ticker string) string {
	for _, s := range symbolCatalog(mkt) {
		if strings.EqualFold(s.ticker, ticker) {
			return s.name
		}
	}
	return ""
}

// reportTitle adalah judul satu simbol di dalam laporan. Nama resmi
// dari sumber data (sym.Name, mis. longName Yahoo) selalu menang;
// setelah itu baru nama katalog — misalnya "Bank BCA (BBCA)" — supaya
// isi laporan tidak cuma berisi kode. Header atas tetap symbol saja
// supaya ringkas. Kripto tetap pasangan apa adanya (BTC/IDR), dan
// saham di luar katalog tanpa nama resmi jatuh ke kode saja.
func reportTitle(sym market.Symbol) string {
	if sym.Market == market.Crypto {
		return sym.String()
	}
	if strings.TrimSpace(sym.Name) != "" {
		return sym.DisplayName()
	}
	code := sym.String()
	for _, tick := range []string{sym.Canonical(), sym.Native, sym.Code} {
		name := suggestionName(sym.Market, tick)
		if name == "" {
			continue
		}
		if strings.EqualFold(name, code) || strings.Contains(name, "("+code+")") {
			return name
		}
		return name + " (" + code + ")"
	}
	return code
}

// compactSuggestionText membuang semua karakter selain huruf, angka,
// dan ^, lalu huruf kecil. Dipakai supaya "s&p500", "S&P 500", dan
// "sp500" ketemu item yang sama.
func compactSuggestionText(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9', r == '^':
			b.WriteRune(r)
		}
	}
	return b.String()
}

// filterSuggestions menyaring dan mengurutkan saran untuk satu query.
// Query kosong mengembalikan seluruh daftar apa adanya supaya saran
// langsung tampil begitu prompt dibuka. Skor tertinggi menang; urutan
// katalog dipertahankan saat skor sama.
func filterSuggestions(all []symbolSuggestion, query string) []symbolSuggestion {
	q := strings.ToLower(strings.TrimSpace(strings.ReplaceAll(query, "%5E", "^")))
	if q == "" {
		out := make([]symbolSuggestion, len(all))
		copy(out, all)
		return out
	}
	qc := compactSuggestionText(q)
	tokens := strings.FieldsFunc(qc, func(r rune) bool { return r == '^' })
	// Token dari teks ringkas tidak berguna untuk kata yang memang
	// menempel (^dji -> "dji"); pakai kata asli yang dipotong per
	// pemisah non-huruf untuk syarat "semua kata cocok".
	rawTokens := strings.FieldsFunc(q, func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '^')
	})

	type scored struct {
		item  symbolSuggestion
		score int
		idx   int
	}
	var hits []scored
	for i, s := range all {
		tickerL := strings.ToLower(s.ticker)
		hay := tickerL + " " + strings.ToLower(s.name) + " " + strings.ToLower(s.keywords)
		hayC := compactSuggestionText(hay)
		score := 0
		switch {
		case tickerL == q || (qc != "" && compactSuggestionText(s.ticker) == qc):
			score = 100
		case strings.HasPrefix(tickerL, q):
			score = 80
		case strings.Contains(tickerL, q):
			score = 70
		case strings.Contains(hay, q):
			score = 60
		case qc != "" && strings.Contains(hayC, qc):
			score = 50
		case len(rawTokens) > 1 && allTokensIn(hayC, rawTokens):
			score = 40
		case len(tokens) == 1 && tokens[0] != "" && qc != "" && strings.Contains(hayC, tokens[0]):
			// Query seperti "^dji" setelah ^ dibuang dari token.
			score = 40
		}
		if score > 0 {
			hits = append(hits, scored{s, score, i})
		}
	}
	sort.SliceStable(hits, func(a, b int) bool {
		if hits[a].score != hits[b].score {
			return hits[a].score > hits[b].score
		}
		return hits[a].idx < hits[b].idx
	})
	out := make([]symbolSuggestion, 0, len(hits))
	for _, h := range hits {
		out = append(out, h.item)
	}
	return out
}

func allTokensIn(hayC string, tokens []string) bool {
	for _, tok := range tokens {
		tc := compactSuggestionText(tok)
		if tc == "" || !strings.Contains(hayC, tc) {
			return false
		}
	}
	return true
}
