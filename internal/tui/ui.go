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

	recentTasks []telemetry.TaskView
	gauges      []telemetry.GaugeView
	summary     telemetry.Summary

	logs   []string
	state  state
	layout layout

	initSpinner         spinner.Model
	recentsTable        table.Model
	overallProgress     progress.Model
	currentFileProgress progress.Model

	width, height int
	cacheStage    string
	debug         bool

	cancelFunc context.CancelFunc
}

func NewModel(tracker telemetry.Snapshotter, cancelFunc context.CancelFunc, debug bool) Model {
	spinner := spinner.New(
		spinner.WithSpinner(spinner.Dot))

	return Model{
		snapshotter:         tracker,
		initSpinner:         spinner,
		overallProgress:     progress.New(progress.WithDefaultBlend()),
		currentFileProgress: progress.New(progress.WithDefaultBlend()),
		debug:               debug,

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
		m.layout = calculateLayout(msg.Width, msg.Height)
	case MainPaneTickMsg:
		if m.state == datasetRunning {
			m.recentTasks = m.snapshotter.SnapshotRecentTasks()
			m.logs = m.snapshotter.SnapshotLogs(m.layout.Logs.InnerHeight)
			m.gauges = m.snapshotter.SnapshotGauges()
			m.summary = m.snapshotter.SnapshotSummary()
		}

		app := m.summary.App
		var overallProgPercent float64
		if app.FilesTotal > 0 {
			overallProgPercent = float64(app.FilesDone) / float64(app.FilesTotal)
		}

		var currProgPercent float64
		if app.Current.LinesTotal != 0 {
			current := app.Current
			total := float64(current.Inserted) + float64(current.Skipped) + float64(current.Errored)
			currProgPercent = total / float64(current.LinesTotal)
		}

		currProgCmd := m.currentFileProgress.SetPercent(currProgPercent)
		progCmd := m.overallProgress.SetPercent(overallProgPercent)
		tickCmd := mainTick()

		cmds = append(cmds, tickCmd, progCmd, currProgCmd)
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
		var c1, c2 tea.Cmd
		m.overallProgress, c1 = m.overallProgress.Update(msg)
		m.currentFileProgress, c2 = m.currentFileProgress.Update(msg)
		cmds = append(cmds, c1, c2)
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

		banner := createPane(m.width, m.layout.PreviewBanner.Height)
		keymaps := createPane(m.width, m.layout.PreviewKeymaps.Height)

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
		for _, task := range m.recentTasks {
			row := createRow(task)
			rows = append(rows, row)
		}

		m.recentsTable.SetRows(rows)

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

		var body string

		logTitle := CPPurpleStyle.Render("log") + " " + CPGrayStyle.Render("all levels - Following")
		logPanel := paneWithTitle(logTitle, m.makeLogLines(),
			m.layout.Logs.Width,
			m.layout.Logs.Height,
			CatpuccinGray)

		currentTaskTitle := CPPurpleStyle.Render("Current File")
		currentTaskPane := paneWithTitle(currentTaskTitle,
			m.currentTaskBody(),
			m.layout.CurrentTask.Width,
			m.layout.CurrentTask.Height,
			CatpuccinGray)

		recentFilesTitle := CPPurpleStyle.Render("Recent Files")
		recentFilesPane := paneWithTitle(recentFilesTitle,
			m.generateFiles(),
			m.layout.RecentFiles.Width,
			m.layout.RecentFiles.Height,
			CatpuccinGray,
		)

		currentRecent := lipgloss.JoinVertical(lipgloss.Left, currentTaskPane, recentFilesPane)

		mainContent := lipgloss.JoinHorizontal(lipgloss.Top,
			currentRecent,
			logPanel,
		)

		// bottom := lipgloss.JoinHorizontal(lipgloss.Bottom,
		// 	gaugePane.Width(m.layout.gaugeW).
		// 		Height(m.layout.gaugeH).
		// 		Render(strings.Join(gaugeRows, "\n")))

		body = lipgloss.JoinVertical(lipgloss.Left, mainContent)
		body = lipgloss.JoinVertical(lipgloss.Left, m.generateHeader(), body)

		v.Content = body
		v.AltScreen = true

		return v
	default:
	}
	v := tea.NewView("Unknown state for the dataset process. Exiting.")
	tea.Quit()
	return v
}

func (m Model) generateFiles() string {
	return m.recentsTable.View()
}

func (m Model) currentTaskBody() string {
	// -4 in width to account for:
	// 1) two for the border around the pane
	// 2) one for the left padding
	innerWidth := m.layout.CurrentTask.Width - 4

	boldStyle := CPBaseStyle.Bold(true)

	curr := m.summary.App.Current

	filename := boldStyle.Render(curr.Filename)
	currRemaining := NeutralStyle.Render(etaText(m.summary.App.FileRemaining))
	width := innerWidth - lipgloss.Width(filename) - lipgloss.Width(currRemaining)
	gap := strings.Repeat(" ", max(0, width))

	header := filename + gap + currRemaining

	detailsTop := m.generateTaskDetails(
		WithArg("Read", curr.BytesRead),
		WithArg("Lines", curr.LinesDone),
		WithArg("Rate", 0))

	detailsBot := m.generateTaskDetails(
		WithArg("Inserted", curr.Inserted),
		WithArg("Skipped", curr.Skipped),
		WithArg("Errored", curr.Errored),
	)

	details := lipgloss.JoinVertical(lipgloss.Left, detailsTop, detailsBot)

	return lipgloss.JoinVertical(lipgloss.Left,
		header,
		m.currentFileProgress.View(),
		"\n",
		details,
	)
}

type TaskArg struct {
	key string
	val any
}

func WithArg(key string, val any) TaskArg {
	return TaskArg{
		key: key,
		val: val,
	}
}

func (m Model) generateTaskDetails(args ...TaskArg) string {
	var builder strings.Builder
	for i, taskArg := range args {
		if i != 0 {
			builder.WriteString("   ")
		}
		builder.WriteString(taskCell(taskArg.key, taskArg.val))
	}

	return builder.String()
}

func taskCell(label string, value any) string {
	var (
		labelStyle = lipgloss.NewStyle().Width(12).Faint(true)
		valueStyle = lipgloss.NewStyle().Width(10)
	)

	return labelStyle.Render(label) + valueStyle.Render(fmt.Sprint(value))
}

func etaText(estimate telemetry.Estimate) string {
	if !estimate.Known {
		return "-"
	}

	return "~" + formatDuration(estimate.D) + " left"
}

// makeLogLines generates the log lines from the [telemetry.Tracker]'s ring buffer
// and joins them by new line characters
func (m Model) makeLogLines() string {
	logLines := make([]string, len(m.logs))
	for i, l := range m.logs {
		logLines[i] = ansi.Truncate(l, m.layout.Logs.InnerWidth, "...")
	}
	return strings.Join(logLines, "\n")
}

func formatDuration(d time.Duration) string {
	secs := int(d.Round(time.Second).Seconds())
	switch {
	case secs <= 0:
		return "0s"
	case secs < 60:
		return fmt.Sprintf("%ds", secs)
	case secs < 3600:
		return fmt.Sprintf("%dm%02ds", secs/60, secs%60)
	case secs < 86400:
		return fmt.Sprintf("%dh%02dm", secs/3600, secs%3600/60)
	default:
		return fmt.Sprintf("%dd%02dh", secs/86400, secs%86400/3600)
	}
}

// generateHeader generates the header based on the app stats returned from the most
// recent snapshot generated by the [telemetry.Tracker]
func (m Model) generateHeader() string {
	headerItems := createHeaderItems(
		formatHeaderItem("Files", fmt.Sprintf("%d/%d", m.summary.App.FilesDone, m.summary.App.FilesTotal)),
		formatHeaderItem("Elapsed", m.summary.App.Elapsed.Round(time.Second).String()),
		formatHeaderItem("Remaining", etaText(m.summary.App.Remaining)),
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
	progress := lipgloss.JoinHorizontal(lipgloss.Center, lipgloss.NewStyle().MarginRight(2).Render(uiState), m.overallProgress.View())

	statsProgress := lipgloss.JoinVertical(lipgloss.Left, progress, stats)
	banner := lipgloss.NewStyle().MarginRight(5).Foreground(CaptuccinPurple).Render(miniBanner)
	header := lipgloss.JoinHorizontal(lipgloss.Center, banner, statsProgress)
	return lipgloss.NewStyle().Margin(0, 1, 1).Render(header)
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
