package ui

import "charm.land/lipgloss/v2"
import "os"

const (
	highlightHex = "#2DD4BF"
	warningHex   = "#F0C674"
	failureHex   = "#F87171"
	successHex   = "#86EFAC"
	secondaryHex = "#8A94A8"
)

var theme = struct {
	Highlight lipgloss.Style
	Warning   lipgloss.Style
	Failure   lipgloss.Style
	Success   lipgloss.Style
	Secondary lipgloss.Style
	Bold      lipgloss.Style
}{
	Highlight: lipgloss.NewStyle().Foreground(lipgloss.Color(highlightHex)),
	Warning:   lipgloss.NewStyle().Foreground(lipgloss.Color(warningHex)),
	Failure:   lipgloss.NewStyle().Foreground(lipgloss.Color(failureHex)),
	Success:   lipgloss.NewStyle().Foreground(lipgloss.Color(successHex)),
	Secondary: lipgloss.NewStyle().Foreground(lipgloss.Color(secondaryHex)),
	Bold:      lipgloss.NewStyle().Bold(true),
}

func themed(style lipgloss.Style, text string) string {
	if _, disabled := os.LookupEnv("NO_COLOR"); disabled {
		return text
	}
	return style.Render(text)
}
