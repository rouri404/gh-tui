package ui

import (
	"os"
	"regexp"
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/rouri404/gh-tui/internal/demo"
)

func TestRender120x30MatchesReferenceMock(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	model := NewModel(demo.Queue())
	model.width, model.height = 120, 30
	model.cursor = len(model.visibleItems()) - 1

	want, err := os.ReadFile("testdata/golden/120x30-workflow-selected.txt")
	if err != nil {
		t.Fatal(err)
	}
	ansi := regexp.MustCompile(`\x1b\[[0-9;]*m`)
	got := ansi.ReplaceAllString(render(model), "") + "\n"
	plainWant := ansi.ReplaceAllString(string(want), "")
	if strings.TrimSuffix(plainWant, "\n") != strings.TrimSuffix(got, "\n") {
		t.Fatalf("120x30 render differs from reference mock\n--- got ---\n%s\n--- want ---\n%s",
			got, want)
	}
}

func TestQueueRendersAt60x15WithoutClippingSelectedItem(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	model := NewModel(demo.Queue())
	model.width, model.height = 60, 15
	model.cursor = len(model.visibleItems()) - 1
	got := render(model)
	rows := strings.Split(got, "\n")
	if len(rows) != model.height {
		t.Fatalf("rendered %d rows at 60x15:\n%s", len(rows), got)
	}
	for row, line := range rows {
		if width := lipgloss.Width(line); width > model.width {
			t.Errorf("row %d is %d cells wide at 60 columns: %q", row+1, width, line)
		}
	}
	plain := sanitizeText(got)
	if !strings.Contains(plain, "▌ nightly.yml") ||
		!strings.Contains(plain, "demo/backup · scheduled run missing") {
		t.Fatalf("selected item is clipped at 60x15:\n%s", got)
	}
}

func TestQueueAt80x24ShowsAllFiveGroups(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	model := NewModel(demo.Queue())
	model.width, model.height = 80, 24
	got := render(model)
	plain := sanitizeText(got)
	for _, group := range []string{
		"WAITING FOR YOU",
		"READY TO MERGE",
		"YOUR PRS BLOCKED",
		"ASSIGNED TO YOU",
		"QUIETLY STALLED",
	} {
		if !strings.Contains(plain, group) {
			t.Errorf("80x24 render omits group %q:\n%s", group, got)
		}
	}
	for row, line := range strings.Split(got, "\n") {
		if width := lipgloss.Width(line); width > model.width {
			t.Errorf("row %d is %d cells wide at 80 columns: %q", row+1, width, line)
		}
	}
}
