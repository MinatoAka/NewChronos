package render

import "github.com/charmbracelet/lipgloss"

// DefaultStyles adalah palet laporan untuk mode plain berwarna.
// Palet UI (border, status bar, tab) tetap di package tui.
func DefaultStyles(dark bool) Styles {
	var text, muted, up, down, accent, warn string
	if dark {
		text, muted = "#C0CAF5", "#6B7280"
		up, down, accent, warn = "#9ECE6A", "#F7768E", "#7AA2F7", "#E0AF68"
	} else {
		text, muted = "#1F2430", "#6B7280"
		up, down, accent, warn = "#0E9F6E", "#D64545", "#2F6FEB", "#B45309"
	}
	return Styles{
		Enabled: true,
		Title:   lipgloss.NewStyle().Foreground(lipgloss.Color(text)).Bold(true),
		Dim:     lipgloss.NewStyle().Foreground(lipgloss.Color(muted)),
		Up:      lipgloss.NewStyle().Foreground(lipgloss.Color(up)),
		Down:    lipgloss.NewStyle().Foreground(lipgloss.Color(down)),
		Accent:  lipgloss.NewStyle().Foreground(lipgloss.Color(accent)),
		Warn:    lipgloss.NewStyle().Foreground(lipgloss.Color(warn)),
	}
}
