package timeseries

import (
	"time"

	"pgcr-processing-service/internal/log"

	tea "charm.land/bubbletea/v2"
)

const (
	defaultWidth     = 40
	defaultHeight    = 8
	defaultTitle     = ""
	defaultReducer   = Max
	defaultBucketDur = time.Second
	defaultWindow    = time.Duration(2 * time.Minute)
	defaultSample    = time.Duration(250 * time.Millisecond)
	defaultRefresh   = time.Duration(1 * time.Second)
)

var glyphs []rune = []rune{
	'▁', '▂', '▃', '▄', '▅', '▆', '▇', '█',
}

var steps = []time.Duration{
	500 * time.Millisecond, time.Second, 5 * time.Second, 10 * time.Second,
	30 * time.Second, 1 * time.Minute,
}

type Model struct {
	width, height int
	title         string
	source        <-chan int
	done          <-chan struct{}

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
	buckets   *log.Ring[DataBucket]
	current   *DataBucket
	bucketDur time.Duration

	refresh time.Duration
	sample  time.Duration

	// window is how much history the graph shows
	window time.Duration

	reducer Reducer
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

func WithRefreshRate(refresh time.Duration) Opt {
	return func(m *Model) {
		m.refresh = refresh
	}
}

func WithHistoryWindow(window time.Duration) Opt {
	return func(m *Model) {
		m.window = window
	}
}

func NewModel(src <-chan int, opts ...Opt) Model {
	m := Model{
		width:     defaultWidth,
		height:    defaultHeight,
		title:     defaultTitle,
		refresh:   defaultRefresh,
		window:    defaultWindow,
		sample:    defaultSample,
		reducer:   defaultReducer,
		bucketDur: defaultBucketDur,
		buckets:   log.NewRing[DataBucket](defaultWidth),

		source: src,
	}

	for _, opt := range opts {
		opt(&m)
	}

	return m
}

type valueMsg int

func waitForValue(src <-chan int) tea.Cmd {
	return func() tea.Msg {
		value, ok := <-src
		if !ok {
			return nil
		}

		return valueMsg(value)
	}
}

type tickMsg time.Time

func tick(d time.Duration) tea.Cmd {
	return tea.Tick(d, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(waitForValue(m.source), tick(m.bucketDur))
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.bucketDur = bucketWidth(m.window, m.width)
	case tickMsg:
		now := time.Now()
		m.current = &DataBucket{
			buckerDur: now.Add(m.bucketDur),
		}
		return m, tick(m.bucketDur)
	case valueMsg:
		now := time.Now()
		m.current.values = append(m.current.values, BucketEntry{
			timestamp: now,
			val:       int(msg),
		})
	}
	return m, nil
}

func (m Model) View() tea.View {
	var v tea.View
	return v
}

func bucketWidth(window time.Duration, column int) time.Duration {
	for _, s := range steps {
		if s*time.Duration(column) >= window {
			return s
		}
	}

	return steps[len(steps)-1]
}
