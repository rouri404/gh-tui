package ui

import (
	"errors"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/rouri404/gh-tui/internal/demo"
)

func TestOpenKeyOpensTheSelectedItem(t *testing.T) {
	items := demo.Queue()
	for i := range items {
		items[i].URL = "https://github.com/o/r/pull/1"
	}
	var opened string
	model := NewModel(items)
	model.opener = nil
	key := tea.KeyPressMsg{Code: 'o', Text: "o"}
	if _, command := model.Update(key); command != nil {
		t.Fatal("o must do nothing without an opener")
	}
	model = model.WithOpener(func(item Item) error {
		opened = item.ID
		return errors.New("no browser")
	})
	next, command := model.Update(key)
	if command == nil {
		t.Fatal("o returned no command")
	}
	next, _ = next.Update(command())
	if opened == "" || !strings.Contains(render(next.(Model)), "Could not open") {
		t.Fatalf("opened %q, and the failure must be shown", opened)
	}
}

func TestOpenHintFitsAndIsHiddenInTheDemo(t *testing.T) {
	if strings.Contains(render(NewModel(demo.Queue()).WithOpener(func(Item) error { return nil })), "o web") {
		t.Error("items without an address must not offer o")
	}
}
