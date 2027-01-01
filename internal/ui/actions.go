package ui

import (
	"fmt"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/rouri404/gh-tui/internal/domain"
)

// pending is a write waiting for the user: the pull request number for approve
// and merge, or the text of a comment.
type pending struct {
	action domain.Action
	item   Item
	typed  string
}

type wroteMsg struct {
	action domain.Action
	item   Item
	err    error
}

// WithWriter enables the a (approve), m (merge) and c (comment) keys.
func (m Model) WithWriter(writer func(domain.Action, Item, string) error) Model {
	m.writer = writer
	return m
}

// actionFor reports which write, if any, applies to the item.
func (m Model) actionFor(item Item) (domain.Action, bool) {
	if m.writer == nil || item.Kind != domain.PullRequest || item.HeadSHA == "" {
		return "", false
	}
	switch item.Group {
	case domain.WaitingForYou:
		return domain.Approve, true
	case domain.ReadyToMerge:
		return domain.Merge, true
	}
	return "", false
}

func actionKey(action domain.Action) string {
	if action == domain.Merge {
		return "m"
	}
	return "a"
}

func (m Model) askToWrite(key string) Model {
	item := selectedItem(m.visibleItems(), m.cursor)
	if key == "c" {
		if !m.busy && m.canComment(item) {
			m.confirm = &pending{action: domain.Comment, item: item}
		}
		return m
	}
	if action, ok := m.actionFor(item); ok && !m.busy && actionKey(action) == key {
		m.confirm = &pending{action: action, item: item}
	}
	return m
}

func (m Model) updateConfirm(msg tea.KeyPressMsg) (Model, tea.Cmd) {
	next := *m.confirm
	if next.action == domain.Comment {
		return m.updateComment(msg, next)
	}
	switch msg.String() {
	case "esc":
		m.confirm, m.notice = nil, "Cancelled. Nothing was changed."
		return m, nil
	case "backspace", "ctrl+h":
		if next.typed != "" {
			next.typed = next.typed[:len(next.typed)-1]
		}
	case "enter":
		if next.typed != strconv.Itoa(next.item.Number) {
			return m, nil
		}
		return m.send(next, "")
	default:
		if len(msg.Text) == 1 && msg.Text[0] >= '0' && msg.Text[0] <= '9' && len(next.typed) < 9 {
			next.typed += msg.Text
		}
	}
	m.confirm = &next
	return m, nil
}

func (m Model) canComment(item Item) bool {
	return m.writer != nil && item.Number > 0 && item.URL != "" &&
		(item.Kind == domain.PullRequest || item.Kind == domain.Issue)
}

func (m Model) updateComment(msg tea.KeyPressMsg, next pending) (Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.confirm, m.notice = nil, "Cancelled. Nothing was changed."
		return m, nil
	case "backspace", "ctrl+h":
		if runes := []rune(next.typed); len(runes) > 0 {
			next.typed = string(runes[:len(runes)-1])
		}
	case "enter":
		body := strings.TrimSpace(next.typed)
		if body == "" {
			return m, nil
		}
		return m.send(next, body)
	default:
		next.typed = addComment(next.typed, msg.Text)
	}
	m.confirm = &next
	return m, nil
}

// addComment appends sanitized text, keeping the comment to one short line.
func addComment(typed, text string) string {
	runes := []rune(typed + sanitizeText(text))
	return string(runes[:min(len(runes), 500)])
}

func (m Model) send(write pending, body string) (Model, tea.Cmd) {
	m.confirm, m.busy = nil, true
	m.notice = "Sending to GitHub..."
	writer := m.writer
	return m, func() tea.Msg { return wroteMsg{write.action, write.item, writer(write.action, write.item, body)} }
}

func (m Model) wrote(msg wroteMsg) Model {
	m.busy = false
	if msg.err != nil {
		m.notice = "Failed: " + sanitizeText(strings.TrimSpace(msg.err.Error()))
		return m
	}
	if msg.action == domain.Comment {
		m.notice = "Commented on " + itemReference(msg.item)
		return m
	}
	kept := make([]Item, 0, len(m.items))
	for _, item := range m.items {
		if item.ID != msg.item.ID {
			kept = append(kept, item)
		}
	}
	m.items, m.screen, m.cursor = kept, QueueScreen, max(0, min(m.cursor, len(kept)-1))
	done := "Approved"
	if msg.action == domain.Merge {
		done = "Merged"
	}
	m.notice = fmt.Sprintf("%s %s", done, itemReference(msg.item))
	return m
}

func renderConfirm(m Model) string {
	item, width := m.confirm.item, m.width-2
	if m.confirm.action == domain.Comment {
		return renderComment(m)
	}
	what := "Approve this pull request as you."
	if m.confirm.action == domain.Merge {
		what = fmt.Sprintf("Merge (%s). This cannot be undone from here.", strings.ToLower(item.MergeMethod))
	}
	body := []string{
		bold(fitWidth(sanitizeText(item.Title), width)),
		fitWidth(sanitizeText(itemReference(item)), width),
		"",
		themed(m.theme.Warning, fitWidth(what, width)),
		"",
		fmt.Sprintf("Type %d and press Enter: %s▌", item.Number, m.confirm.typed),
	}
	return renderPage(m, body, footerHints(m.theme, [2]string{"esc", "cancel"}, [2]string{"ctrl+c", "quit"}))
}

func renderComment(m Model) string {
	item, width := m.confirm.item, m.width-2
	text := wrapText(m.confirm.typed+"▌", width)
	// Keep the end of a long comment in view.
	text = text[max(0, len(text)-(m.height-10)):]
	body := []string{
		bold(fitWidth(sanitizeText(item.Title), width)),
		fitWidth(sanitizeText(itemReference(item)), width),
		"",
		themed(m.theme.Warning, fitWidth("Comment as you. Enter posts it.", width)),
		"",
	}
	return renderPage(m, append(body, text...), footerHints(m.theme,
		[2]string{"enter", "post"}, [2]string{"esc", "cancel"}, [2]string{"ctrl+c", "quit"}))
}
