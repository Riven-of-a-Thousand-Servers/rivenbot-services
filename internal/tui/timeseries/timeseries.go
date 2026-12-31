package timeseries

import (
	"fmt"
	"strings"
	"time"

	"pgcr-processing-service/internal/log"

	tea "charm.land/bubbletea/v2"
)

var glyphs []rune = []rune{
	'▁', '▂', '▃', '▄', '▅', '▆', '▇', '█',
}

type DatapointBucket struct {
	startTime time.Time
	endTime   time.Time
	values    []int
}

type Model struct {
	width, height int
	title         string
	source        <-chan int

	max   int
	plane [][]rune

	// The number of buckets are directly proportional to the
	// amount of space that we need to aggregate datapoints in
	// Example:
	// Width of the graph being 30 units
	// Window to show of the latest 5 minutes
	//
	// TODO: Figure this out
	// Each bucket should then be a good proportion of those 30
	// units displaying equally porportional segments of data
	// 300 seconds / 30 units = 10 seconds worth of data in each bucket
	buckets log.Ring[DatapointBucket]

	refresh time.Duration
}

type Opt func(*Model)

func WithWidth(width int) Opt {
	return func(m *Model) {
		m.width = width
	}
}

func WithHeight(height int) Opt {
	return func(m *Model) {
		m.height = height
	}
}

func WithTitle(title string) Opt {
	return func(m *Model) {
		m.title = title
	}
}

func NewModel(src <-chan int, opts ...Opt) (*Model, error) {
	m := &Model{
		source: src,
	}

	for _, opt := range opts {
		opt(m)
	}

	if strings.TrimSpace(m.title) == "" {
		return nil, fmt.Errorf("timeseries title cannot be empty")
	}

	if m.width <= 0 {
		return nil, fmt.Errorf("width has to be greater than 0")
	}

	if m.height <= 0 {
		return nil, fmt.Errorf("height has to be greater than 0")
	}

	return m, nil
}

func (m *Model) Init() tea.Cmd {
	return nil
}

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	return m, nil
}

func (m *Model) View() tea.View {
	var v tea.View
	return v
}
