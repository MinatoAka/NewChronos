package tui

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/MinatoAka/NewChronos/internal/market"
)

// TestMain menjaga suite TUI tetap hermetic terhadap config repo:
// config.json di root repo (../../config.json dari dir package ini)
// di-hash sebelum tes jalan dan dibandingkan setelahnya. Kalau ada
// tes yang menyentuh file itu, seluruh run gagal dengan pesan jelas
// — bukan diam-diam mengubah konfigurasi pengguna seperti dulu.
func TestMain(m *testing.M) {
	repoConfig := filepath.Join("..", "..", "config.json")
	before, had := hashFile(repoConfig)
	code := m.Run()
	if had {
		after, hadAfter := hashFile(repoConfig)
		if !hadAfter || after != before {
			fmt.Fprintf(os.Stderr, "tes TUI memutasi config repo (%s) — tulis config hanya ke file temp lewat ConfigPath/NoPersist\n", repoConfig)
			if code == 0 {
				code = 1
			}
		}
	}
	os.Exit(code)
}

func hashFile(path string) (string, bool) {
	b, err := os.ReadFile(path)
	if err != nil {
		return "", false
	}
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:]), true
}

// TestNoPersistSuppressesAllConfigWrites memastikan NoPersist menekan
// SEMUA jalur tulis config — bukan cuma buka/tutup tab, tapi juga
// chart days dan tema — walau ConfigPath terisi. Sebelumnya dua jalur
// terakhir hanya memeriksa ConfigPath kosong/tidak, jadi tes yang
// memasang NoPersist + ConfigPath asli tetap bisa menimpa file.
func TestNoPersistSuppressesAllConfigWrites(t *testing.T) {
	original := []byte(`{"market":"crypto","profile":"crypto","profiles":{"crypto":{"chart_days":90,"symbols":["BTC/IDR","ETH/IDR"]}}}` + "\n")
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, original, 0o644); err != nil {
		t.Fatal(err)
	}

	m := New(Options{
		NoColor:    true,
		Symbols:    []string{"BTC/IDR", "ETH/IDR"},
		ConfigPath: path,
		NoPersist:  true,
		Profile:    "crypto",
		Now:        func() time.Time { return fixed },
	})
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})

	// Chart days.
	m.setChartDays(120)

	// Tema (enter di picker menyimpan tema ke config).
	m.runCommand("theme")
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})

	// Buka simbol baru lalu tutup tabnya.
	xrp, err := market.Parse("XRP/IDR")
	if err != nil {
		t.Fatal(err)
	}
	m.openSymbol(xrp)
	m.closeTab()

	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(original) {
		t.Fatalf("NoPersist aktif tapi config berubah:\nsebelum:\n%s\nsesudah:\n%s", original, got)
	}
}
