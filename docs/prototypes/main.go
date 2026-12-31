package main

import (
	"flag"
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

type item struct {
	repo, title, reason string
}

type model struct {
	mode   int
	cursor int
	width  int
	height int
	items  []item
}

func newModel(mode int) model {
	items := []item{
		{"acme/api #482", "Limit login attempts", "ana asked for your review 2d ago"},
		{"acme/web #91", "Fix menu focus", "team:front asked 5h ago"},
		{"eu/site #17", "Switch blog font", "approved, checks ok, no conflict"},
		{"eu/backup", "nightly.yml", "cron silent for 3d"},
	}
	for i := 0; i < 1996; i++ {
		items = append(items, item{
			fmt.Sprintf("demo/repo-%04d", i),
			"Realistic queue item",
			"waiting for a response",
		})
	}
	return model{mode: mode, width: 120, height: 40, items: items}
}

func (m model) Init() tea.Cmd { return nil }

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "j", "down":
			if m.cursor < len(m.items)-1 {
				m.cursor++
			}
		case "k", "up":
			if m.cursor > 0 {
				m.cursor--
			}
		case "g", "home":
			m.cursor = 0
		case "G", "end":
			m.cursor = len(m.items) - 1
		}
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
	}
	return m, nil
}

func (m model) View() tea.View {
	v := tea.NewView(m.render())
	v.AltScreen = true
	v.MouseMode = tea.MouseModeCellMotion
	v.WindowTitle = fmt.Sprintf("gh-tui Phase 0 Direction %d", m.mode)
	return v
}

func (m model) render() string {
	if m.width < 60 || m.height < 15 {
		return "Terminal too small\nUse at least 60x15."
	}

	leftWidth := m.width - 44
	if leftWidth < 30 {
		leftWidth = m.width
	}

	var bg, selected, waiting, failure, success string
	switch m.mode {
	case 2:
		bg, selected, waiting, failure, success = "#111827", "#60A5FA", "#FBBF24", "#FB7185", "#34D399"
	case 3:
		bg, selected, waiting, failure, success = "#161616", "#38BDF8", "#FDE68A", "#FDA4AF", "#A7F3D0"
	default:
		bg, selected, waiting, failure, success = "#0B1020", "#2DD4BF", "#F0C674", "#F87171", "#86EFAC"
	}

	style := lipgloss.NewStyle().Width(m.width).Height(m.height).Background(lipgloss.Color(bg))
	titleStyle := lipgloss.NewStyle().Foreground(lipgloss.Color(selected)).Bold(true)
	waitStyle := lipgloss.NewStyle().Foreground(lipgloss.Color(waiting))
	failStyle := lipgloss.NewStyle().Foreground(lipgloss.Color(failure))
	goodStyle := lipgloss.NewStyle().Foreground(lipgloss.Color(success))

	header := style.Render(
		titleStyle.Render("gh-tui") +
			"  1 Queue 7   2 PRs   3 Issues   4 Actions",
	)

	lineLimit := m.height - 7
	if lineLimit < 1 {
		lineLimit = 1
	}
	start := 0
	if m.cursor >= lineLimit {
		start = m.cursor - lineLimit + 1
	}

	var left strings.Builder
	left.WriteString(waitStyle.Render("WAITING FOR YOU") + "\n")
	for i := start; i < len(m.items) && i < start+lineLimit; i++ {
		it := m.items[i]
		marker := "  "
		rowStyle := lipgloss.NewStyle()
		if i == m.cursor {
			marker = ">"
			rowStyle = rowStyle.Foreground(lipgloss.Color(selected)).Bold(true)
		}
		reasonStyle := waitStyle
		if strings.Contains(it.reason, "cron") {
			reasonStyle = failStyle
		}
		left.WriteString(rowStyle.Render(marker+" "+it.repo+"  "+it.title) + "\n")
		left.WriteString(reasonStyle.Render("    "+it.reason) + "\n")
	}

	selectedItem := m.items[m.cursor]
	var preview strings.Builder
	preview.WriteString(titleStyle.Render(selectedItem.repo) + "\n")
	preview.WriteString(titleStyle.Render(selectedItem.title) + "\n\n")
	preview.WriteString(goodStyle.Render("ana  wants to merge  rate-limit -> main") + "\n")
	preview.WriteString("+184 -32   6 files   checks ok 12/12\n\n")
	preview.WriteString("Today, anyone can try passwords without a limit.\n")
	preview.WriteString("This PR blocks an IP after 5 errors in 10 minutes.\n")

	leftPane := lipgloss.NewStyle().Width(leftWidth).PaddingRight(2).Render(left.String())
	previewPane := lipgloss.NewStyle().Width(m.width - leftWidth - 1).
		BorderLeft(true).
		BorderStyle(lipgloss.NormalBorder()).
		Render(preview.String())

	body := lipgloss.JoinHorizontal(lipgloss.Top, leftPane, previewPane)
	footer := lipgloss.NewStyle().Foreground(lipgloss.Color(waiting)).Render(
		"enter open   v review   e complete   z snooze   / filter   ? help",
	)

	return header + "\n" + body + "\n" + footer
}

func main() {
	mode := flag.Int("mode", 1, "visual direction: 1, 2, or 3")
	flag.Parse()
	if *mode < 1 || *mode > 3 {
		fmt.Println("mode must be 1, 2, or 3")
		return
	}
	p := tea.NewProgram(newModel(*mode))
	if _, err := p.Run(); err != nil {
		fmt.Println(err)
	}
}
