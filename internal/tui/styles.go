package ui

import (
	"strings"

	"charm.land/lipgloss/v2"
)

var (
	barOK   = lipgloss.NewStyle().Foreground(lipgloss.Color("#9ECE6A"))
	barWarn = lipgloss.NewStyle().Foreground(lipgloss.Color("#E0AF68"))
	barFull = lipgloss.NewStyle().Foreground(lipgloss.Color("#F7768E"))
)

func gradientTitle(text string) string {
	runes := []rune(text)
	colors := lipgloss.Blend1D(len(runes), lipgloss.Color("#7D56F4"), lipgloss.Color("#FF6AC1"))

	var b strings.Builder
	for i, r := range runes {
		b.WriteString(lipgloss.NewStyle().
			Foreground(colors[i]).
			Bold(true).
			Render(string(r)))
	}
	return b.String()
}
