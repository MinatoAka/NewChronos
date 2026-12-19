// Command newchronos adalah alat teknikal terminal satu simbol.
//
// Candle harian diambil dari Indodax lewat cache.json ber-TTL, lalu SMA, EMA +
// cross, S&R mingguan, dan seasonality dihitung dengan degradasi per blok.
// Semua mode (TUI, plain, JSON) memakai report.Report yang sama.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/term"

	"github.com/MinatoAka/NewChronos/internal/cache"
	"github.com/MinatoAka/NewChronos/internal/config"
	"github.com/MinatoAka/NewChronos/internal/job"
	"github.com/MinatoAka/NewChronos/internal/market"
	"github.com/MinatoAka/NewChronos/internal/render"
	"github.com/MinatoAka/NewChronos/internal/report"
	"github.com/MinatoAka/NewChronos/internal/source"
	"github.com/MinatoAka/NewChronos/internal/tui"
	"github.com/MinatoAka/NewChronos/internal/version"
)

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(argv []string) int {
	mode := "tui"
	if len(argv) > 0 {
		switch argv[0] {
		case "mini", "plain":
			mode = "plain"
			argv = argv[1:]
		case "tui":
			argv = argv[1:]
		}
	}

	fs := flag.NewFlagSet("newchronos", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	var (
		plain      = fs.Bool("plain", false, "cetak laporan polos, tanpa TUI")
		asJSON     = fs.Bool("json", false, "cetak laporan sebagai JSON")
		asCSV      = fs.Bool("csv", false, "cetak laporan sebagai CSV")
		noColor    = fs.Bool("no-color", false, "matikan warna (juga lewat NO_COLOR)")
		ascii      = fs.Bool("ascii", false, "border dan chart memakai karakter ASCII")
		theme      = fs.String("theme", "dark", "nama tema TUI (lihat --list-themes)")
		symbol     = fs.String("symbol", "", "simbol, mis. BTC, eth/idr, atau BBCA.JK")
		marketFlag = fs.String("market", "", "pasar: crypto (default), idx untuk saham lokal, atau us untuk Yahoo universal")
		cfgPath    = fs.String("config", "config.json", "file konfigurasi (opsional)")
		cacheTo    = fs.String("cache", "", "timpa lokasi cache.json")
		refresh    = fs.Bool("refresh", false, "abaikan cache segar, ambil ulang dari sumber")
		chartDays  = fs.Int("chart-days", 0, "jumlah candle grafik harga (timpa config, 10..365)")
		mouse      = fs.Bool("mouse", false, "aktifkan scroll roda mouse")
		listThemes = fs.Bool("list-themes", false, "cetak daftar tema lalu keluar")
		showVer    = fs.Bool("version", false, "cetak versi lalu keluar")
		showHelp   = fs.Bool("help", false, "cetak bantuan lalu keluar")
	)
	fs.Usage = func() { usage(os.Stderr) }
	if err := fs.Parse(normalizeArgs(argv)); err != nil {
		return 2
	}
	if *chartDays != 0 && (*chartDays < 10 || *chartDays > 365) {
		fmt.Fprintln(os.Stderr, "newchronos: --chart-days harus 10..365")
		return 2
	}
	if *showVer {
		fmt.Println("newchronos", version.Version)
		return 0
	}
	if *showHelp {
		usage(os.Stdout)
		return 0
	}
	if *listThemes {
		for _, t := range tui.Themes() {
			tag := "dark"
			switch {
			case t.Mono:
				tag = "mono"
			case !t.Dark:
				tag = "light"
			}
			fmt.Printf("%-12s %-18s %s\n", t.Name, t.Label, tag)
		}
		return 0
	}
	if *plain {
		mode = "plain"
	}
	if *asJSON {
		mode = "json"
	}
	if *asCSV {
		mode = "csv"
	}

	raw := *symbol
	if raw == "" && fs.NArg() > 0 {
		raw = fs.Arg(0)
	}

	noCol := *noColor || os.Getenv("NO_COLOR") != ""
	interactive := isTTY(os.Stdin) && isTTY(os.Stdout)

	// Tanpa TTY, jangan pernah membuka alt-screen: pipe harus dapat teks.
	if mode == "tui" && !interactive {
		mode = "plain"
	}

	cfg, err := config.Load(*cfgPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "newchronos:", err)
		return 1
	}
	if *cacheTo != "" {
		cfg.CachePath = *cacheTo
	}
	// Pasar dari flag/argumen menentukan profil awal sesi, tapi daftar
	// simbol tetap disimpan per profil (profiles.<profil>.symbols)
	// tanpa mengubah market/top-level symbols di config.
	if *marketFlag != "" {
		m, err := market.ParseMarket(*marketFlag)
		if err != nil {
			fmt.Fprintln(os.Stderr, "newchronos:", err)
			return 2
		}
		if m != cfg.Market {
			cfg.UseMarket(m)
		}
	} else if cfg.Market != market.IDX && market.LooksIDX(raw) {
		// Sufiks .JK/:JKT tidak ambigu: langsung buka profil IDX untuk
		// perintah ini tanpa mengubah pasar aktif di config.
		cfg.UseMarket(market.IDX)
	} else if cfg.Market != market.US && market.LooksUS(raw) {
		// Bentuk US eksplisit (.US/$/NASDAQ) juga langsung membuka
		// profil Yahoo universal untuk perintah ini.
		cfg.UseMarket(market.US)
	}
	if *chartDays > 0 {
		p := cfg.Profiles[cfg.Profile]
		p.ChartDays = *chartDays
		cfg.Profiles[cfg.Profile] = p
	}
	store, err := cache.Open(cfg.CachePath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "newchronos:", err)
		return 1
	}
	for _, w := range store.Warnings() {
		fmt.Fprintln(os.Stderr, "newchronos:", w)
	}
	// Loader memilih sumber per simbol: kripto selalu Indodax, saham IDX/US
	// selalu Yahoo, dipakai oleh tab profil Crypto/IDX/US di TUI.
	yahooSrc := source.NewYahoo(cfg.HTTPTimeout)
	loader := job.NewMultiLoader(map[market.Market]source.Source{
		market.Crypto: source.NewIndodax(cfg.HTTPTimeout),
		market.IDX:    yahooSrc,
		market.US:     yahooSrc,
	}, store, cfg)

	switch mode {
	case "json":
		rep, code := build(loader, cfg.Market, raw, *refresh)
		if code != 0 {
			return code
		}
		b, err := json.MarshalIndent(rep, "", "  ")
		if err != nil {
			fmt.Fprintln(os.Stderr, "newchronos:", err)
			return 1
		}
		fmt.Println(string(b))
		return 0

	case "csv":
		rep, code := build(loader, cfg.Market, raw, *refresh)
		if code != 0 {
			return code
		}
		fmt.Print(render.CSV(rep))
		return 0

	case "plain":
		rep, code := build(loader, cfg.Market, raw, *refresh)
		if code != 0 {
			return code
		}
		var styles render.Styles
		if interactive && !noCol {
			styles = render.DefaultStyles(*theme != "light")
		}
		fmt.Println(render.String(rep, render.Options{
			Width:  outputWidth(),
			Styles: styles,
			ASCII:  *ascii,
		}))
		return 0

	default:
		themeName := *theme
		if themeName == "dark" && cfg.Theme != "" {
			themeName = cfg.Theme
		}
		opts := tui.Options{
			Theme:   themeName,
			NoColor: noCol,
			ASCII:   *ascii,
			Market:  cfg.Market,
			Symbols: cfg.Symbols,
			SymbolsByMarket: map[market.Market][]string{
				market.Crypto: cfg.SymbolsFor(market.Crypto),
				market.IDX:    cfg.SymbolsFor(market.IDX),
				market.US:     cfg.SymbolsFor(market.US),
			},
			Loader:     loader,
			Keys:       cfg.Keys,
			ConfigPath: *cfgPath,
			Profile:    cfg.Profile,
			ChartDays:  cfg.Active().ChartDays,
			CacheTTL:   cfg.Active().CacheTTL,
			CacheTTLs: map[market.Market]time.Duration{
				market.Crypto: cfg.Profiles["crypto"].CacheTTL,
				market.IDX:    cfg.Profiles["stock"].CacheTTL,
				market.US:     cfg.Profiles["us"].CacheTTL,
			},
		}
		if raw != "" {
			sym, err := market.ParseFor(cfg.Market, raw)
			if err != nil {
				fmt.Fprintln(os.Stderr, "newchronos:", err)
				return 1
			}
			opts.Symbols = []string{sym.Canonical()}
		}
		progOpts := []tea.ProgramOption{tea.WithAltScreen()}
		if *mouse {
			progOpts = append(progOpts, tea.WithMouseCellMotion())
		}
		// Sesi TUI memuat banyak tab paralel: penulisan cache
		// digabung (debounce), lalu di-flush sekali saat program
		// selesai. Mode CLI lain tetap simpan sinkron per fetch.
		loader.CoalesceCacheWrites = true
		p := tea.NewProgram(tui.New(opts), progOpts...)
		_, runErr := p.Run()
		if err := store.Flush(); err != nil {
			fmt.Fprintln(os.Stderr, "newchronos: simpan cache:", err)
		}
		if runErr != nil {
			fmt.Fprintln(os.Stderr, "newchronos:", runErr)
			return 1
		}
		return 0
	}
}

func build(loader *job.Loader, mkt market.Market, raw string, force bool) (report.Report, int) {
	if raw == "" {
		hint := "btc"
		if mkt == market.IDX {
			hint = "bbca"
		}
		fmt.Fprintf(os.Stderr, "newchronos: butuh simbol, mis. `newchronos %s --plain`\n", hint)
		return report.Report{}, 2
	}
	sym, err := market.ParseFor(mkt, raw)
	if err != nil {
		fmt.Fprintln(os.Stderr, "newchronos:", err)
		return report.Report{}, 1
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	rep, err := loader.Load(ctx, sym, force)
	if err != nil {
		// Ticker polos yang tidak ada di pasar sesi dicoba sekali sebagai
		// pasar lawan (mis. BBCA di sesi kripto -> saham BBCA.JK), supaya
		// perintah gratis seperti `newchronos bbca --plain` tetap berguna.
		if errors.Is(err, source.ErrNoData) && market.LooksBare(raw) {
			if alt, ok := market.Opposite(sym); ok {
				if altRep, altErr := loader.Load(ctx, alt, force); altErr == nil {
					altRep.Notes = append(altRep.Notes, fmt.Sprintf(
						"ticker polos %q tidak ada di pasar %s — dicoba sebagai %s", raw, sym.Market, alt.Canonical()))
					return altRep, 0
				}
			}
		}
		fmt.Fprintln(os.Stderr, "newchronos:", err)
		return report.Report{}, 1
	}
	return rep, 0
}

func usage(w *os.File) {
	fmt.Fprintf(w, `newchronos %s — peta teknikal satu simbol (kripto Indodax + saham IDX/US via Yahoo)

Pemakaian:
  newchronos [simbol]              buka TUI (default di TTY)
  newchronos BTC --plain           laporan teks untuk pipe/scrollback
  newchronos BBCA.JK --plain       saham IDX (Yahoo Finance, adjusted)
  newchronos --market idx BBCA     TUI saham lokal dengan ticker polos
  newchronos AAPL --market us      saham US/Yahoo universal dengan ticker polos
  newchronos BTC --json            laporan JSON
  newchronos BTC --csv             laporan CSV (siap dibuka di spreadsheet)
  newchronos mini BTC              alias --plain

Flag:
  --plain            cetak laporan polos
  --json             cetak laporan JSON
  --csv              cetak laporan CSV
  --market NAMA      crypto (default), idx saham lokal, atau us Yahoo universal
  --no-color         monokrom (menghormati NO_COLOR)
  --ascii            border/chart ASCII
  --theme NAMA       tema TUI (lihat --list-themes)
  --list-themes      cetak daftar tema
  --mouse            scroll roda mouse
  --symbol BTC       simbol (alternatif argumen posisional)
  --config PATH      file konfigurasi (default config.json, opsional)
  --cache PATH       timpa lokasi cache.json
  --refresh          paksa ambil ulang, abaikan cache segar
  --chart-days N     jumlah candle grafik harga (10..365, timpa config)
  --version          cetak versi
  --help             bantuan ini

Keybind TUI (default, bisa diganti lewat "keys" di config):
  ctrl+p             command palette / ganti tema
  ctrl+x             leader (n w b p r c e q, panah kiri/kanan)
  1 / 2 / 3          profil Crypto / IDX / US (ctrl+x p profil berikutnya)
  ?                  bantuan
  tab / shift+tab    tab simbol berikutnya / sebelumnya di profil aktif
  j k g G            scroll
`, version.Version)
}

// normalizeArgs memindahkan flag ke depan posisional, supaya bentuk alami
// `newchronos BTC --json` tetap bekerja (flag.Parse berhenti di argumen non-flag).
func normalizeArgs(argv []string) []string {
	boolFlags := map[string]bool{
		"--plain": true, "--json": true, "--csv": true, "--no-color": true,
		"--ascii": true, "--refresh": true, "--mouse": true,
		"--list-themes": true, "--version": true,
		"--help": true, "-h": true,
	}
	valueFlags := map[string]bool{
		"--theme": true, "--symbol": true, "--market": true,
		"--config": true, "--cache": true, "--chart-days": true,
	}

	var flags, pos []string
	for i := 0; i < len(argv); i++ {
		a := argv[i]
		switch {
		case a == "--":
			pos = append(pos, argv[i+1:]...)
			i = len(argv)
		case boolFlags[a]:
			flags = append(flags, a)
		case valueFlags[a]:
			flags = append(flags, a)
			if i+1 < len(argv) {
				flags = append(flags, argv[i+1])
				i++
			}
		case strings.HasPrefix(a, "--theme=") || strings.HasPrefix(a, "--symbol=") ||
			strings.HasPrefix(a, "--market=") || strings.HasPrefix(a, "--config=") ||
			strings.HasPrefix(a, "--cache=") || strings.HasPrefix(a, "--chart-days="):
			flags = append(flags, a)
		case strings.HasPrefix(a, "-") && a != "-":
			flags = append(flags, a)
		default:
			pos = append(pos, a)
		}
	}
	return append(flags, pos...)
}

func isTTY(f *os.File) bool {
	fi, err := f.Stat()
	if err != nil {
		return false
	}
	return fi.Mode()&os.ModeCharDevice != 0
}

func outputWidth() int {
	if s := os.Getenv("COLUMNS"); s != "" {
		if n, err := strconv.Atoi(s); err == nil && n > 0 {
			return n
		}
	}
	if isTTY(os.Stdout) {
		if w, _, err := term.GetSize(os.Stdout.Fd()); err == nil && w > 0 {
			return w
		}
	}
	return 100
}
