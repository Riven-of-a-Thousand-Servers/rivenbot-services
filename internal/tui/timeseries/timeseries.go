package timeseries

import (
	"time"

	tea "charm.land/bubbletea/v2"
)

var glyphs []rune = []rune{
	'▁', '▂', '▃', '▄', '▅', '▆', '▇', '█',
}

type DrawMsg any

type Model struct {
	Width, Height int
	Title         string

	max    int
	plane  [][]rune
	Source <-chan int

	refreshRate time.Duration
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	return m, nil
}

func (m Model) View() tea.View {
	var v tea.View
	return v
}
