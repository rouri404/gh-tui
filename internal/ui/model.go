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

// Item is the queue entry handed to an opener.
type Item = domain.QueueItem

type openedMsg struct{ err error }

type Model struct {
	opener       func(Item) error
	notice       string
	items        []domain.QueueItem
	screen       Screen
	helpReturnTo Screen
	cursor       int
	width        int
	height       int
	filter       string
	filtering    bool
	theme        colorTheme
}

func NewModel(items []domain.QueueItem) Model {
	return Model{
		items:  slices.Clone(items),
		screen: QueueScreen,
		width:  120,
		height: 40,
		theme:  darkTheme,
	}
}

// WithOpener enables the o key, which shows the selected item elsewhere.
func (m Model) WithOpener(opener func(Item) error) Model {
	m.opener = opener
	return m
}

func (m Model) Init() tea.Cmd { return tea.RequestBackgroundColor }

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case openedMsg:
		if msg.err != nil {
			m.notice = "Could not open the browser. The URL is in the preview."
		}
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	case tea.BackgroundColorMsg:
		if msg.IsDark() {
			m.theme = darkTheme
		} else {
			m.theme = lightTheme
		}
	case tea.PasteMsg:
		if m.filtering {
			m.filter += sanitizeText(strings.Trim(msg.Content, "\r\n"))
			m.cursor = 0
		}
	case tea.KeyPressMsg:
		key := msg.String()
		m.notice = ""
		if key == "ctrl+c" || (key == "q" && (m.width < 60 || m.height < 15)) {
			return m, tea.Quit
		}
		if m.screen == HelpScreen {
			switch key {
			case "q":
				return m, tea.Quit
			case "esc", "?":
				m.screen = m.helpReturnTo
			}
			return m, nil
		}
		if m.filtering {
			return m.updateFilter(msg)
		}
		switch key {
		case "q":
			return m, tea.Quit
		case "j", "down":
			if count := len(m.visibleItems()); m.screen == QueueScreen && count > 0 && m.cursor < count-1 {
				m.cursor++
			}
		case "k", "up":
			if m.screen == QueueScreen && m.cursor > 0 {
				m.cursor--
			}
		case "g", "home":
			if m.screen == QueueScreen {
				m.cursor = 0
			}
		case "G", "end":
			if count := len(m.visibleItems()); m.screen == QueueScreen && count > 0 {
				m.cursor = count - 1
			}
		case "enter":
			if m.screen == QueueScreen && len(m.visibleItems()) > 0 {
				m.screen = DetailScreen
			}
		case "esc":
			switch m.screen {
			case DetailScreen:
				m.screen = QueueScreen
			case QueueScreen:
				if m.filter != "" {
					m.filter, m.cursor = "", 0
				}
			}
		case "o":
			item := selectedItem(m.visibleItems(), m.cursor)
			if m.opener != nil && item.URL != "" {
				opener := m.opener
				return m, func() tea.Msg { return openedMsg{opener(item)} }
			}
		case "?":
			m.helpReturnTo, m.screen = m.screen, HelpScreen
		case "/":
			if m.screen == QueueScreen {
				m.filtering = true
				m.filter = ""
			}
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
	v.WindowTitle = "gh-tui"
	return v
}

func (m Model) visibleItems() []domain.QueueItem {
	items := make([]domain.QueueItem, 0, len(m.items))
	for _, item := range m.items {
		if m.filter != "" && !strings.Contains(
			strings.ToLower(sanitizeText(itemReference(item)+" "+item.Title+" "+item.Reason)),
			strings.ToLower(sanitizeText(m.filter)),
		) {
			continue
		}
		items = append(items, item)
	}
	ordered := make([]domain.QueueItem, 0, len(items))
	for _, index := range queueItemOrder(items) {
		ordered = append(ordered, items[index])
	}
	return ordered
}
