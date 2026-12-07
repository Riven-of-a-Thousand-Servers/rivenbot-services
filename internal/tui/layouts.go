package ui

// TODO: What do I wanna see from just one file?
// 1. Each individual line...and if it failed or not
type singleRunLayout struct {
	filesW, logsW int
}

type runLayout struct {
	// Main width for the files pane and logs pane
	// which are placed next to each other
	filesW, logsW int

	//
	logsInnerH int
	logsInnerW int
	topH       int
	runtimeW   int
	runtimeH   int
	gaugeW     int
	gaugeH     int
}

func computeMainLayout(width, height int) runLayout {
	const (
		gaugeH, runtimeH = 7, 7
		footerH          = 1
		headerH          = 1
		minFiles         = 118
	)

	topH := max(0, height-gaugeH-footerH-headerH-2)
	filesW := min(width, max(minFiles, width*1/2))
	logsW := width - filesW
	gaugeW := width * 1 / 2
	runtimeW := width - gaugeW
	logsInnerH := max(0, topH-2)
	logsInnerW := max(0, logsW-2)

	return runLayout{
		filesW:     filesW,
		logsW:      logsW,
		topH:       topH,
		gaugeW:     gaugeW,
		gaugeH:     gaugeH,
		runtimeH:   runtimeH,
		runtimeW:   runtimeW,
		logsInnerH: logsInnerH,
		logsInnerW: logsInnerW,
	}
}
