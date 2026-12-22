package ui

type layout struct {
	// Preview screen calculations
	// P.S., the preview screen contains the giant banner
	// + some debugging keymaps if debugging is enabled
	previewKeymapsH, previewBannerH int

	// Main width for the files pane and logs pane
	// which are placed next to each other
	recentFilesH, recentFilesW int

	// Top Height for what would be considered the top-most
	// portion of the TUI which in this case is the current
	// file panel, the recent files panel and the logs panel
	mainH int

	// Current File panel inner width and height
	currentFileInnerH, currentFileInnerW int

	// Logs inner width and height is just both calculations
	// and substracting 2 to account for the borders of the panel
	// Used primarily to truncate large log lines and for displaying
	// logs from the [log.Ring] buffer
	logsInnerH, logsInnerW int

	// These all belong to the bottom portion of the screen
	// hence why they're grouped like this
	runtimeW, runtimeH, gaugeW, gaugeH int
}

// Computes all necessary widths and heights for
// all panels in the TUI based on the width and height
// of the current terminal
//
// Params should almost always be what bubbletea reports
// as the width and height of the terminal
func computeMainLayout(width, height int) layout {
	const (
		currFileH        = 7
		previewKeymapsH  = 3
		gaugeH, runtimeH = 7, 7
		footerH          = 1
		headerH          = 1
		minFilesW        = 118
	)

	// Height of the main components
	mainH := max(0, height-gaugeH-footerH-headerH-2)
	currFileInnerW := min(width, max(minFilesW, width*1/2))
	currFileInnerH := currFileH - 2
	logsW := width - currFileInnerW
	gaugeW := width * 1 / 2
	runtimeW := width - gaugeW
	logsInnerH := max(0, mainH-2)
	logsInnerW := max(0, logsW-2)
	previewBannerH := max(16, height-previewKeymapsH)

	return layout{
		currentFileInnerW: currFileInnerW,
		currentFileInnerH: currFileInnerH,
		previewKeymapsH:   previewKeymapsH,
		previewBannerH:    previewBannerH,
		recentFilesH:      currFileInnerW,
		recentFilesW:      logsW,
		mainH:             mainH,
		gaugeW:            gaugeW,
		gaugeH:            gaugeH,
		runtimeH:          runtimeH,
		runtimeW:          runtimeW,
		logsInnerH:        logsInnerH,
		logsInnerW:        logsInnerW,
	}
}
