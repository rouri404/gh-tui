package ui

import (
	"os"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

const frameEvery = 90 * time.Millisecond

var loadingFrames = []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}

type loadedMsg struct {
	items []Item
	err   error
}

type frameMsg struct{}

// WithLoader makes the model open right away and fetch its items while animating.
// It quits if loading fails or finds nothing; see Err and Empty.
func (m Model) WithLoader(load func() ([]Item, error)) Model {
	m.loader, m.loading = load, true
	return m
}

// Err is the loading failure, if any.
func (m Model) Err() error { return m.loadErr }

// Empty reports that loading succeeded and found nothing to show.
func (m Model) Empty() bool {
	return !m.loading && m.loadErr == nil && m.loader != nil && len(m.items) == 0
}

func (m Model) load() tea.Msg {
	items, err := m.loader()
	return loadedMsg{items, err}
}

func nextFrame() tea.Cmd {
	return tea.Tick(frameEvery, func(time.Time) tea.Msg { return frameMsg{} })
}

func (m Model) loaded(msg loadedMsg) (Model, tea.Cmd) {
	if msg.err != nil {
		m.loadErr = msg.err
		return m, tea.Quit
	}
	m.items, m.loading, m.cursor = msg.items, false, 0
	if len(m.items) == 0 {
		return m, tea.Quit
	}
	return m, nil
}

// The logo's cat, sampled from its outline: "#" is the body, "c" the cursor and
// "." lets the terminal through. Two pixel rows make one line of text.
var smallCat = []string{
	"#..................#",
	"###..............###",
	"####............####",
	"######........######",
	"####################",
	"####################",
	"####################",
	"##...###############",
	"##....##############",
	"###....#############",
	"#####....###########",
	"######...###########",
	"#####....###########",
	"###....####ccccccc##",
	"##....#####ccccccc##",
	"##...###############",
	"####################",
	".##################.",
	"..################..",
	"....############....",
}

var largeCat = []string{
	"#................................#",
	"##..............................##",
	"####..........................####",
	"#####........................#####",
	"#######....................#######",
	"########..................########",
	"##########..............##########",
	"##################################",
	"##################################",
	"##################################",
	"##################################",
	"##################################",
	"####....##########################",
	"####.....#########################",
	"####......########################",
	"#####.......######################",
	"######.......#####################",
	"########......####################",
	"#########......###################",
	"##########......##################",
	"#########......###################",
	"#######.......####################",
	"######.......######ccccccccccc####",
	"#####......########ccccccccccc####",
	"####......#########ccccccccccc####",
	"####.....#########################",
	".###...##########################.",
	".################################.",
	"..##############################..",
	"...############################...",
	"....##########################....",
	"......######################......",
	"........##################........",
	"...........############...........",
}

// renderMascot draws pixels with half blocks, so that they come out square.
func renderMascot(pixels []string, theme colorTheme, cursorOn bool) []string {
	plain := os.Getenv("NO_COLOR") != ""
	lines := make([]string, 0, len(pixels)/2)
	for y := 0; y+1 < len(pixels); y += 2 {
		var line strings.Builder
		for x := range len(pixels[y]) {
			top, bottom := pixels[y][x], pixels[y+1][x]
			// A cursor that is off, or cannot be colored, is a gap in the face.
			if plain || !cursorOn {
				top, bottom = gapIfCursor(top), gapIfCursor(bottom)
			}
			line.WriteString(mascotCell(top, bottom, theme))
		}
		lines = append(lines, line.String())
	}
	return lines
}

func gapIfCursor(pixel byte) byte {
	if pixel == 'c' {
		return '.'
	}
	return pixel
}

func mascotCell(top, bottom byte, theme colorTheme) string {
	switch {
	case top == '.' && bottom == '.':
		return " "
	case top == '.':
		return themed(mascotStyle(bottom, theme), "▄")
	case bottom == '.':
		return themed(mascotStyle(top, theme), "▀")
	case top == bottom:
		return themed(mascotStyle(top, theme), "█")
	case top == '#':
		return themed(theme.Mascot.Background(theme.Highlight.GetForeground()), "▀")
	default:
		return themed(theme.Mascot.Background(theme.Highlight.GetForeground()), "▄")
	}
}

func mascotStyle(pixel byte, theme colorTheme) lipgloss.Style {
	if pixel == 'c' {
		return theme.Highlight
	}
	return theme.Mascot
}

// renderLoading centers the cat, with a blinking cursor, above a spinner.
func renderLoading(m Model) string {
	pixels := smallCat
	if m.height >= len(largeCat)/2+7 && m.width > len(largeCat[0]) {
		pixels = largeCat
	}
	var art []string
	for _, line := range renderMascot(pixels, m.theme, m.frame/6%2 == 0) {
		art = append(art, center(line, len(pixels[0]), m.width))
	}
	spinner := themed(m.theme.Highlight, loadingFrames[m.frame%len(loadingFrames)])
	message := spinner + " Reading your queue with gh"
	art = append(art, "",
		center(bold("gh-tui"), len("gh-tui"), m.width),
		center(message, lipgloss.Width(message), m.width))

	lines := make([]string, max(0, (m.height-len(art)-1)/2))
	lines = append(lines, art...)
	for len(lines) < m.height-1 {
		lines = append(lines, "")
	}
	return strings.Join(append(lines, marginLine(footerHints(m.theme, [2]string{"q", "quit"}))), "\n")
}

// center indents a line of the given visible width to the middle of the screen.
func center(line string, width, screen int) string {
	return strings.Repeat(" ", max(0, (screen-width)/2)) + line
}
