package ui

import (
	"fmt"
	"image/color"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/rouri404/gh-tui/internal/demo"
	"github.com/rouri404/gh-tui/internal/domain"
)

func TestRedesignPullRequestPreviewShowsTypedMetadata(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	preview := strings.Join(renderPreview(demo.Queue()[0], 60, darkTheme), "\n")
	for _, want := range []string{
		"sample/api #42",
		"Next: Review",
		"2d · +184 -32 · 6 files",
		"Checks ✓✓✓✓",
		"Blocks repeated login attempts",
	} {
		if !strings.Contains(preview, want) {
			t.Errorf("pull request preview omits %q:\n%s", want, preview)
		}
	}
}

func TestRedesignIssuePreviewShowsInactiveAge(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	preview := strings.Join(renderPreview(demo.Queue()[4], 60, darkTheme), "\n")
	if !strings.Contains(preview, "Inactive 9d") || !strings.Contains(preview, "Document retry behavior") {
		t.Fatalf("issue preview omits inactivity or description:\n%s", preview)
	}
}

func TestRedesignBlockedPreviewNamesFailedCheck(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	preview := strings.Join(renderPreview(demo.Queue()[3], 60, darkTheme), "\n")
	if !strings.Contains(preview, "Checks ✓✓✗✓ · failed: integration-check") {
		t.Fatalf("blocked preview does not identify its failed check:\n%s", preview)
	}
}

func TestRedesignWorkflowTimelineMatchesMissingRunAge(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	preview := strings.Join(renderPreview(demo.Queue()[5], 60, darkTheme), "\n")
	for _, want := range []string{
		"NO RUN FOR 3 DAYS",
		"Mon   Tue   Wed   Thu   Fri   Sat",
		"██    ██    ██    ┌┐    ┌┐    ┌┐",
		"██    ██    ██    └┘    └┘    └┘",
		"Expected   daily, 02:00 UTC",
		"Last run   Wednesday",
	} {
		if !strings.Contains(preview, want) {
			t.Errorf("workflow preview omits %q:\n%s", want, preview)
		}
	}
}

func TestRedesignDetailUsesSelectedItemKind(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	model := NewModel(demo.Queue())
	model.width, model.height = 120, 40
	model.cursor = len(model.visibleItems()) - 1
	model, _ = updateKey(model, "enter")
	got := sanitizeText(render(model))
	for _, want := range []string{
		"nightly.yml",
		"Next: View workflow",
		"Mon   Tue   Wed   Thu   Fri   Sat",
		"Expected   daily, 02:00 UTC",
		"Last run   Wednesday",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("workflow detail omits %q:\n%s", want, got)
		}
	}
}

func TestRedesignFilterShowsCursorAndMatchCount(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	model := NewModel(demo.Queue())
	model.width, model.height = 80, 24
	model.filter, model.filtering = "login", true
	got := sanitizeText(render(model))
	for _, want := range []string{"Filter: login▏", "1 of 6", "enter apply", "esc cancel"} {
		if !strings.Contains(got, want) {
			t.Errorf("filter state omits %q:\n%s", want, got)
		}
	}
}

func TestRedesignQueueSignalsHiddenItemsAndKeepsSelectionVisible(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	model := NewModel(demo.Queue())
	model.width, model.height = 60, 15
	model.cursor = len(model.visibleItems()) - 1
	rendered := render(model)
	got := sanitizeText(rendered)
	if !strings.Contains(got, "↑ ") || !strings.Contains(got, "▌ nightly.yml") {
		t.Fatalf("queue does not signal hidden items or show the selected title:\n%s", rendered)
	}
	if lines := strings.Split(rendered, "\n"); len(lines) != model.height {
		t.Fatalf("rendered %d rows at %dx%d", len(lines), model.width, model.height)
	}
}

func TestRedesignQueueShowsReasonImmediatelyBelowTitle(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	model := NewModel(demo.Queue())
	model.width, model.height = 80, 24
	rendered := strings.Split(render(model), "\n")
	for index, line := range rendered {
		line = sanitizeText(line)
		if strings.Contains(line, "▌ Limit login attempts") {
			if index+1 >= len(rendered) ||
				!strings.Contains(sanitizeText(rendered[index+1]), "sample/api #42 · review requested") {
				t.Fatalf("reason is not on the line below the selected title:\n%s", strings.Join(rendered, "\n"))
			}
			if strings.Contains(sanitizeText(strings.Join(rendered, "\n")), "Next:") {
				t.Fatalf("queue list contains a preview-only Next action:\n%s", strings.Join(rendered, "\n"))
			}
			return
		}
	}
	t.Fatalf("selected title is missing:\n%s", strings.Join(rendered, "\n"))
}

func TestRedesignDividerAndFooterUseSecondaryColor(t *testing.T) {
	t.Setenv("NO_COLOR", "")
	model := NewModel(demo.Queue())
	model.width, model.height = 120, 30
	screen := render(model)
	lines := strings.Split(screen, "\n")
	lastLine := lines[len(lines)-1]
	if strings.Contains(lastLine, "│") {
		t.Fatalf("divider extends into the footer: %q", lastLine)
	}
	if !strings.Contains(screen, themed(model.theme.Divider, "│")) {
		t.Fatal("wide divider does not use the divider color")
	}
	wantFooter := " " + footerHints(model.theme,
		[2]string{"j/k", "move"}, [2]string{"enter", "open"}, [2]string{"/", "filter"},
		[2]string{"?", "help"}, [2]string{"q/ctrl+c", "quit"})
	if lastLine != wantFooter {
		t.Fatalf("footer hints do not use the secondary color: %q", lastLine)
	}
}

func TestSelectedWideRowsUseExactThemeBackgroundWidth(t *testing.T) {
	t.Setenv("NO_COLOR", "")
	model := NewModel(demo.Queue())
	model.width, model.height = 120, 30
	model.cursor = len(model.visibleItems()) - 1

	for _, test := range []struct {
		name       string
		background tea.BackgroundColorMsg
		rgb        string
	}{
		{name: "dark", background: tea.BackgroundColorMsg{Color: color.RGBA{A: 255}}, rgb: "26;36;64"},
		{name: "light", background: tea.BackgroundColorMsg{Color: color.RGBA{R: 255, G: 255, B: 255, A: 255}}, rgb: "220;227;234"},
	} {
		t.Run(test.name, func(t *testing.T) {
			updated, _ := model.Update(test.background)
			screen := render(updated.(Model))
			for _, needle := range []string{
				"▌ nightly.yml",
				"▌ demo/backup · scheduled run missing",
			} {
				found := false
				for _, line := range strings.Split(screen, "\n") {
					if !strings.Contains(sanitizeText(line), needle) {
						continue
					}
					found = true
					backgroundWidth := 0
					for _, run := range parseTerminalRuns(line) {
						if run.background == test.rgb {
							backgroundWidth += lipgloss.Width(run.text)
						}
					}
					if backgroundWidth != 70 {
						t.Errorf("selected row %q has %d background cells, want 70", needle, backgroundWidth)
					}
					break
				}
				if !found {
					t.Errorf("selected row %q is missing:\n%s", needle, screen)
				}
			}
		})
	}

	t.Setenv("NO_COLOR", "1")
	if screen := render(model); strings.Contains(screen, "\x1b[48;2;") {
		t.Fatal("NO_COLOR render still contains a selection background")
	}
}

func TestReasonEmphasisUsesTypedPartsAndGroup(t *testing.T) {
	t.Setenv("NO_COLOR", "")
	items := demo.Queue()
	blocked := items[3]
	if parts := blocked.ReasonParts; parts == nil || parts.Prefix+parts.Emphasis+parts.Suffix != blocked.Reason {
		t.Fatalf("typed reason parts do not preserve the original text: %#v", blocked.ReasonParts)
	}
	rendered := renderReason(blocked, darkTheme, false)
	if !strings.Contains(rendered, themed(darkTheme.Failure, "CI failed")) ||
		strings.Contains(rendered, themed(darkTheme.Failure, ": integration-check")) {
		t.Fatalf("blocked reason emphasis does not isolate CI failed:\n%s", rendered)
	}

	quiet := items[5]
	if parts := quiet.ReasonParts; parts == nil || parts.Prefix+parts.Emphasis+parts.Suffix != quiet.Reason {
		t.Fatalf("typed workflow reason parts do not preserve the original text: %#v", quiet.ReasonParts)
	}
	quiet.Group = domain.WaitingForYou
	wrongGroup := renderReason(quiet, darkTheme, false)
	if strings.Contains(wrongGroup, themed(darkTheme.Warning, "run missing")) {
		t.Fatal("reason phrase received warning color outside its stalled group")
	}
}

func TestRedesignHelpGroupsWorkingKeys(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	model := NewModel(demo.Queue())
	model.width, model.height = 80, 24
	model, _ = updateKey(model, "?")
	got := render(model)
	for _, want := range []string{"Move", "Open", "Filter", "Exit", "j/k", "g/G", "ctrl+c"} {
		if !strings.Contains(got, want) {
			t.Errorf("queue help omits %q:\n%s", want, got)
		}
	}
}

func TestRedesignRendersStayWithinRequestedDimensions(t *testing.T) {
	sizes := []struct {
		width, height int
	}{
		{60, 15},
		{80, 24},
		{120, 30},
		{120, 40},
		{200, 60},
	}
	themes := []struct {
		name       string
		noColor    string
		background tea.BackgroundColorMsg
	}{
		{name: "dark", background: tea.BackgroundColorMsg{Color: color.RGBA{A: 255}}},
		{name: "light", background: tea.BackgroundColorMsg{Color: color.RGBA{R: 255, G: 255, B: 255, A: 255}}},
		{name: "no color", noColor: "1", background: tea.BackgroundColorMsg{Color: color.RGBA{A: 255}}},
	}
	states := []struct {
		name    string
		prepare func(*Model)
	}{
		{name: "queue", prepare: func(*Model) {}},
		{name: "detail", prepare: func(model *Model) {
			model.screen = DetailScreen
			model.cursor = len(model.visibleItems()) - 1
		}},
		{name: "help", prepare: func(model *Model) {
			model.screen = HelpScreen
			model.helpReturnTo = QueueScreen
		}},
		{name: "filter", prepare: func(model *Model) {
			model.filter = "login"
			model.filtering = true
		}},
		{name: "empty", prepare: func(model *Model) {
			model.filter = "not-in-sample"
		}},
	}
	for _, size := range sizes {
		for _, theme := range themes {
			for _, state := range states {
				t.Run(theme.name+"/"+fmt.Sprintf("%dx%d", size.width, size.height)+"/"+state.name, func(t *testing.T) {
					t.Setenv("NO_COLOR", theme.noColor)
					model := NewModel(demo.Queue())
					model.width, model.height = size.width, size.height
					state.prepare(&model)
					updated, _ := model.Update(theme.background)
					got := render(updated.(Model))
					rows := strings.Split(got, "\n")
					if len(rows) != size.height {
						t.Fatalf("rendered %d rows, want %d:\n%s", len(rows), size.height, got)
					}
					for row, line := range rows {
						if width := lipgloss.Width(line); width > size.width {
							t.Errorf("row %d is %d cells wide, want at most %d: %q", row+1, width, size.width, line)
						}
					}
				})
			}
		}
	}
}
