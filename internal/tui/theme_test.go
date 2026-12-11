package tui

import "testing"

func TestThemeRegistry(t *testing.T) {
	seen := map[string]bool{}
	for _, info := range Themes() {
		if info.Name == "" || info.Label == "" {
			t.Errorf("tema tanpa nama/label: %+v", info)
		}
		if seen[info.Name] {
			t.Errorf("nama tema duplikat: %q", info.Name)
		}
		seen[info.Name] = true

		th := NewTheme(info.Name, false, false)
		if th.Name != info.Name {
			t.Errorf("%s: Name = %q", info.Name, th.Name)
		}
		if info.Mono {
			if !th.NoColor {
				t.Errorf("%s: mono harus NoColor", info.Name)
			}
			continue
		}
		if th.NoColor || !th.Report.Enabled || th.Accent.GetForeground() == nil {
			t.Errorf("%s: style tidak terbangun", info.Name)
		}
	}
}

func TestThemeUnknownFallsBack(t *testing.T) {
	th := NewTheme("tidak-ada", false, false)
	if th.Name != "dark" || !th.Dark {
		t.Errorf("nama tak dikenal harus jatuh ke dark: %+v", th)
	}
}

func TestThemeNoColorWins(t *testing.T) {
	th := NewTheme("catppuccin", true, false)
	if !th.NoColor || th.Report.Enabled {
		t.Error("--no-color harus mematikan semua warna")
	}
}
