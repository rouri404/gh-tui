package ui

import (
	"errors"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/rouri404/gh-tui/internal/demo"
	"github.com/rouri404/gh-tui/internal/domain"
)

func press(t *testing.T, m Model, keys ...string) (Model, tea.Cmd) {
	t.Helper()
	var command tea.Cmd
	for _, key := range keys {
		msg := tea.KeyPressMsg{Text: key, Code: []rune(key)[0]}
		switch key {
		case "enter":
			msg = tea.KeyPressMsg{Code: tea.KeyEnter}
		case "esc":
			msg = tea.KeyPressMsg{Code: tea.KeyEscape}
		}
		next, c := m.Update(msg)
		m, command = next.(Model), c
	}
	return m, command
}

func TestWriteNeedsTheTypedNumber(t *testing.T) {
	items := demo.Queue()
	items[0].HeadSHA = "abc"
	calls := 0
	var failure error
	model := NewModel(items).WithWriter(func(domain.Action, Item, string) error { calls++; return failure })

	if next, _ := press(t, model, "m"); next.confirm != nil {
		t.Fatal("m must not merge a pull request that is waiting for review")
	}
	asked, _ := press(t, model, "a")
	if asked.confirm == nil || !strings.Contains(render(asked), "Type 42") {
		t.Fatal("a must ask for the number")
	}
	for _, keys := range [][]string{{"enter"}, {"y"}, {"4", "enter"}, {"4", "3", "enter"}, {"esc"}} {
		if _, command := press(t, asked, keys...); command != nil {
			t.Fatalf("%q must not write", keys)
		}
	}
	next, command := press(t, asked, "4", "2", "enter")
	if command == nil {
		t.Fatal("the right number must write")
	}
	if again, second := press(t, next, "a", "4", "2", "enter"); second != nil || again.confirm != nil {
		t.Fatal("no second write while one is running")
	}
	done, _ := next.Update(command())
	if calls != 1 || len(done.(Model).items) != len(items)-1 {
		t.Fatalf("calls=%d items=%d", calls, len(done.(Model).items))
	}

	failure = errors.New("gh: not allowed")
	next, command = press(t, asked, "4", "2", "enter")
	failed, _ := next.Update(command())
	if len(failed.(Model).items) != len(items) || !strings.Contains(render(failed.(Model)), "not allowed") {
		t.Fatal("a failure must keep the item and say why")
	}
}

func TestDemoCannotWrite(t *testing.T) {
	if next, command := press(t, NewModel(demo.Queue()), "a", "4", "2", "enter"); command != nil || next.confirm != nil {
		t.Fatal("the demo must not offer writes")
	}
}

func TestCommentIsTypedThenPosted(t *testing.T) {
	items := demo.Queue()
	items[0].URL = "https://github.com/sample/api/pull/42"
	var posted string
	model := NewModel(items).WithWriter(func(_ domain.Action, _ Item, body string) error { posted = body; return nil })

	asked, _ := press(t, model, "c")
	if asked.confirm == nil || !strings.Contains(render(asked), "Enter posts it") {
		t.Fatal("c must open the comment box")
	}
	if _, command := press(t, asked, "enter"); command != nil {
		t.Fatal("an empty comment must not be posted")
	}
	if next, command := press(t, asked, "o", "esc"); command != nil || next.confirm != nil {
		t.Fatal("esc must cancel")
	}
	typed, _ := press(t, asked, "q", "a")
	pasted, _ := typed.Update(tea.PasteMsg{Content: " ok\n"})
	next, command := press(t, pasted.(Model), "enter")
	if command == nil {
		t.Fatal("enter must post")
	}
	done, _ := next.Update(command())
	if posted != "qa ok" || len(done.(Model).items) != len(items) {
		t.Fatalf("posted %q, items %d", posted, len(done.(Model).items))
	}
}
