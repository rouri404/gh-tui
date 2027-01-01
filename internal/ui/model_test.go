package ui

import (
	"image/color"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/rivo/uniseg"
	"github.com/rouri404/gh-tui/internal/demo"
	"github.com/rouri404/gh-tui/internal/domain"
)

func TestQueueGoldenSizes(t *testing.T) {
	tests := []struct {
		name   string
		width  int
		height int
		cursor int
	}{
		{name: "60x15", width: 60, height: 15},
		{name: "80x24", width: 80, height: 24},
		{name: "120x30-workflow-selected", width: 120, height: 30, cursor: 5},
		{name: "120x40", width: 120, height: 40},
		{name: "200x60", width: 200, height: 60},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Setenv("NO_COLOR", "1")
			model := NewModel(demo.Queue())
			model.width, model.height = test.width, test.height
			model.cursor = test.cursor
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
	model.width, model.height = 80, 24
	got := sanitizeText(render(model))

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
	if !strings.Contains(got, "▌ Fix menu focus") || !strings.Contains(got, "sample/web #17") {
		t.Fatalf("selection no longer points to the first item in visible order:\n%s", got)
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
	got := sanitizeText(render(model))
	if !strings.Contains(got, "▌ nightly.yml") || !strings.Contains(got, "demo/backup") {
		t.Fatalf("selected item is not visible after scrolling:\n%s", got)
	}
}

func TestNoMatchingItemsMessage(t *testing.T) {
	model := NewModel(demo.Queue())
	model.filter = "not-in-sample"
	if got := render(model); !strings.Contains(got, `No matches for "not-in-sample". Esc clears the filter.`) {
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
	style := lipgloss.NewStyle().Foreground(lipgloss.Color("#F87171"))
	if got := themed(style, "CI failed"); got != "CI failed" {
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

func TestFilterPreservesSpacesAcrossKeyPresses(t *testing.T) {
	model := NewModel(demo.Queue())
	model, _ = updateKey(model, "/")
	for _, text := range []string{"login", " ", "attempts"} {
		model, _ = updateText(model, text)
	}
	model, _ = updateKey(model, "enter")

	items := model.visibleItems()
	if model.filter != "login attempts" || len(items) != 1 || items[0].ID != "pr:sample/api:42" {
		t.Fatalf("filter = %q, items = %#v, want one match for the full title", model.filter, items)
	}
}

func TestFilterAcceptsPastedText(t *testing.T) {
	model := NewModel(demo.Queue())
	model, _ = updateKey(model, "/")
	updated, _ := model.Update(tea.PasteMsg{Content: "login attempts"})
	model = updated.(Model)
	model, _ = updateKey(model, "enter")

	items := model.visibleItems()
	if model.filter != "login attempts" || len(items) != 1 || items[0].ID != "pr:sample/api:42" {
		t.Fatalf("pasted filter = %q, items = %#v, want one match for the full title", model.filter, items)
	}
}

func TestCtrlCQuitsWhileFiltering(t *testing.T) {
	model := NewModel(demo.Queue())
	model, _ = updateKey(model, "/")
	updated, cmd := model.Update(tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl})
	if _, ok := updated.(Model); !ok {
		t.Fatalf("Update() returned %T, want Model", updated)
	}
	if cmd == nil {
		t.Fatal("Ctrl+C while filtering did not request quit")
	}
}

func TestHelpAndDetailReturnToTheirPreviousScreens(t *testing.T) {
	tests := []struct {
		name string
		keys []string
	}{
		{name: "help toggled from detail", keys: []string{"enter", "?", "?", "esc", "esc"}},
		{name: "repeated enter in detail", keys: []string{"enter", "enter", "esc", "esc"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			model := NewModel(demo.Queue())
			for _, key := range test.keys {
				model, _ = updateKey(model, key)
			}
			if model.screen != QueueScreen {
				t.Fatalf("screen = %v after %v, want queue", model.screen, test.keys)
			}
		})
	}
}

func TestFilterCannotOpenFromDetail(t *testing.T) {
	model := NewModel(demo.Queue())
	model, _ = updateKey(model, "enter")
	model, _ = updateKey(model, "/")
	if model.screen != DetailScreen || model.filtering || model.filter != "" {
		t.Fatalf("after / in detail: screen=%v filtering=%v filter=%q", model.screen, model.filtering, model.filter)
	}
}

func TestNavigationDoesNotChangeSelectionInDetail(t *testing.T) {
	model := NewModel(demo.Queue())
	model, _ = updateKey(model, "enter")
	selected := selectedItem(model.visibleItems(), model.cursor).ID
	model, _ = updateKey(model, "j")
	if got := selectedItem(model.visibleItems(), model.cursor).ID; got != selected {
		t.Fatalf("j changed detail selection from %q to %q", selected, got)
	}
}

func TestAppliedFilterIsVisibleAndCanBeCleared(t *testing.T) {
	model := NewModel(demo.Queue())
	model.width, model.height = 80, 24
	model, _ = updateKey(model, "/")
	model, _ = updateText(model, "timeouts")
	model, _ = updateKey(model, "enter")

	got := sanitizeText(render(model))
	if !strings.Contains(got, "Filter: timeouts") || !strings.Contains(got, "1 of 6") || !strings.Contains(got, "esc clear") {
		t.Fatalf("applied filter and clear action are not visible:\n%s", got)
	}
	model, _ = updateKey(model, "esc")
	if model.filter != "" {
		t.Fatalf("filter after Escape = %q, want empty", model.filter)
	}
}

func TestLongFilterFooterShowsTypedSuffix(t *testing.T) {
	model := NewModel(demo.Queue())
	model.width, model.height = 80, 24
	model.filter = strings.Repeat("older-", 20) + "current"
	got := sanitizeText(render(model))
	if !strings.Contains(got, "…") || !strings.Contains(got, "current  0 of 6  esc clear") {
		t.Fatalf("footer does not show the filter suffix and clear action:\n%s", got)
	}
}

func TestNavigationUsesVisibleQueueOrder(t *testing.T) {
	items := demo.Queue()
	for left, right := 0, len(items)-1; left < right; left, right = left+1, right-1 {
		items[left], items[right] = items[right], items[left]
	}
	model := NewModel(items)
	if got := selectedItem(model.visibleItems(), model.cursor).ID; got != "pr:sample/web:17" {
		t.Fatalf("initial item = %q, want first item in visible order", got)
	}
	model, _ = updateKey(model, "j")

	if got := selectedItem(model.visibleItems(), model.cursor).ID; got != "pr:sample/api:42" {
		t.Fatalf("selected item after j = %q, want second item in visible order", got)
	}
}

func TestInitRequestsOnlyTerminalBackgroundColor(t *testing.T) {
	model := NewModel(demo.Queue())
	cmd := model.Init()
	if cmd == nil {
		t.Fatal("Init() did not request the terminal background color")
	}
	if got, want := reflect.TypeOf(cmd()), reflect.TypeOf(tea.RequestBackgroundColor()); got != want {
		t.Fatalf("Init() command returned %T, want background color request %v", got, want)
	}
}

func TestBackgroundColorSelectsReadablePalette(t *testing.T) {
	t.Setenv("NO_COLOR", "")
	model := NewModel(demo.Queue())
	model.width, model.height = 120, 40
	light, _ := model.Update(tea.BackgroundColorMsg{Color: color.RGBA{R: 255, G: 255, B: 255, A: 255}})
	lightScreen := render(light.(Model))
	for _, rgb := range []string{"15;118;110", "138;90;0", "194;54;43", "22;101;52", "74;86;110"} {
		if !strings.Contains(lightScreen, rgb) {
			t.Errorf("light screen lacks palette color %s:\n%s", rgb, lightScreen)
		}
	}

	dark, _ := model.Update(tea.BackgroundColorMsg{Color: color.RGBA{A: 255}})
	darkScreen := render(dark.(Model))
	for _, rgb := range []string{"45;212;191", "240;198;116", "248;113;113", "134;239;172", "138;148;168"} {
		if !strings.Contains(darkScreen, rgb) {
			t.Errorf("dark screen lacks palette color %s:\n%s", rgb, darkScreen)
		}
	}
}

func TestViewDoesNotCaptureMouseOrReportFocus(t *testing.T) {
	view := NewModel(demo.Queue()).View()
	if view.MouseMode != tea.MouseModeNone {
		t.Fatalf("MouseMode = %v, want disabled", view.MouseMode)
	}
	if view.ReportFocus {
		t.Fatal("focus reporting is enabled without a handler")
	}
}

func TestHelpShowsContextualKeys(t *testing.T) {
	queue := NewModel(demo.Queue())
	queue, _ = updateKey(queue, "?")
	queueHelp := render(queue)
	for _, key := range []string{"up/down", "g/G", "ctrl+c"} {
		if !strings.Contains(queueHelp, key) {
			t.Errorf("queue help omits %q:\n%s", key, queueHelp)
		}
	}

	detail := NewModel(demo.Queue())
	detail, _ = updateKey(detail, "enter")
	detail, _ = updateKey(detail, "?")
	detailHelp := render(detail)
	if !strings.Contains(detailHelp, "esc return to item") || !strings.Contains(detailHelp, "ctrl+c") {
		t.Fatalf("detail help is not contextual:\n%s", detailHelp)
	}
	if strings.Contains(detailHelp, "j/k") {
		t.Fatalf("detail help advertises queue navigation:\n%s", detailHelp)
	}
}

func TestNoColorRequiresNonEmptyValueAndKeepsBold(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	style := lipgloss.NewStyle().Foreground(lipgloss.Color("#C2362B"))
	if got := themed(style, "CI failed"); got != "CI failed" {
		t.Fatalf("themed() = %q with NO_COLOR, want plain text", got)
	}
	model := NewModel(demo.Queue())
	model.width, model.height = 80, 24
	if got := render(model); !strings.Contains(got, "\x1b[1mLimit login attempts") {
		t.Fatal("selected title lost bold styling under NO_COLOR")
	}

	t.Setenv("NO_COLOR", "")
	if got := themed(style, "CI failed"); got == "CI failed" {
		t.Fatal("empty NO_COLOR disabled color styling")
	}
}

func TestSmallTerminalMessageExplainsQuit(t *testing.T) {
	model := NewModel(demo.Queue())
	model.width, model.height = 59, 14
	got := render(model)
	if !strings.Contains(got, "Terminal too small") || !strings.Contains(got, "q or Ctrl+C to quit") {
		t.Fatalf("small-terminal screen omits the exit instructions:\n%s", got)
	}
}

func TestPreviewWrapsLongTitles(t *testing.T) {
	title := strings.Repeat("LongTitle", 12)
	item := demo.Queue()[0]
	item.Title = title

	detail := NewModel([]domain.QueueItem{item})
	detail.width, detail.height = 60, 30
	detail, _ = updateKey(detail, "enter")
	var detailLines []string
	for _, line := range strings.Split(render(detail), "\n") {
		detailLines = append(detailLines, sanitizeText(line))
	}
	gotDetail := strings.Join(detailLines, "")
	if !strings.Contains(gotDetail, title[:32]) || !strings.Contains(gotDetail, title[len(title)-32:]) {
		t.Fatalf("detail preview clipped the title:\n%s", render(detail))
	}

	wide := NewModel([]domain.QueueItem{item})
	wide.width, wide.height = 120, 40
	gotPreview := render(wide)
	if !strings.Contains(gotPreview, title[len(title)-32:]) {
		t.Fatalf("wide preview clipped the title:\n%s", gotPreview)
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

func TestFilterAndExitEdgeCases(t *testing.T) {
	model := NewModel(demo.Queue())
	model.width, model.height, model.cursor = 120, 30, 2

	updated, _ := model.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	if got := updated.(Model).cursor; got != 2 {
		t.Errorf("esc without a filter moved the cursor to %d", got)
	}

	model.filtering = true
	updated, _ = model.Update(tea.PasteMsg{Content: "#42\n"})
	if got := updated.(Model); got.filter != "#42" || len(got.visibleItems()) != 1 {
		t.Errorf("pasted reference gave filter %q and %d items", got.filter, len(got.visibleItems()))
	}

	model.width, model.height = 40, 10
	if _, command := model.Update(tea.KeyPressMsg{Code: 'q', Text: "q"}); command == nil {
		t.Error("q did not quit on the too-small screen")
	}
}

func TestShortDetailKeepsNextAction(t *testing.T) {
	model := NewModel(demo.Queue())
	model.width, model.height = 60, 15
	model.cursor, model.screen = len(demo.Queue())-1, DetailScreen
	if output := terminalSGR.ReplaceAllString(render(model), ""); !strings.Contains(output, "View workflow") {
		t.Errorf("short workflow detail cut off the next action:\n%s", output)
	}
}
