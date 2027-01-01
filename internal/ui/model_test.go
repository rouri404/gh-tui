package ui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
	"github.com/rivo/uniseg"
	"github.com/rouri404/gh-tui/internal/demo"
)

func TestQueueGoldenSizes(t *testing.T) {
	tests := []struct {
		name   string
		width  int
		height int
	}{
		{name: "60x15", width: 60, height: 15},
		{name: "80x24", width: 80, height: 24},
		{name: "120x40", width: 120, height: 40},
		{name: "200x60", width: 200, height: 60},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Setenv("NO_COLOR", "1")
			model := NewModel(demo.Queue())
			model.width, model.height = test.width, test.height
			got := render(model) + "\n"
			path := filepath.Join("testdata", "golden", test.name+".txt")
			if os.Getenv("UPDATE_GOLDEN") == "1" {
				if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
					t.Fatal(err)
				}
				return
			}
			want, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if string(want) != got {
				t.Fatalf("screen differs from %s\n--- got ---\n%s\n--- want ---\n%s", path, got, want)
			}
		})
	}
}

func TestQueueGroupsRenderInContractOrder(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	items := demo.Queue()
	for left, right := 0, len(items)-1; left < right; left, right = left+1, right-1 {
		items[left], items[right] = items[right], items[left]
	}
	model := NewModel(items)
	model.width, model.height = 80, 40
	got := render(model)

	groups := []string{
		"● WAITING FOR YOU",
		"✓ READY TO MERGE",
		"✗ YOUR PRS BLOCKED",
		"○ ASSIGNED TO YOU",
		"▯ QUIETLY STALLED",
	}
	last := -1
	for _, group := range groups {
		position := strings.Index(got, group)
		if position <= last {
			t.Fatalf("group %q rendered at %d after %d:\n%s", group, position, last, got)
		}
		last = position
	}
	if !strings.Contains(got, "▌ demo/backup") {
		t.Fatalf("selection no longer points to the original cursor item:\n%s", got)
	}
}

func TestFilterBackspaceRemovesUnicodeRune(t *testing.T) {
	model := NewModel(demo.Queue())
	model.filtering = true
	model, _ = updateText(model, "ã")
	updated, _ := model.Update(tea.KeyPressMsg{Code: tea.KeyBackspace})
	model = updated.(Model)
	if model.filter != "" || !utf8.ValidString(model.filter) {
		t.Fatalf("filter after backspace = %q, want empty valid UTF-8", model.filter)
	}
}

func TestScrollKeepsSelectedItemVisible(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	model := NewModel(demo.Queue())
	model.width, model.height = 60, 15
	model.cursor = len(model.items) - 1
	got := render(model)
	if !strings.Contains(got, "nightly.yml") || !strings.Contains(got, "▌ demo/backup") {
		t.Fatalf("selected item is not visible after scrolling:\n%s", got)
	}
}

func TestNoMatchingItemsMessage(t *testing.T) {
	model := NewModel(demo.Queue())
	model.filter = "not-in-sample"
	if got := render(model); !strings.Contains(got, "No matching items. Press esc to clear.") {
		t.Fatalf("empty result message missing:\n%s", got)
	}
}

func TestSanitizeTextRemovesTerminalControls(t *testing.T) {
	got := sanitizeText("\x1b[31mCI failed\x1b[0m\nrun missing\x00")
	if got != "CI failed run missing" {
		t.Fatalf("sanitizeText() = %q, want sanitized text", got)
	}
}

func TestFitWidthUsesTerminalCellsAndGraphemes(t *testing.T) {
	got := fitWidth("界界", 3)
	if got != "界…" || uniseg.StringWidth(got) != 3 {
		t.Fatalf("fitWidth() = %q (%d cells), want one wide glyph and ellipsis", got, uniseg.StringWidth(got))
	}
	grapheme := "a\u0301bc"
	got = fitWidth(grapheme, 2)
	if got != "a\u0301…" || uniseg.StringWidth(got) != 2 {
		t.Fatalf("fitWidth() split a grapheme: %q (%d cells)", got, uniseg.StringWidth(got))
	}
}

func TestThemedRespectsNoColor(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	if got := themed(theme.Failure, "CI failed"); got != "CI failed" {
		t.Fatalf("themed() = %q with NO_COLOR, want unstyled text", got)
	}
}

func TestNavigationKeepsSelectedItem(t *testing.T) {
	model := NewModel(demo.Queue())
	model, _ = updateKey(model, "j")
	model, _ = updateKey(model, "enter")
	if model.screen != DetailScreen {
		t.Fatalf("screen = %v, want preview", model.screen)
	}
	if got := selectedItem(model.visibleItems(), model.cursor).ID; got != "pr:sample/web:17" {
		t.Fatalf("preview selected %q, want second sample item", got)
	}
	model, _ = updateKey(model, "esc")
	if model.screen != QueueScreen {
		t.Fatalf("screen = %v after Escape, want queue", model.screen)
	}
}

func TestFilterMatchesQueue(t *testing.T) {
	model := NewModel(demo.Queue())
	model, _ = updateKey(model, "/")
	model, _ = updateText(model, "timeouts")
	model, _ = updateKey(model, "enter")
	items := model.visibleItems()
	if len(items) != 1 || items[0].ID != "issue:sample/docs:8" {
		t.Fatalf("filtered items = %#v, want only sample issue", items)
	}
}

func TestDemoHasNoBackgroundCommand(t *testing.T) {
	model := NewModel(demo.Queue())
	if model.Init() != nil {
		t.Fatal("offline demo unexpectedly requested background I/O")
	}
}

func TestHelpOpensAndReturnsToQueue(t *testing.T) {
	model := NewModel(demo.Queue())
	model, _ = updateKey(model, "?")
	if model.screen != HelpScreen {
		t.Fatalf("screen = %v, want help", model.screen)
	}
	model, _ = updateKey(model, "?")
	if model.screen != QueueScreen {
		t.Fatalf("screen = %v after help toggle, want queue", model.screen)
	}
}

func updateKey(model Model, key string) (Model, tea.Cmd) {
	message := tea.KeyPressMsg{Text: key}
	if key == "enter" {
		message.Code = tea.KeyEnter
	}
	if key == "esc" {
		message.Code = tea.KeyEscape
	}
	updated, cmd := model.Update(message)
	return updated.(Model), cmd
}

func updateText(model Model, text string) (Model, tea.Cmd) {
	updated, cmd := model.Update(tea.KeyPressMsg{Text: text})
	return updated.(Model), cmd
}
