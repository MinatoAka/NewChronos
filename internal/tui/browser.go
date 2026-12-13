package tui

import (
	"context"
	"fmt"
	"os/exec"
	"runtime"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

// saweriaURL adalah halaman dukungan/traktir kopi resmi pengembang,
// sama dengan badge "Support Saweria" di README.
const saweriaURL = "https://saweria.co/AKaAturDompet"

// browserOpenMsg membawa hasil percobaan membuka URL di browser supaya
// sukses/gagalnya bisa disampaikan lewat flash, bukan dibiarkan senyap.
type browserOpenMsg struct {
	url string
	err error
}

// openSaweriaCmd membuka halaman Saweria di browser lewat perintah
// pembuka URL sesuai platform. Perintahnya dijalankan Bubble Tea di
// goroutine sendiri, jadi TUI tidak membeku menunggu browser.
func openSaweriaCmd() tea.Cmd {
	return func() tea.Msg {
		return browserOpenMsg{url: saweriaURL, err: openBrowser(saweriaURL)}
	}
}

// openBrowser menjalankan perintah pembuka URL terpilih dengan timeout,
// supaya browser yang macet tidak menggantung perintah palette selamanya.
func openBrowser(url string) error {
	name, args, err := browserOpener(url)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	return exec.CommandContext(ctx, name, args...).Run()
}

// browserOpener memilih perintah pembuka URL per platform: open di
// macOS, rundll32 di Windows, lalu xdg-open dan termux-open-url di
// Linux/Android-Termux (yang terakhir hanya dipakai bila terpasang).
func browserOpener(url string) (string, []string, error) {
	switch runtime.GOOS {
	case "darwin":
		return "open", []string{url}, nil
	case "windows":
		return "rundll32", []string{"url.dll,FileProtocolHandler", url}, nil
	default:
		for _, name := range []string{"xdg-open", "termux-open-url"} {
			if _, err := exec.LookPath(name); err == nil {
				return name, []string{url}, nil
			}
		}
		return "", nil, fmt.Errorf("tidak ada perintah pembuka URL (xdg-open/termux-open-url)")
	}
}
