package ui

import (
	"slices"
	"strings"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
	"github.com/rouri404/gh-tui/internal/domain"
)

type Screen int

const (
	QueueScreen Screen = iota
	HelpScreen
	DetailScreen
)

type Model struct {
	items     []domain.QueueItem
	screen    Screen
	returnTo  Screen
	cursor    int
	width     int
	height    int
	filter    string
	filtering bool
}

func NewModel(items []domain.QueueItem) Model {
	return Model{
		items:  slices.Clone(items),
		screen: QueueScreen,
		width:  120,
		height: 40,
	}
}

func (m Model) Init() tea.Cmd { return nil }

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	case tea.KeyPressMsg:
		if m.screen == HelpScreen && msg.String() != "q" &&
			msg.String() != "ctrl+c" && msg.String() != "esc" && msg.String() != "?" {
			return m, nil
		}
		if m.filtering {
			return m.updateFilter(msg)
		}
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "j", "down":
			if count := len(m.visibleItems()); count > 0 && m.cursor < count-1 {
				m.cursor++
			}
		case "k", "up":
			if m.cursor > 0 {
				m.cursor--
			}
		case "g", "home":
			m.cursor = 0
		case "G", "end":
			if count := len(m.visibleItems()); count > 0 {
				m.cursor = count - 1
			}
		case "enter":
			if len(m.visibleItems()) > 0 {
				m.returnTo, m.screen = m.screen, DetailScreen
			}
		case "esc":
			switch m.screen {
			case DetailScreen, HelpScreen:
				m.screen = m.returnTo
			default:
				m.filter = ""
			}
		case "?":
			if m.screen == HelpScreen {
				m.screen = m.returnTo
			} else {
				m.returnTo, m.screen = m.screen, HelpScreen
			}
		case "/":
			m.filtering = true
			m.filter = ""
		}
	}
	return m, nil
}

func (m Model) updateFilter(msg tea.KeyPressMsg) (Model, tea.Cmd) {
	switch msg.String() {
	case "enter":
		m.filtering = false
	case "esc":
		m.filtering, m.filter = false, ""
	case "backspace", "ctrl+h":
		if m.filter != "" {
			_, size := utf8.DecodeLastRuneInString(m.filter)
			m.filter = m.filter[:len(m.filter)-size]
		}
	default:
		if msg.Text != "" {
			m.filter += sanitizeText(msg.Text)
		}
	}
	m.cursor = 0
	return m, nil
}

func (m Model) View() tea.View {
	content := render(m)
	v := tea.NewView(content)
	v.AltScreen = true
	v.MouseMode = tea.MouseModeCellMotion
	v.ReportFocus = true
	v.WindowTitle = "gh-tui"
	return v
}

func (m Model) visibleItems() []domain.QueueItem {
	items := make([]domain.QueueItem, 0, len(m.items))
	for _, item := range m.items {
		if m.filter != "" && !strings.Contains(
			strings.ToLower(sanitizeText(item.Repository+" "+item.Title+" "+item.Reason)),
			strings.ToLower(sanitizeText(m.filter)),
		) {
			continue
		}
		items = append(items, item)
	}
	return items
}
