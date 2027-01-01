package ui

import (
	"errors"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/rouri404/gh-tui/internal/demo"
)

func TestLoadingAnimatesThenShowsTheQueue(t *testing.T) {
	model := NewModel(nil).WithLoader(func() ([]Item, error) { return demo.Queue(), nil })
	for _, size := range [][2]int{{60, 15}, {130, 34}} {
		sized, _ := model.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		view := ansi.Strip(render(sized.(Model)))
		for _, want := range []string{"██", "gh-tui", "Reading your queue", "q quit"} {
			if !strings.Contains(view, want) {
				t.Errorf("%v: missing %q", size, want)
			}
		}
		if lines := strings.Count(view, "\n") + 1; lines > size[1] {
			t.Errorf("%v: %d lines", size, lines)
		}
	}
	next, command := model.Update(frameMsg{})
	if command == nil || render(next.(Model)) == render(model) {
		t.Fatal("a frame must change the picture and schedule the next one")
	}
	done, _ := next.Update(model.load())
	if got := done.(Model); got.loading || got.Empty() || !strings.Contains(render(got), "Limit login attempts") {
		t.Fatal("the queue must replace the loading screen")
	}
}

func TestLoadingFailureAndEmptyQueueQuit(t *testing.T) {
	failure := errors.New("gh: not logged in")
	failed, command := NewModel(nil).WithLoader(func() ([]Item, error) { return nil, failure }).Update(loadedMsg{err: failure})
	if command == nil || !errors.Is(failed.(Model).Err(), failure) {
		t.Fatal("a failure must quit and be reported")
	}
	empty, command := NewModel(nil).WithLoader(func() ([]Item, error) { return nil, nil }).Update(loadedMsg{})
	if command == nil || !empty.(Model).Empty() {
		t.Fatal("an empty queue must quit and say so")
	}
}
