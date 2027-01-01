package ui

import (
	"os"

	"charm.land/lipgloss/v2"
)

type colorTheme struct {
	Highlight           lipgloss.Style
	Warning             lipgloss.Style
	Failure             lipgloss.Style
	Success             lipgloss.Style
	Secondary           lipgloss.Style
	Divider             lipgloss.Style
	SelectionBackground string
	Mascot              lipgloss.Style
}

func newColorTheme(highlight, warning, failure, success, secondary, selectionBackground, mascot string) colorTheme {
	return colorTheme{
		Highlight:           lipgloss.NewStyle().Foreground(lipgloss.Color(highlight)),
		Warning:             lipgloss.NewStyle().Foreground(lipgloss.Color(warning)),
		Failure:             lipgloss.NewStyle().Foreground(lipgloss.Color(failure)),
		Success:             lipgloss.NewStyle().Foreground(lipgloss.Color(success)),
		Secondary:           lipgloss.NewStyle().Foreground(lipgloss.Color(secondary)),
		Divider:             lipgloss.NewStyle().Foreground(lipgloss.Color("#33405C")),
		SelectionBackground: selectionBackground,
		Mascot:              lipgloss.NewStyle().Foreground(lipgloss.Color(mascot)),
	}
}

var darkTheme = newColorTheme("#2DD4BF", "#F0C674", "#F87171", "#86EFAC", "#8A94A8", "#1A2440", "#E6EAF2")
var lightTheme = newColorTheme("#0F766E", "#8A5A00", "#C2362B", "#166534", "#4A566E", "#DCE3EA", "#14213D")
var boldStyle = lipgloss.NewStyle().Bold(true)

func themed(style lipgloss.Style, text string) string {
	if os.Getenv("NO_COLOR") != "" {
		return text
	}
	return style.Render(text)
}

func bold(text string) string {
	return boldStyle.Render(text)
}

func selectedThemed(theme colorTheme, style lipgloss.Style, selected bool, text string) string {
	if os.Getenv("NO_COLOR") != "" {
		return text
	}
	if selected {
		style = style.Background(lipgloss.Color(theme.SelectionBackground))
	}
	return style.Render(text)
}

func selectedTitle(theme colorTheme, selected bool, text string) string {
	if selected && os.Getenv("NO_COLOR") != "" {
		return bold(text)
	}
	return selectedThemed(theme, boldStyle, selected, text)
}
