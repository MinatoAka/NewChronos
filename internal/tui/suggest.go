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

	// Teks pencarian terpra-hitung (prepare) supaya filterSuggestions
	// tidak membangun ulang ToLower/teks ringkas untuk semua item di
	// setiap ketikan. Kosong pada item dinamis (tab terbuka) — jalur
	// itu menghitungnya sekali pakai di searchTexts.
	lowerTicker     string
	compactTicker   string
	haystack        string
	compactHaystack string
}

// prepare menghitung field pencarian untuk satu item.
func (s *symbolSuggestion) prepare() {
	s.lowerTicker = strings.ToLower(s.ticker)
	s.compactTicker = compactSuggestionText(s.ticker)
	s.haystack = s.lowerTicker + " " + strings.ToLower(s.name) + " " + strings.ToLower(s.keywords)
	s.compactHaystack = compactSuggestionText(s.haystack)
}

func prepareSuggestions(items []symbolSuggestion) []symbolSuggestion {
	for i := range items {
		items[i].prepare()
	}
	return items
}

// searchTexts mengembalikan teks pencarian item: dari cache prepare
// bila ada, atau hitungan sekali pakai untuk item dinamis.
func (s symbolSuggestion) searchTexts() (tickerL, tickerC, hay, hayC string) {
	if s.compactHaystack != "" {
		return s.lowerTicker, s.compactTicker, s.haystack, s.compactHaystack
	}
	tickerL = strings.ToLower(s.ticker)
	hay = tickerL + " " + strings.ToLower(s.name) + " " + strings.ToLower(s.keywords)
	return tickerL, compactSuggestionText(s.ticker), hay, compactSuggestionText(hay)
}

// Katalog dibangun SEKALI (termasuk pra-hitung indeks pencariannya)
// dan dipakai ulang: suggestionName(reportTitle) dan prompt memanggil
// symbolCatalog berkali-kali per frame/ketikan. Item katalog dianggap
// immutable — pemanggil hanya membaca atau menyalin nilainya.
var (
	cachedCatalogCrypto = prepareSuggestions(catalogCrypto())
	cachedCatalogIDX    = prepareSuggestions(catalogIDX())
	cachedCatalogUS     = prepareSuggestions(catalogUS())
)

// symbolCatalog mengembalikan katalog saran untuk satu profil saja.
// Katalog tiap profil dipisah tegas di fungsi sendiri (catalogCrypto,
// catalogIDX, catalogUS) supaya daftarnya tidak tercampur dan gampang
// dirawat. Urutan penting: item di atas lebih dulu ditampilkan dan
// menang saat skor pencocokan sama.
func symbolCatalog(mkt market.Market) []symbolSuggestion {
	switch mkt {
	case market.IDX:
		return cachedCatalogIDX
	case market.US:
		return cachedCatalogUS
	default:
		return cachedCatalogCrypto
	}
}

// catalogIDX adalah saran saham IDX tunggal (jalur Yahoo, sufiks .JK).
// Indeks gabungannya, IHSG (^JKSE), tidak di sini — seperti semua ticker
// bertanda ^, ia digolongkan sebagai saham gabungan universal di
// catalogUS.
func catalogIDX() []symbolSuggestion {
	return []symbolSuggestion{
		{ticker: "BBCA.JK", name: "Bank BCA", keywords: "bca bank central asia"},
		{ticker: "BBRI.JK", name: "Bank BRI", keywords: "bri bank rakyat indonesia"},
		{ticker: "BMRI.JK", name: "Bank Mandiri", keywords: "mandiri bank"},
		{ticker: "BBNI.JK", name: "Bank BNI", keywords: "bni bank negara indonesia"},
		{ticker: "TLKM.JK", name: "Telkom Indonesia", keywords: "telkom telekomunikasi"},
		{ticker: "ASII.JK", name: "Astra International", keywords: "astra asii otomotif"},
		{ticker: "GOTO.JK", name: "GoTo Gojek Tokopedia", keywords: "goto gojek tokopedia"},
		{ticker: "AMMN.JK", name: "Amman Mineral", keywords: "amman mineral tambang tembaga"},
		{ticker: "BYAN.JK", name: "Bayan Resources", keywords: "bayan batubara"},
		{ticker: "ITMG.JK", name: "Indo Tambangraya", keywords: "itmg batubara tambang"},
		{ticker: "PTBA.JK", name: "Bukit Asam", keywords: "ptba bukit asam batubara tambang"},
		{ticker: "MEDC.JK", name: "Medco Energi", keywords: "medco energi minyak gas"},
		{ticker: "UNTR.JK", name: "United Tractors", keywords: "untr united tractors"},
		{ticker: "ICBP.JK", name: "Indofood CBP", keywords: "icbp indofood cbp mi instan"},
		{ticker: "INDF.JK", name: "Indofood Sukses Makmur", keywords: "indf indofood"},
		{ticker: "KLBF.JK", name: "Kalbe Farma", keywords: "klbf kalbe farmasi obat"},
		{ticker: "GGRM.JK", name: "Gudang Garam", keywords: "ggrm gudang garam rokok"},
		{ticker: "HMSP.JK", name: "HM Sampoerna", keywords: "hmsp sampoerna rokok"},
		{ticker: "EXCL.JK", name: "XL Axiata", keywords: "excl xl axiata telekomunikasi"},
		{ticker: "ISAT.JK", name: "Indosat Ooredoo", keywords: "isat indosat ooredoo telekomunikasi"},
		{ticker: "SMGR.JK", name: "Semen Indonesia", keywords: "smgr semen indonesia"},
		{ticker: "INTP.JK", name: "Indocement", keywords: "intp indocement semen"},
		{ticker: "JSMR.JK", name: "Jasa Marga", keywords: "jsmr jasa marga jalan tol"},
		{ticker: "PGAS.JK", name: "Perusahaan Gas Negara", keywords: "pgas perusahaan gas negara"},
		{ticker: "ANTM.JK", name: "Aneka Tambang", keywords: "antm aneka tambang emas"},
		{ticker: "INCO.JK", name: "Vale Indonesia", keywords: "inco vale nikel tambang"},
		{ticker: "TINS.JK", name: "Timah", keywords: "tins timah tambang"},
		{ticker: "MDKA.JK", name: "Merdeka Copper Gold", keywords: "mdka merdeka copper emas tambang"},
		{ticker: "BRPT.JK", name: "Barito Pacific", keywords: "brpt barito pacific petrokimia"},
		{ticker: "BREN.JK", name: "Barito Renewables", keywords: "bren barito renewables energi"},
		{ticker: "TPIA.JK", name: "Chandra Asri", keywords: "tpia chandra asri petrokimia"},
		{ticker: "AMRT.JK", name: "Sumber Alfaria (Alfamart)", keywords: "amrt alfamart sumber alfaria ritel"},
		{ticker: "ACES.JK", name: "Ace Hardware", keywords: "aces ace hardware ritel"},
		{ticker: "ERAA.JK", name: "Erajaya", keywords: "eraa erajaya ritel ponsel"},
		{ticker: "MAPI.JK", name: "Mitra Adiperkasa", keywords: "mapi mitra adiperkasa ritel"},
		{ticker: "MYOR.JK", name: "Mayora Indah", keywords: "myor mayora makanan"},
		{ticker: "ROTI.JK", name: "Nippon Indosari", keywords: "roti nippon indosari sari roti"},
		{ticker: "SIDO.JK", name: "Sido Muncul", keywords: "sido sido muncul herbal"},
		{ticker: "KAEF.JK", name: "Kimia Farma", keywords: "kaef kimia farma farmasi"},
		{ticker: "CPIN.JK", name: "Charoen Pokphand", keywords: "cpin charoen pokphand pakan ayam"},
		{ticker: "JPFA.JK", name: "Japfa Comfeed", keywords: "jpfa japfa comfeed pakan ayam"},
		{ticker: "AALI.JK", name: "Astra Agro Lestari", keywords: "aali astra agro sawit perkebunan"},
		{ticker: "LSIP.JK", name: "PP London Sumatra", keywords: "lsip london sumatra sawit perkebunan"},
		{ticker: "BSDE.JK", name: "Bumi Serpong Damai", keywords: "bsde bumi serpong damai bsd properti"},
		{ticker: "CTRA.JK", name: "Ciputra Development", keywords: "ctra ciputra properti"},
		{ticker: "SMRA.JK", name: "Summarecon Agung", keywords: "smra summarecon properti"},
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
		{ticker: "^GSPC", name: "S&P 500", keywords: "sp500 s&p500 snp500 standard poor"},
		{ticker: "^DJI", name: "Dow Jones (Dow 30)", keywords: "dow jones industrial average dow30 dow 30"},
		{ticker: "^IXIC", name: "Nasdaq Composite", keywords: "nasdaq composite nasdaq"},
		{ticker: "^NDX", name: "Nasdaq-100", keywords: "nasdaq 100 nasdaq100 ndx"},
		{ticker: "^RUT", name: "Russell 2000", keywords: "russell 2000 rut small cap"},
		{ticker: "^NYA", name: "NYSE Composite", keywords: "nyse composite nya"},
		{ticker: "^VIX", name: "CBOE Volatility Index", keywords: "vix volatility ketakutan fear index"},
		{ticker: "^JKSE", name: "IHSG (IDX Composite)", keywords: "ihsg jkse jakarta composite bei bursa efek indonesia gabungan universal"},
		{ticker: "^FTSE", name: "FTSE 100", keywords: "ftse 100 london inggris uk"},
		{ticker: "^N225", name: "Nikkei 225", keywords: "nikkei 225 n225 jepang japan"},
		{ticker: "^HSI", name: "Hang Seng", keywords: "hang seng hsi hong kong"},
		{ticker: "^GDAXI", name: "DAX 40", keywords: "dax jerman germany gdaxi"},
		{ticker: "^FCHI", name: "CAC 40", keywords: "cac 40 fchi paris perancis france"},
		{ticker: "^KS11", name: "KOSPI", keywords: "kospi ks11 korea selatan"},
		{ticker: "^AXJO", name: "S&P/ASX 200", keywords: "asx 200 axjo australia"},
		{ticker: "^GSPTSE", name: "S&P/TSX Composite", keywords: "tsx gsptse kanada canada"},
		{ticker: "^BSESN", name: "SENSEX", keywords: "sensex bsesn india bse"},
		{ticker: "^BVSP", name: "Bovespa", keywords: "bovespa bvsp brasil brazil"},
		{ticker: "^STOXX50E", name: "Euro Stoxx 50", keywords: "euro stoxx 50 stoxx50e eropa europe"},
		// Saham tunggal AS.
		{ticker: "AAPL", name: "Apple", keywords: "apple iphone aapl"},
		{ticker: "MSFT", name: "Microsoft", keywords: "microsoft windows msft"},
		{ticker: "NVDA", name: "Nvidia", keywords: "nvidia nvda gpu ai"},
		{ticker: "AMZN", name: "Amazon", keywords: "amazon amzn belanja online"},
		{ticker: "GOOGL", name: "Alphabet (Google)", keywords: "google alphabet googl youtube"},
		{ticker: "META", name: "Meta Platforms", keywords: "meta facebook meta instagram whatsapp"},
		{ticker: "TSLA", name: "Tesla", keywords: "tesla tsla mobil listrik ev"},
		{ticker: "BRK-B", name: "Berkshire Hathaway", keywords: "berkshire hathaway buffett brk.b brk-b"},
		{ticker: "AVGO", name: "Broadcom", keywords: "broadcom avgo chip"},
		{ticker: "LLY", name: "Eli Lilly", keywords: "eli lilly lly farmasi obat"},
		{ticker: "JPM", name: "JPMorgan Chase", keywords: "jpmorgan chase bank jpm"},
		{ticker: "BAC", name: "Bank of America", keywords: "bank of america bac boa"},
		{ticker: "WFC", name: "Wells Fargo", keywords: "wells fargo bank wfc"},
		{ticker: "GS", name: "Goldman Sachs", keywords: "goldman sachs bank investasi"},
		{ticker: "V", name: "Visa", keywords: "visa kartu pembayaran"},
		{ticker: "MA", name: "Mastercard", keywords: "mastercard kartu pembayaran"},
		{ticker: "AXP", name: "American Express", keywords: "american express amex axp"},
		{ticker: "UNH", name: "UnitedHealth", keywords: "unitedhealth unh asuransi kesehatan"},
		{ticker: "XOM", name: "Exxon Mobil", keywords: "exxon mobil xom minyak energi"},
		{ticker: "CVX", name: "Chevron", keywords: "chevron cvx minyak energi"},
		{ticker: "HD", name: "Home Depot", keywords: "home depot hd ritel perkakas"},
		{ticker: "WMT", name: "Walmart", keywords: "walmart wmt ritel supermarket"},
		{ticker: "COST", name: "Costco", keywords: "costco cost grosir ritel"},
		{ticker: "PG", name: "Procter & Gamble", keywords: "procter gamble pg sabun konsumen"},
		{ticker: "JNJ", name: "Johnson & Johnson", keywords: "johnson & johnson jnj farmasi"},
		{ticker: "KO", name: "Coca-Cola", keywords: "coca cola coke ko minuman"},
		{ticker: "PEP", name: "PepsiCo", keywords: "pepsico pepsi pep minuman makanan"},
		{ticker: "MCD", name: "McDonald's", keywords: "mcdonalds mcd restoran burger"},
		{ticker: "NFLX", name: "Netflix", keywords: "netflix nflx streaming film"},
		{ticker: "DIS", name: "Walt Disney", keywords: "disney walt dis hiburan film"},
		{ticker: "ADBE", name: "Adobe", keywords: "adobe adbe photoshop perangkat lunak"},
		{ticker: "CRM", name: "Salesforce", keywords: "salesforce crm perangkat lunak"},
		{ticker: "CSCO", name: "Cisco", keywords: "cisco csco jaringan"},
		{ticker: "ORCL", name: "Oracle", keywords: "oracle orcl basis data perangkat lunak"},
		{ticker: "AMD", name: "AMD", keywords: "amd advanced micro devices chip prosesor"},
		{ticker: "INTC", name: "Intel", keywords: "intel intc chip prosesor komputer"},
		{ticker: "QCOM", name: "Qualcomm", keywords: "qualcomm qcom chip ponsel"},
		{ticker: "TXN", name: "Texas Instruments", keywords: "texas instruments txn chip"},
		{ticker: "PLTR", name: "Palantir", keywords: "palantir pltr data ai perangkat lunak"},
		{ticker: "HON", name: "Honeywell", keywords: "honeywell hon industri"},
		{ticker: "LIN", name: "Linde", keywords: "linde lin gas industri"},
		{ticker: "CAT", name: "Caterpillar", keywords: "caterpillar cat alat berat konstruksi"},
		{ticker: "BA", name: "Boeing", keywords: "boeing ba pesawat antariksa"},
		{ticker: "GE", name: "GE Aerospace", keywords: "general electric ge aerospace mesin jet"},
		{ticker: "F", name: "Ford Motor", keywords: "ford mobil f motor otomotif"},
		{ticker: "GM", name: "General Motors", keywords: "general motors gm mobil otomotif"},
		{ticker: "UBER", name: "Uber", keywords: "uber ojek online transportasi"},
		{ticker: "ABNB", name: "Airbnb", keywords: "airbnb abnb penginapan travel"},
		{ticker: "SHOP", name: "Shopify", keywords: "shopify shop dagangonline e-commerce"},
		{ticker: "SPOT", name: "Spotify", keywords: "spotify spot musik streaming"},
		{ticker: "PYPL", name: "PayPal", keywords: "paypal pypl pembayaran online"},
		{ticker: "COIN", name: "Coinbase", keywords: "coinbase coin kripto exchange"},
		{ticker: "MSTR", name: "MicroStrategy (Strategy)", keywords: "microstrategy strategy mstr bitcoin"},
		// Forex dan kripto versi Yahoo.
		{ticker: "EURUSD=X", name: "Euro vs Dolar AS", keywords: "eurusd euro forex dolar"},
		{ticker: "GBPUSD=X", name: "Pound vs Dolar AS", keywords: "gbpusd pound sterling forex dolar"},
		{ticker: "USDJPY=X", name: "Dolar AS vs Yen", keywords: "usdjpy yen forex dolar jepang"},
		{ticker: "BTC-USD", name: "Bitcoin (Yahoo)", keywords: "bitcoin btc yahoo dolar"},
		{ticker: "ETH-USD", name: "Ethereum (Yahoo)", keywords: "ethereum eth yahoo dolar"},
	}
}

// catalogCrypto adalah saran pasangan Indodax (IDR).
func catalogCrypto() []symbolSuggestion {
	return []symbolSuggestion{
		{ticker: "BTC/IDR", name: "Bitcoin", keywords: "bitcoin btc"},
		{ticker: "ETH/IDR", name: "Ethereum", keywords: "ethereum ether eth"},
		{ticker: "SOL/IDR", name: "Solana", keywords: "solana sol"},
		{ticker: "XRP/IDR", name: "Ripple (XRP)", keywords: "ripple xrp"},
		{ticker: "DOGE/IDR", name: "Dogecoin", keywords: "dogecoin doge meme"},
		{ticker: "ADA/IDR", name: "Cardano", keywords: "cardano ada"},
		{ticker: "BNB/IDR", name: "BNB (Binance Coin)", keywords: "binance coin bnb"},
		{ticker: "LINK/IDR", name: "Chainlink", keywords: "chainlink link oracle"},
		{ticker: "DOT/IDR", name: "Polkadot", keywords: "polkadot dot"},
		{ticker: "LTC/IDR", name: "Litecoin", keywords: "litecoin ltc"},
		{ticker: "BCH/IDR", name: "Bitcoin Cash", keywords: "bitcoin cash bch"},
		{ticker: "AVAX/IDR", name: "Avalanche", keywords: "avalanche avax"},
		{ticker: "NEAR/IDR", name: "Near Protocol", keywords: "near protocol near"},
		{ticker: "ATOM/IDR", name: "Cosmos", keywords: "cosmos atom kripto"},
		{ticker: "UNI/IDR", name: "Uniswap", keywords: "uniswap uni dex"},
		{ticker: "XLM/IDR", name: "Stellar", keywords: "stellar xlm lumen"},
		{ticker: "TRX/IDR", name: "Tron", keywords: "tron trx"},
		{ticker: "ETC/IDR", name: "Ethereum Classic", keywords: "ethereum classic etc"},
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
		tickerL, tickerC, hay, hayC := s.searchTexts()
		score := 0
		switch {
		case tickerL == q || (qc != "" && tickerC == qc):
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
	// Kunci urut total (skor, lalu indeks katalog yang unik) membuat
	// hasil sort tidak bergantung stabilitas, jadi Slice cukup.
	sort.Slice(hits, func(a, b int) bool {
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
