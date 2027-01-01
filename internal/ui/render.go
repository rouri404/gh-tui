package ui

import (
	"fmt"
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

	items := m.visibleItems()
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

func renderWideQueue(m Model, items []domain.QueueItem) string {
	innerWidth := m.width - 2
	previewWidth := m.width * 2 / 5
	listWidth := innerWidth - previewWidth - 1
	bodyHeight := m.height - 4

	list, selectedLine, itemRanges := renderList(m, items, listWidth)
	list = scrollQueueLines(list, selectedLine, itemRanges, bodyHeight, m.theme)
	preview := renderPreview(selectedItem(items, m.cursor), previewWidth, m.theme)
	summary := headerSummary(m.items)

	lines := []string{
		splitLine(
			tuiWordmark(m.theme),
			strings.Repeat(" ", max(1, previewWidth-lipgloss.Width(summary)))+summary,
			listWidth,
			m.theme,
		),
		"",
	}
	for i := 0; i < bodyHeight; i++ {
		left, right := "", ""
		if i < len(list) {
			left = list[i]
		}
		if i < len(preview) {
			right = preview[i]
		}
		if left == "" && right == "" {
			lines = append(lines, "")
		} else {
			lines = append(lines, splitLine(left, right, listWidth, m.theme))
		}
	}
	lines = append(lines,
		"",
		marginLine(footer(m, items, innerWidth)),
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

		marker := "  "
		markerWidth := 2
		if i == m.cursor {
			marker = themed(m.theme.Highlight, "▌") + " "
			markerWidth = 2
			selectedLine = len(lines)
		}
		age := formatAge(item.Age)
		ageWidth := uniseg.StringWidth(age)
		titleWidth := max(0, width-markerWidth-ageWidth-1)
		title := fitWidth(sanitizeText(item.Title), titleWidth)
		if i == m.cursor {
			title = bold(title)
		}
		titleLine := marker + title
		if age != "" {
			titleLine += strings.Repeat(" ", max(1, width-markerWidth-uniseg.StringWidth(fitWidth(sanitizeText(item.Title), titleWidth))-ageWidth)) +
				themed(m.theme.Secondary, age)
		}
		itemStart := len(lines)
		lines = append(lines, titleLine)

		lines = append(lines, referenceReasonLine(item, width, m.theme))
		itemRanges = append(itemRanges, itemLineRange{start: itemStart, end: len(lines)})
	}
	return lines, selectedLine, itemRanges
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
	text := symbol + " " + label + "  " + fmt.Sprint(count)
	return themed(style, bold(fitWidth(text, width)))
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
	case domain.WaitingForYou:
		return theme.Highlight
	case domain.ReadyToMerge:
		return theme.Success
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

func referenceReasonLine(item domain.QueueItem, width int, theme colorTheme) string {
	reference := itemReference(item)
	reason := sanitizeText(item.Reason)
	available := max(0, width-5)
	reasonWidth := min(uniseg.StringWidth(reason), available/2)
	referenceWidth := min(uniseg.StringWidth(reference), available-reasonWidth)
	reasonWidth = min(uniseg.StringWidth(reason), available-referenceWidth)
	return "  " + fitWidth(reference, referenceWidth) + " · " +
		themed(reasonStyle(item.Group, theme), fitWidth(reason, reasonWidth))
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

func colorizeScheduleMarks(marks []string, completed int, theme colorTheme) string {
	for i := range marks {
		if i < completed {
			marks[i] = themed(theme.Success, marks[i])
		} else {
			marks[i] = themed(theme.Warning, marks[i])
		}
	}
	return strings.Join(marks, "   ")
}

func renderPreview(item domain.QueueItem, width int, theme colorTheme) []string {
	if item.ID == "" {
		return []string{fitWidth(noMatchesMessage(""), width)}
	}
	titleLines := wrapText(sanitizeText(item.Title), width)
	for i := range titleLines {
		titleLines[i] = bold(titleLines[i])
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
	case domain.Workflow:
		lines = append(lines, renderSchedule(item, width, theme)...)
	}
	if item.Kind != domain.Workflow && item.Reason != "" {
		lines = append(lines, themed(reasonStyle(item.Group, theme), fitWidth(sanitizeText(item.Reason), width)))
	}
	lines = append(lines, "")
	lines = append(lines, wrapText(sanitizeText(item.Details), width)...)
	return lines
}

func renderChecks(checks []domain.Check, width int, theme colorTheme) string {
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

func renderSchedule(item domain.QueueItem, width int, theme colorTheme) []string {
	schedule := item.Schedule
	if schedule == nil || schedule.Interval <= 0 {
		return []string{themed(theme.Secondary, "Schedule unavailable")}
	}
	historyDays := min(max(0, schedule.HistoryDays), 6)
	missedDays := min(historyDays, max(0, int(item.Age/schedule.Interval)))
	days := []string{"Mon", "Tue", "Wed", "Thu", "Fri", "Sat"}[:historyDays]
	marks := make([]string, 0, historyDays)
	for i := 0; i < historyDays; i++ {
		if i < historyDays-missedDays {
			marks = append(marks, "▮")
		} else {
			marks = append(marks, "▯")
		}
	}
	age := formatAge(item.Age)
	lines := []string{
		themed(theme.Secondary, fitWidth(strings.Join(days, "  "), width)),
		colorizeScheduleMarks(marks, historyDays-missedDays, theme),
		themed(theme.Secondary, fitWidth(
			fmt.Sprintf("Expected %s. No run for %s.", sanitizeText(schedule.Expected), age), width)),
	}
	return lines
}

func renderDetail(m Model, items []domain.QueueItem) string {
	width := m.width - 2
	body := renderPreview(selectedItem(items, m.cursor), width, m.theme)
	return renderPage(m, body, "esc back   ? help   q/ctrl+c quit")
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
			bold(themed(m.theme.Secondary, "Filter")),
			"  /: start; esc: clear",
			bold(themed(m.theme.Secondary, "Exit")),
			"  q or ctrl+c: quit",
		}
	}
	return renderPage(m, body, "esc back   ? return   q/ctrl+c quit")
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
	lines = append(lines, "", marginLine(themed(m.theme.Secondary, fitWidth(footerText, width))))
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
		return filterFooter(m, items, "enter apply  esc cancel", width)
	}
	if m.filter != "" {
		return filterFooter(m, items, "esc clear", width)
	}
	return themed(m.theme.Secondary, fitWidth("j/k move  enter open  / filter  ? help  q/ctrl+c quit", width))
}

func filterFooter(m Model, items []domain.QueueItem, actions string, width int) string {
	const prefix = "Filter: "
	count := fmt.Sprintf("%d of %d", len(items), len(m.items))
	if m.filtering {
		count += "  " + actions
	} else {
		count += "  " + actions
	}
	suffix := "  " + count
	filterWidth := width - uniseg.StringWidth(prefix) - uniseg.StringWidth(suffix)
	if filterWidth <= 0 {
		return fitWidth(count, width)
	}
	query := fitSuffix(sanitizeText(m.filter), max(0, filterWidth-1))
	cursor := ""
	if m.filtering {
		cursor = themed(m.theme.Highlight, "▏")
	}
	return themed(m.theme.Secondary, prefix) + query + cursor + themed(m.theme.Secondary, suffix)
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
	return " " + padWidth(left, leftWidth) + themed(theme.Secondary, "│") + right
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
