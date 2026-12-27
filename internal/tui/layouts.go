package ui

type layout struct {
	PreviewKeymaps Dimension
	PreviewBanner  Dimension
	RecentFiles    Dimension
	CurrentFile    Dimension

	// Logs inner width and height is just both calculations
	// and substracting 2 to account for the borders of the panel
	// Used primarily to truncate large log lines and for displaying
	// logs from the [log.Ring] buffer
	Logs Dimension

	// These all belong to the bottom portion of the screen
	// hence why they're grouped like this
	RuntimeStats Dimension
}

type Dimension struct {
	Width, Height int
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
	logsInnerH := max(0, mainH-2)
	logsInnerW := max(0, logsW-2)
	previewBannerH := max(16, height-previewKeymapsH)

	return layout{
		CurrentFile: Dimension{
			Width:  currFileInnerW,
			Height: currFileInnerH,
		},
		PreviewKeymaps: Dimension{
			Height: previewKeymapsH,
		},
		PreviewBanner: Dimension{
			Height: previewBannerH,
		},
		RecentFiles: Dimension{
			Width:  currFileInnerW,
			Height: mainH,
		},
		Logs: Dimension{
			Width:  logsInnerW,
			Height: logsInnerH,
		},
	}
}
