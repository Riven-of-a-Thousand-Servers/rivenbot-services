package ui

type layout struct {
	PreviewKeymaps Dimension
	PreviewBanner  Dimension
	RecentFiles    Dimension
	CurrentTask    Dimension
	RuntimeStats   Dimension
	Logs           DimensionWithInner
}

type DimensionWithInner struct {
	Dimension
	InnerHeight, InnerWidth int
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
func calculateLayout(width, height int) layout {
	const (
		previewKeymapsHeight       = 3
		currentTaskHeight          = 7
		gaugeHeight, runtimeHeight = 7, 7
		footerHeight, headerHeight = 1, 1
		recentFilesWidth           = 118
	)

	l := layout{}

	leftHeight := max(0, height-gaugeHeight-footerHeight-headerHeight-2)

	// Both current task and logs have the same height
	l.CurrentTask.Width = min(width, max(recentFilesWidth, width*5/9))
	l.CurrentTask.Height = currentTaskHeight

	l.Logs.Width = width - l.CurrentTask.Width
	l.Logs.Height = leftHeight

	l.RecentFiles.Width = l.CurrentTask.Width
	l.RecentFiles.Height = leftHeight - currentTaskHeight - 1

	// Account for the extra padding from [paneWithTitle]
	l.Logs.InnerHeight = max(0, l.Logs.Height-2)
	l.Logs.InnerWidth = max(0, l.Logs.Width-3)

	l.PreviewBanner.Height = max(16, height-previewKeymapsHeight)
	l.PreviewKeymaps.Height = previewKeymapsHeight

	return l
}
