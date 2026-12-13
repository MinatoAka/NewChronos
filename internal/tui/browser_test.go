package tui

import (
	"errors"
	"runtime"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/MinatoAka/NewChronos/internal/keymap"
)

// TestSaweriaInPalette memastikan item traktir kopi ada di katalog
// palette dengan label "Supported (Traktir Kopi)" dan tetap bisa
// ditemukan lewat filter "saweria" (id) maupun "kopi" (label).
func TestSaweriaInPalette(t *testing.T) {
	found := false
	for _, it := range paletteItems(keymap.Default()) {
		if it.id == "saweria" {
			found = true
			if it.label != "Supported (Traktir Kopi)" {
				t.Errorf("label saweria = %q, mau %q", it.label, "Supported (Traktir Kopi)")
			}
		}
	}
	if !found {
		t.Fatal("item saweria tidak ada di palette")
	}
	if saweriaURL != "https://saweria.co/AKaAturDompet" {
		t.Errorf("saweriaURL = %q, mau URL resmi AKaAturDompet", saweriaURL)
	}
}

// TestSaweriaCommandOpensBrowserViaPalette menjalankan item dari
// palette seperti pengguna: enter menutup palette dan mengembalikan
// command pembuka browser. Command-nya sendiri tidak dieksekusi di
// tes supaya tidak benar-benar membuka browser di mesin pengembang/CI.
func TestSaweriaCommandOpensBrowserViaPalette(t *testing.T) {
	m := newTest(100, 30)
	m.Update(tea.KeyMsg{Type: tea.KeyCtrlP})
	for _, r := range "saweria" {
		m.Update(runes(string(r)))
	}
	if len(m.pal.filtered) != 1 || m.pal.filtered[0].id != "saweria" {
		t.Fatalf("filter saweria = %+v, mau tepat item saweria", m.pal.filtered)
	}
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m.pal.open {
		t.Error("enter harus menutup palette")
	}
	if cmd == nil {
		t.Fatal("enter pada saweria harus mengembalikan command pembuka browser")
	}
	if got := m.runCommand("saweria"); got == nil {
		t.Error("runCommand(saweria) harus mengembalikan command, bukan nil")
	}
}

// TestBrowserOpenerPerPlatform memeriksa pilihan perintah pembuka URL
// per sistem operasi tanpa menjalankannya. Di Linux perintahnya boleh
// tidak ada sama sekali (CI tanpa xdg-open); itu bukan kegagalan tes,
// tapi pesannya harus menjelaskan perintah yang dicari.
func TestBrowserOpenerPerPlatform(t *testing.T) {
	name, args, err := browserOpener(saweriaURL)
	switch runtime.GOOS {
	case "darwin":
		if err != nil || name != "open" || len(args) != 1 || args[0] != saweriaURL {
			t.Errorf("opener darwin = %q %v err=%v", name, args, err)
		}
	case "windows":
		if err != nil || name != "rundll32" || len(args) != 2 || args[1] != saweriaURL {
			t.Errorf("opener windows = %q %v err=%v", name, args, err)
		}
	default:
		if err != nil {
			if !strings.Contains(err.Error(), "xdg-open") {
				t.Errorf("error tanpa opener harus menyebut xdg-open: %v", err)
			}
			return
		}
		if name != "xdg-open" && name != "termux-open-url" {
			t.Errorf("opener linux tak dikenal: %q", name)
		}
		if len(args) != 1 || args[0] != saweriaURL {
			t.Errorf("args opener linux = %v, mau tepat URL", args)
		}
	}
}

// TestBrowserOpenMsgFlashes memastikan hasil buka browser terlihat di
// UI: sukses sebagai info, gagal sebagai error — tidak senyap.
func TestBrowserOpenMsgFlashes(t *testing.T) {
	m := newTest(100, 30)
	m.Update(browserOpenMsg{url: saweriaURL})
	if m.flashErr || !strings.Contains(m.flash, "Saweria") {
		t.Errorf("sukses membuka harus flash info Saweria, dapat %q err=%v", m.flash, m.flashErr)
	}
	m.Update(browserOpenMsg{url: saweriaURL, err: errors.New("boom")})
	if !m.flashErr || !strings.Contains(m.flash, "gagal membuka browser") {
		t.Errorf("gagal membuka harus flash error, dapat %q err=%v", m.flash, m.flashErr)
	}
}
