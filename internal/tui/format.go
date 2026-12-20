package ui

import (
	"math"
	"strconv"
	"strings"

	"charm.land/lipgloss/v2"
)

var (
	marginSize           = 7
	headerItemStyle      = lipgloss.NewStyle().Margin(0, marginSize, 0)
	firstHeaderItemStyle = lipgloss.NewStyle().Margin(0, marginSize, 0, 0)
	lastHeaderItemStyle  = lipgloss.NewStyle().Margin(0, 0, 0, marginSize)
)

func createHeaderItems(items ...string) []string {
	var headerItems []string
	for i, item := range items {
		switch i {
		case 0:
			headerItems = append(headerItems, firstHeaderItemStyle.Render(item))
		case len(items) - 1:
			headerItems = append(headerItems, lastHeaderItemStyle.Render(item))
		default:
			headerItems = append(headerItems, headerItemStyle.Render(item))
		}
	}

	return headerItems
}

// Format header item takes label and value and joins them vertically
// applying the respective colors for each iem
func formatHeaderItem(label, value string) string {
	return lipgloss.JoinVertical(lipgloss.Left, CPGrayStyle.Render(label), NeutralStyle.Render(value))
}

func formatNumber(in float64) string {
	abs := math.Abs(in)
	switch {
	case abs >= 1e9:
		return trimFloat(in/1e9) + "B"
	case abs >= 1e6:
		return trimFloat(in/1e6) + "M"
	case abs >= 1e3:
		return trimFloat(in/1e3) + "K"
	}
	return trimFloat(in)
}

func trimFloat(f float64) string {
	return strings.TrimSuffix(strconv.FormatFloat(f, 'f', 1, 64), ".0")
}

func max0(n int) int {
	return max(0, n)
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n-3] + "..."
}
