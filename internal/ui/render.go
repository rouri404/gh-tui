package ui

import (
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"charm.land/lipgloss/v2"
	"github.com/rivo/uniseg"
	"github.com/rouri404/gh-tui/internal/domain"
)

func render(m Model) string {
	if m.width < 60 || m.height < 15 {
		return " Terminal too small\n Minimum: 60 columns x 15 rows.\n Press q or Ctrl+C to quit."
	}

	if m.loading {
		return renderLoading(m)
	}

	items := m.visibleItems()
	if m.confirm != nil {
		return renderConfirm(m)
	}
	switch m.screen {
	case DetailScreen:
		return renderDetail(m, items)
	case HelpScreen:
		return renderHelp(m)
	}
	if m.width >= 120 {
		return renderWideQueue(m, items)
	}
	return renderNarrowQueue(m, items)
}

func renderNarrowQueue(m Model, items []domain.QueueItem) string {
	width := m.width - 2
	bodyHeight := m.height - 4
	list, selectedLine, itemRanges := renderList(m, items, width)
	list = scrollQueueLines(list, selectedLine, itemRanges, bodyHeight, m.theme)

	lines := []string{headerLine(width, m.items, false, m.theme), ""}
	for i := 0; i < bodyHeight; i++ {
		if i < len(list) {
			lines = append(lines, marginLine(list[i]))
		} else {
			lines = append(lines, "")
		}
	}
	lines = append(lines, "", marginLine(footer(m, items, width)))
	return strings.Join(lines, "\n")
}

func renderSiteMobileState(m Model) string {
	items := m.visibleItems()
	if len(items) == 0 {
		return fitWidth(noMatchesMessage(m.filter), 40)
	}
	m.cursor = min(max(0, m.cursor), len(items)-1)
	item := selectedItem(items, m.cursor)
	brand := tuiWordmark(m.theme)
	position := fmt.Sprintf("%d/%d", m.cursor+1, len(items))
	header := padWidth(brand+"  "+position, 40)
	symbol, label, groupStyle := groupPresentation(item.Group, m.theme)

	lines := []string{
		header,
		"",
		themed(groupStyle, bold(symbol+" "+label)),
		queueTitleLine(item, 40, m.theme, true),
		"  " + themed(m.theme.Secondary, itemReference(item)),
		"  " + renderReason(item, m.theme, false),
		"",
		themed(m.theme.Highlight, "Next: ") + sanitizeText(item.Action),
		themed(m.theme.Secondary, "J next  K previous  G last"),
	}
	return strings.Join(lines, "\n")
}

func renderWideQueue(m Model, items []domain.QueueItem) string {
	listWidth := 70
	previewWidth := m.width - listWidth - 7
	bodyHeight := m.height - 4

	list, selectedLine, itemRanges := renderList(m, items, listWidth)
	list = scrollQueueLines(list, selectedLine, itemRanges, bodyHeight, m.theme)
	preview := compactLines(renderPreview(selectedItem(items, m.cursor), previewWidth, m.theme), bodyHeight)
	brand := tuiWordmark(m.theme)
	count := itemCount(len(items))
	leftHeader := brand + strings.Repeat(" ", max(1, listWidth-lipgloss.Width(brand)-lipgloss.Width(count))) + count
	leftHeader = padWidth(leftHeader, listWidth)

	lines := []string{splitLine(leftHeader, renderQueueSummary(items, m.theme), listWidth, m.theme)}
	lines = append(lines, splitLine("", "", listWidth, m.theme))
	for i := 0; i < bodyHeight; i++ {
		left, right := "", ""
		if i < len(list) {
			left = list[i]
		}
		if i < len(preview) {
			right = preview[i]
		}
		lines = append(lines, splitLine(left, right, listWidth, m.theme))
	}
	lines = append(lines,
		"",
		marginLine(footer(m, items, m.width-2)),
	)

	return strings.Join(lines, "\n")
}

type itemLineRange struct {
	start int
	end   int
}

func renderList(m Model, items []domain.QueueItem, width int) ([]string, int, []itemLineRange) {
	if len(items) == 0 {
		return []string{fitWidth(noMatchesMessage(m.filter), width)}, -1, nil
	}

	counts := make(map[domain.QueueGroup]int)
	for _, item := range items {
		counts[item.Group]++
	}

	lines := make([]string, 0, len(items)*2+len(counts)*2)
	selectedLine := -1
	itemRanges := make([]itemLineRange, 0, len(items))
	var lastGroup domain.QueueGroup
	groupCount := len(counts)
	compactGroups := len(items)*2+groupCount+max(0, groupCount-1) > m.height-4
	for _, i := range queueItemOrder(items) {
		item := items[i]
		if item.Group != lastGroup {
			if len(lines) > 0 && !compactGroups {
				lines = append(lines, "")
			}
			lines = append(lines, renderGroupHeader(item.Group, counts[item.Group], width, m.theme))
			lastGroup = item.Group
		}

		selected := i == m.cursor
		if selected {
			selectedLine = len(lines)
		}
		itemStart := len(lines)
		lines = append(lines, queueTitleLine(item, width, m.theme, selected))
		lines = append(lines, referenceReasonLine(item, width, m.theme, selected))
		itemRanges = append(itemRanges, itemLineRange{start: itemStart, end: len(lines)})
	}
	return lines, selectedLine, itemRanges
}

func queueTitleLine(item domain.QueueItem, width int, theme colorTheme, selected bool) string {
	const markerWidth = 2
	age := formatAge(item.Age)
	ageWidth := uniseg.StringWidth(age)
	titleWidth := max(0, width-markerWidth-ageWidth-2)
	title := fitWidth(sanitizeText(item.Title), titleWidth)
	gapWidth := max(1, width-markerWidth-uniseg.StringWidth(title)-ageWidth-1)
	padding := strings.Repeat(" ", gapWidth)
	trailing := " "

	marker := "  "
	if selected {
		marker = selectedThemed(theme, theme.Highlight, true, "▌ ")
	}
	return marker +
		selectedTitle(theme, selected, title) +
		selectedThemed(theme, lipgloss.NewStyle(), selected, padding) +
		selectedThemed(theme, theme.Secondary, selected, age) +
		selectedThemed(theme, lipgloss.NewStyle(), selected, trailing)
}

func queueItemOrder(items []domain.QueueItem) []int {
	groups := []domain.QueueGroup{
		domain.WaitingForYou,
		domain.ReadyToMerge,
		domain.YourPRsBlocked,
		domain.AssignedToYou,
		domain.QuietlyStalled,
	}
	seen := make(map[domain.QueueGroup]bool, len(groups))
	for _, group := range groups {
		seen[group] = true
	}
	for _, item := range items {
		if !seen[item.Group] {
			groups = append(groups, item.Group)
			seen[item.Group] = true
		}
	}

	order := make([]int, 0, len(items))
	for _, group := range groups {
		for i, item := range items {
			if item.Group == group {
				order = append(order, i)
			}
		}
	}
	return order
}

func renderGroupHeader(group domain.QueueGroup, count, width int, theme colorTheme) string {
	symbol, label, style := groupPresentation(group, theme)
	name := symbol + " " + label
	countText := fmt.Sprint(count)
	ruleWidth := max(0, width-uniseg.StringWidth(name)-2-uniseg.StringWidth(countText)-1)
	return themed(style, bold(name)) + "  " +
		themed(theme.Secondary, bold(countText)) + " " +
		themed(theme.Divider, strings.Repeat("─", ruleWidth))
}

func groupPresentation(group domain.QueueGroup, theme colorTheme) (string, string, lipgloss.Style) {
	switch group {
	case domain.WaitingForYou:
		return "●", string(group), theme.Highlight
	case domain.ReadyToMerge:
		return "✓", string(group), theme.Success
	case domain.YourPRsBlocked:
		return "✗", string(group), theme.Failure
	case domain.AssignedToYou:
		return "○", string(group), theme.Secondary
	case domain.QuietlyStalled:
		return "▯", string(group), theme.Warning
	default:
		return "○", sanitizeText(string(group)), theme.Secondary
	}
}

func reasonStyle(group domain.QueueGroup, theme colorTheme) lipgloss.Style {
	switch group {
	case domain.YourPRsBlocked:
		return theme.Failure
	case domain.QuietlyStalled:
		return theme.Warning
	default:
		return theme.Secondary
	}
}

func itemReference(item domain.QueueItem) string {
	repository := sanitizeText(item.Repository)
	if item.Number > 0 {
		return repository + " #" + fmt.Sprint(item.Number)
	}
	return repository
}

func renderReason(item domain.QueueItem, theme colorTheme, selected bool) string {
	if item.ReasonParts == nil || item.ReasonParts.Emphasis == "" {
		return selectedThemed(theme, theme.Secondary, selected, sanitizeText(item.Reason))
	}
	parts := item.ReasonParts
	emphasisStyle := reasonStyle(item.Group, theme)
	return selectedThemed(theme, theme.Secondary, selected, sanitizeText(parts.Prefix)) +
		selectedThemed(theme, emphasisStyle, selected, sanitizeText(parts.Emphasis)) +
		selectedThemed(theme, theme.Secondary, selected, sanitizeText(parts.Suffix))
}

func referenceReasonLine(item domain.QueueItem, width int, theme colorTheme, selected bool) string {
	reference := itemReference(item)
	prefix := reference + " · "
	contentWidth := max(0, width-2)
	plain := prefix + sanitizeText(item.Reason)
	if uniseg.StringWidth(plain) > contentWidth {
		return padWidth("  "+fitWidth(plain, contentWidth), width)
	}
	padding := strings.Repeat(" ", max(0, contentWidth-uniseg.StringWidth(plain)))
	marker := "  "
	if selected {
		marker = selectedThemed(theme, theme.Highlight, true, "▌ ")
	}
	return marker +
		selectedThemed(theme, theme.Secondary, selected, prefix) +
		renderReason(item, theme, selected) +
		selectedThemed(theme, lipgloss.NewStyle(), selected, padding)
}

func referenceActionLine(item domain.QueueItem, width int, theme colorTheme) string {
	reference := itemReference(item)
	action := sanitizeText(item.Action)
	plain := reference + " · Next: " + action
	fitted := fitWidth(plain, width)
	if fitted != plain {
		return fitted
	}
	return reference + " · " + themed(theme.Highlight, "Next: ") + action
}

func renderPreview(item domain.QueueItem, width int, theme colorTheme) []string {
	if item.ID == "" {
		return []string{fitWidth(noMatchesMessage(""), width)}
	}
	titleLines := wrapText(sanitizeText(item.Title), width)
	for i := range titleLines {
		titleLines[i] = bold(titleLines[i])
	}
	if item.Kind == domain.Workflow {
		return renderWorkflowPreview(item, width, theme, titleLines)
	}
	lines := append(titleLines, "")
	lines = append(lines, referenceActionLine(item, width, theme))
	switch item.Kind {
	case domain.PullRequest:
		lines = append(lines,
			themed(theme.Secondary, fmt.Sprintf("%s · +%d -%d · %d files",
				formatAge(item.Age), item.Changes.Additions, item.Changes.Deletions, item.Changes.Files)),
			renderChecks(item.Checks, width, theme),
		)
	case domain.Issue:
		lines = append(lines, themed(theme.Secondary, "Inactive "+formatAge(item.Age)))
	}
	if item.Reason != "" {
		lines = append(lines, fitWidth(renderReason(item, theme, false), width))
	}
	lines = append(lines, "")
	lines = append(lines, wrapText(sanitizeText(item.Details), width)...)
	if item.URL != "" {
		lines = append(lines, "")
		for _, line := range wrapText(sanitizeText(item.URL), width) {
			lines = append(lines, themed(theme.Secondary, line))
		}
	}
	return lines
}

func renderWorkflowPreview(item domain.QueueItem, width int, theme colorTheme, titleLines []string) []string {
	schedule := item.Schedule
	if schedule == nil || schedule.Interval <= 0 {
		return append(titleLines, themed(theme.Secondary, "Schedule unavailable"))
	}
	days, completed, missed := workflowHistory(item)
	branch := sanitizeText(schedule.Branch)
	repository := itemReference(item)
	if branch != "" {
		repository += " · " + branch
	}
	lines := append(titleLines, repository, "")
	daysText := fmt.Sprintf("%d DAYS", missed)
	if missed == 1 {
		daysText = "1 DAY"
	}
	lines = append(lines, bold(themed(theme.Warning, fitWidth("NO RUN FOR "+daysText, width))), "")
	lines = append(lines, workflowDayLabels(days), workflowTimelineRow(days, completed, true, theme),
		workflowTimelineRow(days, completed, false, theme), "")
	lines = append(lines,
		themed(theme.Secondary, "Expected   ")+scheduledExpected(schedule.Expected),
		themed(theme.Secondary, "Last run   ")+lastWorkflowDay(days, completed),
		"",
	)
	lines = append(lines, wrapText(sanitizeText(item.Details), width)...)
	lines = append(lines, "", themed(theme.Highlight, "Next: ")+sanitizeText(item.Action))
	return lines
}

func workflowHistory(item domain.QueueItem) ([]string, int, int) {
	schedule := item.Schedule
	historyDays := min(max(0, schedule.HistoryDays), 6)
	missedDays := min(historyDays, max(0, int(item.Age/schedule.Interval)))
	days := []string{"Mon", "Tue", "Wed", "Thu", "Fri", "Sat"}[:historyDays]
	return days, historyDays - missedDays, missedDays
}

func workflowDayLabels(days []string) string {
	var line strings.Builder
	for i, day := range days {
		if i > 0 {
			line.WriteString(strings.Repeat(" ", 3))
		}
		line.WriteString(day)
	}
	return line.String()
}

func workflowTimelineRow(days []string, completed int, upper bool, theme colorTheme) string {
	var line strings.Builder
	for i := range days {
		mark, style := "└┘", theme.Warning
		if i < completed {
			mark, style = "██", theme.Success
		} else if upper {
			mark = "┌┐"
		}
		line.WriteString(themed(style, mark))
		if i < len(days)-1 {
			line.WriteString("    ")
		}
	}
	return line.String()
}

func scheduledExpected(expected string) string {
	expected = sanitizeText(expected)
	if strings.HasSuffix(expected, " daily") {
		return "daily, " + strings.TrimSuffix(expected, " daily")
	}
	return expected
}

func lastWorkflowDay(days []string, completed int) string {
	if completed <= 0 || completed > len(days) {
		return "Unknown"
	}
	return []string{"Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"}[completed-1]
}

func renderChecks(checks []domain.Check, width int, theme colorTheme) string {
	if len(checks) == 0 {
		return themed(theme.Secondary, "No checks")
	}
	var symbols, plainSymbols, failures []string
	running := 0
	for _, check := range checks {
		switch check.Status {
		case domain.CheckPassed:
			symbols = append(symbols, themed(theme.Success, "✓"))
			plainSymbols = append(plainSymbols, "✓")
		case domain.CheckFailed:
			symbols = append(symbols, themed(theme.Failure, "✗"))
			plainSymbols = append(plainSymbols, "✗")
			failures = append(failures, sanitizeText(check.Name))
		case domain.CheckRunning:
			symbols = append(symbols, themed(theme.Secondary, "○"))
			plainSymbols = append(plainSymbols, "○")
			running++
		}
	}
	line := "Checks " + strings.Join(plainSymbols, "")
	if len(failures) > 0 {
		line += " · failed: " + strings.Join(failures, ", ")
	}
	if running > 0 {
		line += fmt.Sprintf(" · %d running", running)
	}
	if fitWidth(line, width) != line {
		return fitWidth(line, width)
	}
	line = "Checks " + strings.Join(symbols, "")
	if len(failures) > 0 {
		line += " · failed: " + themed(theme.Failure, strings.Join(failures, ", "))
	}
	if running > 0 {
		line += fmt.Sprintf(" · %d running", running)
	}
	return line
}

func renderDetail(m Model, items []domain.QueueItem) string {
	width := m.width - 2
	body := renderPreview(selectedItem(items, m.cursor), width, m.theme)
	hints := [][2]string{{"esc", "back"}, {"?", "help"}, {"q/ctrl+c", "quit"}}
	hints = append(itemHints(m, items), hints...)
	text := footerHints(m.theme, hints...)
	if m.notice != "" {
		text = fitWidth(themed(m.theme.Warning, m.notice), width)
	}
	return renderPage(m, compactLines(body, m.height-4), text)
}

func renderHelp(m Model) string {
	var body []string
	switch m.helpReturnTo {
	case DetailScreen:
		body = []string{
			bold(themed(m.theme.Secondary, "Open")),
			"  esc return to item",
			"  ? return to item",
			bold(themed(m.theme.Secondary, "Exit")),
			"  q or ctrl+c: quit",
		}
	default:
		body = []string{
			bold(themed(m.theme.Secondary, "Move")),
			"  j/k or up/down: move",
			"  g/G: first/last item",
			bold(themed(m.theme.Secondary, "Open")),
			"  enter: selected item",
			"  live: o web, a approve, m merge, c comment",
			bold(themed(m.theme.Secondary, "Filter")),
			"  /: start; esc: clear",
			bold(themed(m.theme.Secondary, "Exit")),
			"  q or ctrl+c: quit",
		}
	}
	return renderPage(m, body, footerHints(m.theme,
		[2]string{"esc", "back"}, [2]string{"?", "return"}, [2]string{"q/ctrl+c", "quit"}))
}

func renderPage(m Model, body []string, footerText string) string {
	width := m.width - 2
	bodyHeight := m.height - 4
	lines := []string{headerLine(width, m.items, m.width >= 120, m.theme), ""}
	for i := 0; i < bodyHeight; i++ {
		if i < len(body) {
			lines = append(lines, marginLine(body[i]))
		} else {
			lines = append(lines, "")
		}
	}
	lines = append(lines, "", marginLine(footerText))
	return strings.Join(lines, "\n")
}

func headerLine(width int, items []domain.QueueItem, summary bool, theme colorTheme) string {
	brand := tuiWordmark(theme)
	countText := itemCount(len(items))
	if summary {
		countText = headerSummary(items)
	}
	spaces := max(1, width-lipgloss.Width(brand)-lipgloss.Width(countText))
	return marginLine(brand + strings.Repeat(" ", spaces) + countText)
}

func headerSummary(items []domain.QueueItem) string {
	counts := make(map[domain.QueueGroup]int)
	for _, item := range items {
		counts[item.Group]++
	}
	parts := []string{itemCount(len(items))}
	for _, summary := range []struct {
		group domain.QueueGroup
		label string
	}{
		{domain.WaitingForYou, "waiting"},
		{domain.YourPRsBlocked, "blocked"},
		{domain.QuietlyStalled, "silent"},
	} {
		if count := counts[summary.group]; count > 0 {
			parts = append(parts, fmt.Sprintf("%d %s", count, summary.label))
		}
	}
	return strings.Join(parts, " · ")
}

func renderQueueSummary(items []domain.QueueItem, theme colorTheme) string {
	counts := make(map[domain.QueueGroup]int)
	for _, item := range items {
		counts[item.Group]++
	}
	parts := make([]string, 0, 3)
	for _, summary := range []struct {
		group domain.QueueGroup
		label string
		style lipgloss.Style
	}{
		{domain.WaitingForYou, "waiting", theme.Highlight},
		{domain.YourPRsBlocked, "blocked", theme.Failure},
		{domain.QuietlyStalled, "silent", theme.Warning},
	} {
		if count := counts[summary.group]; count > 0 {
			parts = append(parts, themed(summary.style, fmt.Sprintf("%d %s", count, summary.label)))
		}
	}
	return strings.Join(parts, "   ")
}

func tuiWordmark(theme colorTheme) string {
	return themed(theme.Highlight, ">_") + " " + bold("gh-tui")
}

func itemCount(count int) string {
	if count == 1 {
		return "1 item"
	}
	return fmt.Sprintf("%d items", count)
}

func formatAge(age time.Duration) string {
	if age <= 0 {
		return "now"
	}
	if age >= 24*time.Hour {
		return fmt.Sprintf("%dd", int(age/(24*time.Hour)))
	}
	return fmt.Sprintf("%dh", max(1, int(age/time.Hour)))
}

func noMatchesMessage(filter string) string {
	filter = sanitizeText(filter)
	if filter == "" {
		return "No matching items. Esc clears the filter."
	}
	return fmt.Sprintf("No matches for %q. Esc clears the filter.", filter)
}

func footer(m Model, items []domain.QueueItem, width int) string {
	if m.filtering {
		return filterFooter(m, items, true, width)
	}
	if m.filter != "" {
		return filterFooter(m, items, false, width)
	}
	if m.notice != "" {
		return fitWidth(themed(m.theme.Warning, m.notice), width)
	}
	hints := [][2]string{{"j/k", "move"}, {"enter", "open"}}
	hints = append(hints, itemHints(m, items)...)
	hints = append(hints, [2]string{"/", "filter"}, [2]string{"?", "help"}, [2]string{"q/ctrl+c", "quit"})
	// On narrow terminals drop the least urgent hints; help still lists them.
	for _, drop := range []string{"/", "enter", "j/k"} {
		if lipgloss.Width(footerHints(m.theme, hints...)) <= width {
			break
		}
		hints = slices.DeleteFunc(hints, func(hint [2]string) bool { return hint[0] == drop })
	}
	return footerHints(m.theme, hints...)
}

func itemHints(m Model, items []domain.QueueItem) [][2]string {
	var hints [][2]string
	if action, ok := m.actionFor(selectedItem(items, m.cursor)); ok {
		hints = append(hints, [2]string{actionKey(action), string(action)})
	}
	if m.canComment(selectedItem(items, m.cursor)) {
		hints = append(hints, [2]string{"c", "comment"})
	}
	if canOpen(m, items) {
		hints = append(hints, [2]string{"o", "web"})
	}
	return hints
}

func canOpen(m Model, items []domain.QueueItem) bool {
	return m.opener != nil && selectedItem(items, m.cursor).URL != ""
}

func footerHints(theme colorTheme, hints ...[2]string) string {
	rendered := make([]string, len(hints))
	for i, hint := range hints {
		rendered[i] = bold(hint[0]) + themed(theme.Secondary, " "+hint[1])
	}
	return strings.Join(rendered, "   ")
}

func filterFooter(m Model, items []domain.QueueItem, editing bool, width int) string {
	const prefix = "Filter: "
	count := fmt.Sprintf("%d of %d", len(items), len(m.items))
	actionHints := [][2]string{{"esc", "clear"}}
	if editing {
		actionHints = [][2]string{{"enter", "apply"}, {"esc", "cancel"}}
	}
	actions := make([]string, len(actionHints))
	plainActions := make([]string, len(actionHints))
	for i, action := range actionHints {
		actions[i] = bold(action[0]) + themed(m.theme.Secondary, " "+action[1])
		plainActions[i] = action[0] + " " + action[1]
	}
	actionText := strings.Join(actions, "  ")
	plainActionText := strings.Join(plainActions, "  ")
	suffix := "  " + count + "  " + plainActionText
	filterWidth := width - uniseg.StringWidth(prefix) - uniseg.StringWidth(suffix)
	if filterWidth <= 0 {
		return fitWidth(suffix, width)
	}
	query := fitSuffix(sanitizeText(m.filter), max(0, filterWidth-1))
	cursor := ""
	if editing {
		cursor = themed(m.theme.Highlight, "▏")
	}
	return themed(m.theme.Secondary, prefix) + query + cursor +
		themed(m.theme.Secondary, "  "+count+"  ") + actionText
}

func fitSuffix(text string, width int) string {
	if width <= 0 {
		return ""
	}
	if uniseg.StringWidth(text) <= width {
		return text
	}
	if width == 1 {
		return "…"
	}
	graphemes := uniseg.NewGraphemes(text)
	clusters := make([]string, 0, len(text))
	for graphemes.Next() {
		clusters = append(clusters, graphemes.Str())
	}
	targetWidth := width - 1
	var suffix []string
	suffixWidth := 0
	for i := len(clusters) - 1; i >= 0; i-- {
		clusterWidth := uniseg.StringWidth(clusters[i])
		if suffixWidth+clusterWidth > targetWidth {
			break
		}
		suffix = append(suffix, clusters[i])
		suffixWidth += clusterWidth
	}
	for left, right := 0, len(suffix)-1; left < right; left, right = left+1, right-1 {
		suffix[left], suffix[right] = suffix[right], suffix[left]
	}
	return "…" + strings.Join(suffix, "")
}

func marginLine(text string) string {
	if text == "" {
		return ""
	}
	return " " + text
}

func splitLine(left, right string, leftWidth int, theme colorTheme) string {
	line := " " + padWidth(left, leftWidth) + "  " + themed(theme.Divider, "│")
	if right != "" {
		line += "  " + right
	}
	return line
}

func scrollQueueLines(lines []string, selectedLine int, itemRanges []itemLineRange, height int, theme colorTheme) []string {
	if height <= 0 {
		return nil
	}
	if len(lines) <= height {
		return lines
	}
	windowHeight := height
	start := queueWindowStart(selectedLine, windowHeight, len(lines))
	for range 3 {
		end := start + windowHeight
		before, after := itemsOutsideWindow(itemRanges, start, end)
		nextHeight := height
		if before > 0 {
			nextHeight--
		}
		if after > 0 {
			nextHeight--
		}
		nextHeight = max(1, nextHeight)
		nextStart := queueWindowStart(selectedLine, nextHeight, len(lines))
		if nextHeight == windowHeight && nextStart == start {
			break
		}
		windowHeight, start = nextHeight, nextStart
	}
	end := min(len(lines), start+windowHeight)
	before, after := itemsOutsideWindow(itemRanges, start, end)
	out := make([]string, 0, height)
	if before > 0 {
		out = append(out, themed(theme.Secondary, fmt.Sprintf("↑ %d more", before)))
	}
	out = append(out, lines[start:end]...)
	if after > 0 {
		out = append(out, themed(theme.Secondary, fmt.Sprintf("↓ %d more", after)))
	}
	return out
}

func queueWindowStart(selectedLine, height, lineCount int) int {
	if height >= lineCount {
		return 0
	}
	start := 0
	if selectedLine >= 0 {
		start = max(0, selectedLine-height/2)
	}
	return min(start, lineCount-height)
}

func itemsOutsideWindow(ranges []itemLineRange, start, end int) (int, int) {
	before, after := 0, 0
	for _, item := range ranges {
		if item.end <= start {
			before++
		} else if item.start >= end {
			after++
		}
	}
	return before, after
}

func selectedItem(items []domain.QueueItem, cursor int) domain.QueueItem {
	if len(items) == 0 {
		return domain.QueueItem{}
	}
	if cursor < 0 {
		cursor = 0
	}
	if cursor >= len(items) {
		cursor = len(items) - 1
	}
	return items[cursor]
}

func fitWidth(text string, width int) string {
	if width <= 0 {
		return ""
	}
	if uniseg.StringWidth(text) <= width {
		return text
	}
	if width == 1 {
		return "…"
	}
	target := width - 1
	var out strings.Builder
	cellWidth := 0
	graphemes := uniseg.NewGraphemes(text)
	for graphemes.Next() {
		cluster := graphemes.Str()
		clusterWidth := uniseg.StringWidth(cluster)
		if cellWidth+clusterWidth > target {
			break
		}
		out.WriteString(cluster)
		cellWidth += clusterWidth
	}
	out.WriteRune('…')
	return out.String()
}

func padWidth(text string, width int) string {
	return text + strings.Repeat(" ", max(0, width-lipgloss.Width(text)))
}

func wrapText(text string, width int) []string {
	if text == "" || width <= 0 {
		return nil
	}
	var lines []string
	var current strings.Builder
	currentWidth := 0
	for _, word := range strings.Fields(text) {
		wordWidth := uniseg.StringWidth(word)
		if currentWidth > 0 && currentWidth+1+wordWidth <= width {
			current.WriteByte(' ')
			current.WriteString(word)
			currentWidth += 1 + wordWidth
			continue
		}
		if currentWidth > 0 {
			lines = append(lines, current.String())
			current.Reset()
			currentWidth = 0
		}
		if wordWidth <= width {
			current.WriteString(word)
			currentWidth = wordWidth
			continue
		}
		parts := splitText(word, width)
		lines = append(lines, parts[:len(parts)-1]...)
		current.WriteString(parts[len(parts)-1])
		currentWidth = uniseg.StringWidth(parts[len(parts)-1])
	}
	if currentWidth > 0 {
		lines = append(lines, current.String())
	}
	return lines
}

func splitText(text string, width int) []string {
	var parts []string
	var current strings.Builder
	currentWidth := 0
	graphemes := uniseg.NewGraphemes(text)
	for graphemes.Next() {
		cluster := graphemes.Str()
		clusterWidth := uniseg.StringWidth(cluster)
		if currentWidth > 0 && currentWidth+clusterWidth > width {
			parts = append(parts, current.String())
			current.Reset()
			currentWidth = 0
		}
		if clusterWidth > width {
			parts = append(parts, "…")
			continue
		}
		current.WriteString(cluster)
		currentWidth += clusterWidth
	}
	if current.Len() > 0 {
		parts = append(parts, current.String())
	}
	return parts
}

func sanitizeText(text string) string {
	var out strings.Builder
	for i := 0; i < len(text); {
		if text[i] == 0x1b {
			i = skipEscapeSequence(text, i+1)
			continue
		}
		r, size := utf8.DecodeRuneInString(text[i:])
		i += size
		if r == utf8.RuneError && size == 1 {
			continue
		}
		if unicode.Is(unicode.Cf, r) {
			continue
		}
		if unicode.IsSpace(r) {
			out.WriteByte(' ')
			continue
		}
		if unicode.IsControl(r) {
			continue
		}
		out.WriteRune(r)
	}
	return out.String()
}

func skipEscapeSequence(text string, i int) int {
	if i >= len(text) {
		return i
	}
	switch text[i] {
	case '[':
		i++
		for i < len(text) {
			char := text[i]
			i++
			if char >= 0x40 && char <= 0x7e {
				break
			}
		}
		return i
	case ']':
		i++
		for i < len(text) {
			if text[i] == 0x07 {
				return i + 1
			}
			if text[i] == 0x1b && i+1 < len(text) && text[i+1] == '\\' {
				return i + 2
			}
			i++
		}
		return len(text)
	default:
		return i + 1
	}
}

func compactLines(lines []string, height int) []string {
	if len(lines) <= height {
		return lines
	}
	return slices.DeleteFunc(slices.Clone(lines), func(line string) bool { return line == "" })
}
