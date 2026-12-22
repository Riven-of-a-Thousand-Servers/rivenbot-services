package ui

import (
	"context"
	"fmt"
	"image/color"
	"strings"
	"time"

	"pgcr-processing-service/internal/cache"
	"pgcr-processing-service/internal/pubsub"
	"pgcr-processing-service/internal/telemetry"

	"charm.land/bubbles/v2/progress"
	"charm.land/bubbles/v2/spinner"
	"charm.land/bubbles/v2/table"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/dustin/go-humanize"
)

const (
	tuiRender = 270 * time.Millisecond
)

type state int

func (s state) String() string {
	switch s {
	case datasetRunning:
		return "running"
	case datasetPaused:
		return "paused"
	case datasetFinished:
		return "finished"
	case cacheWarming:
		return "cache warming"
	case databaseLoading:
		return "database setup"
	default:
		return "unknown"
	}
}

const (
	databaseLoading state = iota + 1
	cacheWarming
	datasetRunning
	datasetPaused
	datasetFinished
)

type MainPaneTickMsg time.Time

func mainTick() tea.Cmd {
	return tea.Tick(tuiRender, func(t time.Time) tea.Msg {
		return MainPaneTickMsg(t)
	})
}

type Model struct {
	snapshotter telemetry.Snapshotter

	tasks   []telemetry.TaskView
	gauges  []telemetry.GaugeView
	summary telemetry.Summary

	logs   []string
	state  state
	layout layout

	initSpinner    spinner.Model
	recentsTable   table.Model
	headerProgress progress.Model

	// Total terminal width and height
	width, height int
	cacheStage    string
	debug         bool

	cancelFunc context.CancelFunc
}

func NewModel(tracker telemetry.Snapshotter, cancelFunc context.CancelFunc, debug bool) Model {
	spinner := spinner.New(
		spinner.WithSpinner(spinner.Dot))

	return Model{
		snapshotter:    tracker,
		initSpinner:    spinner,
		headerProgress: progress.New(progress.WithDefaultBlend()),
		debug:          debug,

		state:        cacheWarming,
		recentsTable: newTable(),
		cancelFunc:   cancelFunc,
	}
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(mainTick(), m.initSpinner.Tick)
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.layout = computeMainLayout(msg.Width, msg.Height)
	case MainPaneTickMsg:
		if m.state == datasetRunning {
			m.tasks = m.snapshotter.SnapshotTasks()
			m.logs = m.snapshotter.SnapshotLogs(m.layout.logsInnerH)
			m.gauges = m.snapshotter.SnapshotGauges()
			m.summary = m.snapshotter.SnapshotSummary()
		}

		// TODO: There's a big problem here, there's no reliable way of
		// knowing whether the m.summary field is at its zero value
		// verus just without any data
		//
		// if m.summary.App.FilesDone >= m.summary.App.FilesTotal {
		// 	m.state = datasetFinished
		// }

		var progressPercent float64
		if m.summary.App.FilesTotal > 0 {
			progressPercent = float64(m.summary.App.FilesDone) / float64(m.summary.App.FilesTotal)
		}

		cmd := m.headerProgress.SetPercent(progressPercent)
		cmds = append(cmds, mainTick(), cmd)
	case tea.KeyPressMsg:
		switch msg.String() {
		case "n":
			if m.debug {
				cmds = append(cmds, func() tea.Msg {
					return GetNext()
				})
			}
		case "p":
			if m.debug {
				cmds = append(cmds, func() tea.Msg {
					return GetPrevious()
				})
			}
		case "q", "ctrl+c":
			m.cancelFunc()
			cmds = append(cmds, tea.Quit)
		}
	case progress.FrameMsg:
		var cmd tea.Cmd
		m.headerProgress, cmd = m.headerProgress.Update(msg)
		cmds = append(cmds, cmd)
	case spinner.TickMsg:
		var cmd tea.Cmd
		m.initSpinner, cmd = m.initSpinner.Update(msg)
		if m.state == cacheWarming {
			cmds = append(cmds, cmd)
		}
		// Cache warming events
	case pubsub.Event[cache.Event]:
		switch msg.Type {
		case pubsub.CacheStarted:
			m.state = cacheWarming
			m.cacheStage = "Initializing cache..."
			cmds = append(cmds, m.initSpinner.Tick) // Initialize spinner
		case pubsub.CacheLoading:
			m.cacheStage = fmt.Sprintf("Fetching %s", msg.Payload.CurrentDefinition.String())
		case pubsub.CacheFinished:
			// Cache warming finished, now moving to datasetProcessing
			m.cacheStage = fmt.Sprintf("Finished warming up the cache with %d entries", msg.Payload.Size)
			m.state = datasetRunning
		}
	}

	return m, tea.Batch(cmds...)
}

func (m Model) View() tea.View {
	// gaugePane := createPane(m.layout.gaugeW, m.layout.gaugeH)

	switch m.state {
	case cacheWarming:
		var v tea.View
		v.AltScreen = true

		banner := createPane(m.width, m.layout.previewBannerH)
		keymaps := createPane(m.width, m.layout.previewKeymapsH)

		bannerContent := banner.
			AlignHorizontal(lipgloss.Center).
			AlignVertical(lipgloss.Center).
			Render(fmt.Sprintf("%s\n\n%s %s", BackfillBanner, m.initSpinner.View(), m.cacheStage))

		if m.debug {
			// If debugging, add debugging key maps
			keymapsContent := keymaps.AlignHorizontal(lipgloss.Left).
				Render("n: Next Event • p: Previous Event • q: Quit")
			v.SetContent(lipgloss.JoinVertical(lipgloss.Left, bannerContent, keymapsContent))
			return v
		}

		v.SetContent(bannerContent)
		return v
	case datasetRunning:
		var v tea.View
		var rows []table.Row
		for _, task := range m.tasks {
			row := createRow(task)
			rows = append(rows, row)
		}

		m.recentsTable.SetRows(rows)

		logLines := make([]string, len(m.logs))
		for i, l := range m.logs {
			logLines[i] = ansi.Truncate(l, m.layout.logsInnerW, "...")
		}

		// var gaugeRows []string
		// for _, gauge := range m.gauges {
		// 	gaugeRows = append(gaugeRows, gaugeRow(gauge, 20, 10))
		// }
		//
		// var histogramRows []string
		// maxCount := telemetry.MaxCount(m.summary.Runtime.SchedLatencies)
		// for _, bucket := range m.summary.Runtime.SchedLatencies {
		// 	histogramRows = append(histogramRows, histogramRow(bucket, 6, 10, int(maxCount)))
		// }

		var res string

		logTitle := CPPurpleStyle.Render("log") + " " + CPGrayStyle.Render("all levels - Following")
		logPanel := paneWithTitle(logTitle, strings.Join(logLines, "\n"), m.layout.recentFilesW, m.layout.mainH, CaptuccinGray)

		currTask := m.tasks[len(m.tasks)-1] // hacky way to get current task
		currentFilePanel := paneWithTitle(currentFileTitle)
		mainContent := lipgloss.JoinHorizontal(lipgloss.Top,
			currentFilePanel,
			logPanel,
		)

		// bottom := lipgloss.JoinHorizontal(lipgloss.Bottom,
		// 	gaugePane.Width(m.layout.gaugeW).
		// 		Height(m.layout.gaugeH).
		// 		Render(strings.Join(gaugeRows, "\n")))

		res = lipgloss.JoinVertical(lipgloss.Left, mainContent /*, bottom */)
		res = lipgloss.JoinVertical(lipgloss.Left, m.Header(), res)

		v.Content = res
		v.AltScreen = true

		return v
	default:
	}
	v := tea.NewView("Unknown state for the dataset process. Exiting.")
	tea.Quit()
	return v
}

// Returns the stringified body of the header
func (m Model) Header() string {
	headerItems := createHeaderItems(
		formatHeaderItem("Files", fmt.Sprintf("%d/%d", m.summary.App.FilesDone, m.summary.App.FilesTotal)),
		formatHeaderItem("Elapsed", m.summary.App.Elapsed.Round(time.Second).String()),
		formatHeaderItem("Read Throughput", formatNumber(m.summary.App.ReadThroughput)+"ln/s"),
		formatHeaderItem("Inserted", formatNumber(float64(m.summary.App.LinesInserted))),
		formatHeaderItem("Skipped", formatNumber(float64(m.summary.App.LinesSkipped))),
		formatHeaderItem("Errored", formatNumber(float64(m.summary.App.LinesErrored))))
	stats := lipgloss.JoinHorizontal(lipgloss.Center, headerItems...)

	uiState := fmt.Sprintf("%s %s", dot, m.state.String())
	switch m.state {
	case datasetRunning:
		uiState = CPGreenStyle.Render(uiState)
	case datasetPaused:
		uiState = CPYellowStyle.Render(uiState)
	default:
		uiState = CPGrayStyle.Render(uiState)
	}

	// Make progress the same width as header items
	progress := lipgloss.JoinHorizontal(lipgloss.Center, lipgloss.NewStyle().MarginRight(2).Render(uiState), m.headerProgress.View())

	statsProgress := lipgloss.JoinVertical(lipgloss.Left, progress, stats)
	banner := lipgloss.NewStyle().MarginRight(5).Foreground(CaptuccinPurple).Render(miniBanner)
	header := lipgloss.JoinHorizontal(lipgloss.Center, banner, statsProgress)
	return lipgloss.NewStyle().Margin(0, 1).Render(header)
}

func (m Model) currentTask() string {
	// hacky but it works (for now)
	currTask := m.tasks[len(m.tasks)-1]
	eta := m.summary.App.ReadThroughput
	etaLine := currTask.Filename + strings.Repeat(m.layout.currentFileInnerW)
}

func createRow(task telemetry.TaskView) table.Row {
	percentDone := fmt.Sprintf("%.2f%%", (float64(task.LinesRead)/float64(task.LinesTotal))*100)
	linesRead := formatNumber(float64(task.LinesRead))
	bytesRead := humanize.Bytes(uint64(task.BytesRead))
	inserted := formatNumber(float64(task.Inserted))
	skipped := formatNumber(float64(task.Skipped))
	errored := formatNumber(float64(task.Errored))

	var params []string
	params = append(params, task.Filename)
	params = append(params, task.State.String())
	params = append(params, percentDone)
	params = append(params, linesRead)
	params = append(params, bytesRead)
	params = append(params, inserted)
	params = append(params, skipped)
	params = append(params, errored)

	return params
}

func newTable() table.Model {
	columns := []table.Column{
		{Title: PurpleStyle.Render("File"), Width: 24},
		{Title: PurpleStyle.Render("State"), Width: 10},
		{Title: PurpleStyle.Render("Progress"), Width: 10},
		{Title: PurpleStyle.Render("Lines Read"), Width: 10},
		{Title: PurpleStyle.Render("Bytes Read"), Width: 10},
		{Title: GreenStyle.Render("Inserted"), Width: 10},
		{Title: CoolBlueStyle.Render("Skipped"), Width: 10},
		{Title: RedStyle.Render("Errored"), Width: 10},
	}

	tbl := table.New(table.WithColumns(columns), table.WithHeight(12), table.WithWidth(200))
	s := table.DefaultStyles()
	s.Selected = lipgloss.NewStyle()
	s.Header.
		BorderStyle(lipgloss.InnerHalfBlockBorder()).
		BorderForeground(lipgloss.Color("240")).
		Bold(true)
	tbl.SetStyles(s)
	return tbl
}

func histogramRow(b telemetry.Bucket, nameW, barW, maxCount int) string {
	var name string
	nameStyle := lipgloss.NewStyle().Width(nameW)
	if b.Last {
		name = nameStyle.Render(">" + b.Upper.String())
	} else {
		name = nameStyle.Render("≤" + b.Upper.String())
	}

	bar := bar(int(b.Count), maxCount, barW)
	return name + " " + bar + " " + fmt.Sprint(b.Count)
}

func gaugeRow(g telemetry.GaugeView, nameW, barW int) string {
	name := lipgloss.NewStyle().Width(nameW).Render(g.Name)
	b := barStyle(g).Render(bar(g.Length, g.Cap, barW))
	nums := fmt.Sprintf(" %d/%d %s", g.Length, g.Cap, g.Unit)
	return name + " " + b + nums
}

func bar(cur, max, width int) string {
	if max <= 0 || width <= 0 {
		return strings.Repeat("░", max0(width))
	}
	filled := min(max0(cur*width/max), width)
	return strings.Repeat("▓", filled) + strings.Repeat("░", width-filled)
}

func barStyle(g telemetry.GaugeView) lipgloss.Style {
	if g.Cap <= 0 {
		return barOK
	}

	ratio := float64(g.Length) / float64(g.Cap)
	switch {
	case ratio >= 1.0:
		return barFull
	case ratio >= 0.8:
		return barWarn
	default:
		return barOK
	}
}

func createPane(width, height int) lipgloss.Style {
	return lipgloss.NewStyle().
		Width(width).
		Height(height).
		Border(lipgloss.RoundedBorder(), true).
		BorderTop(false).
		BorderForeground(lipgloss.Color("62")).
		AlignHorizontal(lipgloss.Left).
		AlignVertical(lipgloss.Center)
}

func paneWithTitle(title, body string, width, height int, color color.Color) string {
	line := lipgloss.NewStyle().Foreground(color)

	fill := max(0, width-lipgloss.Width(title)-5)
	top := line.Render("╭─ ") + title + line.Render(" "+strings.Repeat("─", fill)+"╮")

	box := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		PaddingLeft(1).
		BorderTop(false).
		BorderForeground(color).
		Width(width).
		Height(height).
		Render(body)

	return top + "\n" + box
}
