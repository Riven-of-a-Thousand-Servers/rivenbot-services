package ui

import "charm.land/lipgloss/v2"

var dot = "◉"

var (
	CoolBlue        = lipgloss.Color("#7DCFFF")
	Purple          = lipgloss.Color("#BB9AF7")
	Pink            = lipgloss.Color("#FF87D7")
	Green           = lipgloss.Color("#9ECE6A")
	Red             = lipgloss.Color("#F7768E")
	Neutral         = lipgloss.Color("#565F89")
	CaptuccinPurple = lipgloss.Color("#bb9af7")
	CaptuccinGray   = lipgloss.Color("#414868")
	CatpuccinBase   = lipgloss.Color("#eff1f5")
	CatpuccinGreen  = lipgloss.Color("#a6d189")
	CaptuccinYellow = lipgloss.Color("#df8e1d")
)

var (
	NeutralStyle  = lipgloss.NewStyle().Foreground(Neutral)
	PurpleStyle   = lipgloss.NewStyle().Foreground(Purple)
	PinkStyle     = lipgloss.NewStyle().Foreground(Pink)
	GreenStyle    = lipgloss.NewStyle().Foreground(Green)
	RedStyle      = lipgloss.NewStyle().Foreground(Red)
	CoolBlueStyle = lipgloss.NewStyle().Foreground(CoolBlue)
	CPPurpleStyle = lipgloss.NewStyle().Foreground(CaptuccinPurple)
	CPGrayStyle   = lipgloss.NewStyle().Foreground(CaptuccinGray)
	CPBaseStyle   = lipgloss.NewStyle().Foreground(CatpuccinBase)
	CPGreenStyle  = lipgloss.NewStyle().Foreground(CatpuccinGreen)
	CPYellowStyle = lipgloss.NewStyle().Foreground(CaptuccinYellow)
)

var (
	barOK   = lipgloss.NewStyle().Foreground(lipgloss.Color("#9ECE6A"))
	barWarn = lipgloss.NewStyle().Foreground(lipgloss.Color("#E0AF68"))
	barFull = lipgloss.NewStyle().Foreground(lipgloss.Color("#F7768E"))
)
