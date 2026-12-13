package render

import (
	"fmt"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestDonutUsesBrailleAndLabel(t *testing.T) {
	lines := Donut(80, 11, Options{})
	if len(lines) != 6 {
		t.Fatalf("tinggi donat = %d, mau 6", len(lines))
	}
	joined := strings.Join(lines, "\n")
	if !strings.Contains(joined, "80%") {
		t.Errorf("donat tanpa label persen:\n%s", joined)
	}
	braille := false
	for _, r := range joined {
		switch {
		case r == '\n' || r == ' ' || r == '%' || (r >= '0' && r <= '9'):
		case r >= 0x2800 && r <= 0x28FF:
			braille = true
		default:
			t.Errorf("karakter tak terduga %q", r)
		}
	}
	if !braille {
		t.Errorf("donat unicode harus memakai braille:\n%s", joined)
	}
	for i, ln := range lines {
		if got := ansi.StringWidth(ln); got != 11 {
			t.Errorf("baris %d lebarnya %d, mau 11", i, got)
		}
	}
}

func TestDonutClampsPercent(t *testing.T) {
	for _, pct := range []float64{-20, 0, 100, 250} {
		lines := Donut(pct, 9, Options{})
		if len(lines) == 0 {
			t.Fatalf("pct %.0f: donat kosong", pct)
		}
	}
	// 0% tidak boleh menggambar titik apa pun.
	if joined := strings.Join(Donut(0, 9, Options{}), ""); strings.TrimSpace(joined) != "0%" {
		t.Errorf("donat 0%% masih menggambar cincin: %q", joined)
	}
}

func TestDonutASCII(t *testing.T) {
	lines := Donut(50, 10, Options{ASCII: true})
	joined := strings.Join(lines, "\n")
	for _, r := range joined {
		if r > 127 {
			t.Fatalf("mode ASCII memuat karakter non-ASCII %q", r)
		}
	}
	if !strings.Contains(joined, "#") || !strings.Contains(joined, "-") {
		t.Errorf("bar ASCII harus memakai # dan -:\n%s", joined)
	}
	if !strings.Contains(joined, "50%") {
		t.Errorf("bar ASCII harus memuat label:\n%s", joined)
	}
}

func TestDonutNarrowWidth(t *testing.T) {
	// Lebar ekstrem tetap menghasilkan blok dengan lebar konsisten.
	for _, w := range []int{1, 3, 6, 40} {
		lines := Donut(72, w, Options{})
		if len(lines) == 0 {
			t.Fatalf("width %d: donat kosong", w)
		}
		want := ansi.StringWidth(lines[0])
		for i, ln := range lines {
			if got := ansi.StringWidth(ln); got != want {
				t.Errorf("width %d baris %d: %d kolom, mau %d", w, i, got, want)
			}
		}
	}
}

func TestSeasonGraphWithDonut(t *testing.T) {
	rep := dummy(t)
	o := Options{Width: 100}
	lines := o.seasonLines(rep, 100)
	joined := strings.Join(lines, "\n")
	if !strings.Contains(joined, "Paling konsisten") {
		t.Fatalf("blok insight hilang:\n%s", joined)
	}
	braille := false
	for _, r := range joined {
		if r >= 0x2800 && r <= 0x28FF {
			braille = true
		}
	}
	if !braille {
		t.Errorf("donat harus braille di mode unicode:\n%s", joined)
	}
	// Kolom win pindah ke gauge, jadi tabel tidak menulisnya lagi.
	if strings.Contains(joined, "win ") {
		t.Errorf("kolom win masih ada padahal gauge tampil:\n%s", joined)
	}
	if !strings.Contains(joined, "⣿") {
		t.Errorf("gauge winrate harus tampil:\n%s", joined)
	}
	// Bullet ringkasan selalu menulis persentase lengkap, baik donat
	// tampil maupun tidak.
	steady := fmt.Sprintf("(%.0f%%)", rep.Insight.SteadyWin)
	found := false
	for _, ln := range lines {
		if strings.Contains(ln, "Paling konsisten") && strings.Contains(ln, steady) {
			found = true
		}
	}
	if !found {
		t.Errorf("bullet Paling konsisten harus memuat winrate %s:\n%s", steady, joined)
	}
}

func TestWinGaugeCapsule(t *testing.T) {
	got := Options{}.winGauge(82, 6, 3)
	want := "⡇⡇⡇⡇⡇⣿⡀82%⢀⣿⣿⣿⣿⣿⡇"
	if got != want {
		t.Errorf("gauge unicode = %q, mau %q", got, want)
	}
	if w := ansi.StringWidth(got); w != 17 {
		t.Errorf("lebar gauge = %d, mau 17", w)
	}

	// Isian mengikuti persentase: 82% hampir penuh di kanan, kiri tipis.
	full := Options{}.winGauge(100, 6, 3)
	if !strings.Contains(full, "⡇⡇⡇⡇⡇⡇⡀100%⢀⣿⣿⣿⣿⣿⣿") {
		t.Errorf("gauge 100%% salah: %q", full)
	}
	low := Options{}.winGauge(20, 9, 3)
	if got := strings.Count(low, "⣿"); got != 9 {
		t.Errorf("gauge 20%% punya %d sel terisi, mau 9: %q", got, low)
	}
	if !strings.HasPrefix(low, "⡇⡇⣿") {
		t.Errorf("gauge 20%% sisi kalah harus tipis: %q", low)
	}

	ascii := Options{ASCII: true}.winGauge(82, 6, 3)
	if ascii != ".....-82%#####." {
		t.Errorf("gauge ascii = %q", ascii)
	}
	for _, r := range ascii {
		if r > 0x7F {
			t.Fatalf("gauge ascii memuat non-ASCII: %q", ascii)
		}
	}
}

func TestSeasonGraphHidden(t *testing.T) {
	rep := dummy(t)
	o := Options{Width: 100, HideSeasonGraph: true}
	lines := o.seasonLines(rep, 100)
	joined := strings.Join(lines, "\n")
	if !strings.Contains(joined, "Paling konsisten") {
		t.Fatalf("blok insight hilang:\n%s", joined)
	}
	for _, r := range joined {
		if r >= 0x2800 && r <= 0x28FF {
			t.Fatalf("HideSeasonGraph masih menggambar braille:\n%s", joined)
		}
	}
	if strings.Contains(joined, "⣿") || strings.Contains(joined, "⠂") {
		t.Errorf("grafik seasonality masih tampil:\n%s", joined)
	}
	// Tanpa grafik, tabel teks rata kolom dengan header dan kolom win.
	if !strings.Contains(joined, "bln") || !strings.Contains(joined, "win") {
		t.Errorf("tabel teks dengan kolom win harus muncul:\n%s", joined)
	}
	steady := fmt.Sprintf("(%.0f%%)", rep.Insight.SteadyWin)
	if !strings.Contains(joined, steady) {
		t.Errorf("bullet harus memuat winrate %s tanpa donat:\n%s", steady, joined)
	}
}

func TestSeasonDonutNeedsWidth(t *testing.T) {
	rep := dummy(t)
	// Di lebar sempit donat dilewati, winrate jatuh ke teks.
	joined := strings.Join(Options{Width: 36}.seasonLines(rep, 36), "\n")
	if !strings.Contains(joined, "Paling cuan") {
		t.Fatalf("insight harus tetap tampil di lebar sempit:\n%s", joined)
	}
	if !strings.Contains(joined, "win ") {
		t.Errorf("tanpa donat kolom win harus tampil:\n%s", joined)
	}
}
