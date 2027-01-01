package ui

import (
	"fmt"
	"strings"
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
		return renderHelp(m, items)
	}
	if m.width >= 120 {
		return renderWideQueue(m, items)
	}
	return renderNarrowQueue(m, items)
}

func renderNarrowQueue(m Model, items []domain.QueueItem) string {
	width := m.width - 2
	bodyHeight := m.height - 4
	list, selectedLine := renderList(m, items, width)
	list = scrollLines(list, selectedLine, bodyHeight)

	lines := []string{headerLine(width, len(items), m.theme), ""}
	for i := 0; i < bodyHeight; i++ {
		if i < len(list) {
			lines = append(lines, marginLine(list[i]))
		} else {
			lines = append(lines, "")
		}
	}
	lines = append(lines, "", marginLine(footer(m, width)))
	return strings.Join(lines, "\n")
}

func renderWideQueue(m Model, items []domain.QueueItem) string {
	innerWidth := m.width - 2
	previewWidth := m.width * 2 / 5
	listWidth := innerWidth - previewWidth - 1
	bodyHeight := m.height - 4

	list, selectedLine := renderList(m, items, listWidth)
	list = scrollLines(list, selectedLine, bodyHeight)
	preview := renderPreview(selectedItem(items, m.cursor), previewWidth, m.theme)

	lines := []string{
		splitLine(
			tuiWordmark(m.theme),
			strings.Repeat(" ", max(0, previewWidth-lipgloss.Width(itemCount(len(items)))))+itemCount(len(items)),
			listWidth,
		),
		splitLine("", "", listWidth),
	}
	for i := 0; i < bodyHeight; i++ {
		left, right := "", ""
		if i < len(list) {
			left = list[i]
		}
		if i < len(preview) {
			right = preview[i]
		}
		lines = append(lines, splitLine(left, right, listWidth))
	}
	lines = append(lines,
		splitLine("", "", listWidth),
		splitLine(footer(m, listWidth), "", listWidth),
	)

	return strings.Join(lines, "\n")
}

func renderList(m Model, items []domain.QueueItem, width int) ([]string, int) {
	if len(items) == 0 {
		return []string{fitWidth("No matching items. Press esc to clear.", width)}, -1
	}

	counts := make(map[string]int)
	references := make([]string, len(items))
	referenceWidth := 0
	for i, item := range items {
		counts[item.Group]++
		references[i] = itemReference(item)
		referenceWidth = max(referenceWidth, uniseg.StringWidth(references[i]))
	}
	referenceWidth = min(referenceWidth, max(0, width-4))

	lines := make([]string, 0, len(items)*2+len(counts)*2)
	selectedLine := -1
	lastGroup := ""
	for _, i := range queueItemOrder(items) {
		item := items[i]
		if item.Group != lastGroup {
			if len(lines) > 0 {
				lines = append(lines, "")
			}
			lines = append(lines, renderGroupHeader(item.Group, counts[item.Group], width, m.theme))
			lastGroup = item.Group
		}

		marker := "  "
		if i == m.cursor {
			marker = themed(m.theme.Highlight, "▌") + " "
			selectedLine = len(lines)
		}
		ref := padWidth(fitWidth(references[i], referenceWidth), referenceWidth)
		titleWidth := max(0, width-2-referenceWidth-2)
		title := fitWidth(sanitizeText(item.Title), titleWidth)
		if i == m.cursor {
			title = bold(title)
		}
		lines = append(lines, marker+ref+"  "+title)

		reasonWidth := max(0, width-4)
		reason := themed(m.theme.Secondary, fitWidth(sanitizeText(item.Reason), reasonWidth))
		lines = append(lines, "    "+reason)
	}
	return lines, selectedLine
}

func queueItemOrder(items []domain.QueueItem) []int {
	groups := []string{
		"WAITING FOR YOU",
		"READY TO MERGE",
		"YOUR PRS BLOCKED",
		"ASSIGNED TO YOU",
		"QUIETLY STALLED",
	}
	seen := make(map[string]bool, len(groups))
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

func renderGroupHeader(group string, count, width int, theme colorTheme) string {
	symbol, label, style := groupPresentation(group, theme)
	text := symbol + " " + label + "  " + fmt.Sprint(count)
	return themed(style, bold(fitWidth(text, width)))
}

func groupPresentation(group string, theme colorTheme) (string, string, lipgloss.Style) {
	switch group {
	case "WAITING FOR YOU":
		return "●", group, theme.Highlight
	case "READY TO MERGE":
		return "✓", group, theme.Success
	case "YOUR PRS BLOCKED":
		return "✗", group, theme.Failure
	case "ASSIGNED TO YOU":
		return "○", group, theme.Secondary
	case "QUIETLY STALLED":
		return "▯", group, theme.Warning
	default:
		return "○", sanitizeText(group), theme.Secondary
	}
}

func itemReference(item domain.QueueItem) string {
	repository := sanitizeText(item.Repository)
	if item.Number > 0 {
		return repository + " #" + fmt.Sprint(item.Number)
	}
	return repository
}

func renderPreview(item domain.QueueItem, width int, theme colorTheme) []string {
	if item.ID == "" {
		return []string{fitWidth("No matching items. Press esc to clear.", width)}
	}
	lines := []string{
		fitWidth(sanitizeText(item.Repository), width),
	}
	lines = append(lines, wrapText(sanitizeText(item.Title), width)...)
	lines = append(lines,
		"",
		themed(theme.Highlight, "Next: ")+fitWidth(sanitizeText(item.Action), max(0, width-6)),
		fitWidth(sanitizeText(item.Meta), width),
		"",
	)
	lines = append(lines, wrapText(sanitizeText(item.Details), width)...)
	return lines
}

func renderDetail(m Model, items []domain.QueueItem) string {
	item := selectedItem(items, m.cursor)
	width := m.width - 2
	body := []string{}
	if item.ID == "" {
		body = append(body, "No matching items. Press esc to clear.")
	} else {
		body = append(body,
			fitWidth(sanitizeText(item.Repository), width),
		)
		body = append(body, wrapText(sanitizeText(item.Title), width)...)
		body = append(body,
			"",
			themed(m.theme.Secondary, fitWidth(sanitizeText(item.Reason), width)),
			themed(m.theme.Highlight, "Next: ")+fitWidth(sanitizeText(item.Action), max(0, width-6)),
			fitWidth(sanitizeText(item.Meta), width),
			"",
		)
		body = append(body, wrapText(sanitizeText(item.Details), width)...)
	}
	return renderPage(m, body, "esc back   ? help   q/ctrl+c quit")
}

func renderHelp(m Model, items []domain.QueueItem) string {
	var body []string
	switch m.helpReturnTo {
	case DetailScreen:
		body = []string{
			"esc back to queue",
			"? return to item",
			"q or ctrl+c quit",
		}
	default:
		body = []string{
			"j/k or up/down move",
			"g/G first/last item",
			"enter open preview",
			"/ filter items",
			"esc clear filter",
			"? return to queue",
			"q or ctrl+c quit",
		}
	}
	body = append(body, "", "This offline demo uses invented sample data.")
	return renderPage(m, body, "esc back   ? return   q/ctrl+c quit")
}

func renderPage(m Model, body []string, footerText string) string {
	width := m.width - 2
	bodyHeight := m.height - 4
	lines := []string{headerLine(width, len(m.visibleItems()), m.theme), ""}
	for i := 0; i < bodyHeight; i++ {
		if i < len(body) {
			lines = append(lines, marginLine(body[i]))
		} else {
			lines = append(lines, "")
		}
	}
	lines = append(lines, "", marginLine(fitWidth(footerText, width)))
	return strings.Join(lines, "\n")
}

func headerLine(width, count int, theme colorTheme) string {
	brand := tuiWordmark(theme)
	countText := itemCount(count)
	spaces := max(1, width-lipgloss.Width(brand)-lipgloss.Width(countText))
	return marginLine(brand + strings.Repeat(" ", spaces) + countText)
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

func footer(m Model, width int) string {
	if m.filtering {
		return filterFooter(m.filter, "   enter apply   esc cancel", width)
	}
	if m.filter != "" {
		return filterFooter(m.filter, "   esc clear", width)
	}
	return fitWidth("j/k move  enter open  / filter  ? help  q quit", width)
}

func filterFooter(filter, suffix string, width int) string {
	const prefix = "Filter: "
	prefixWidth := uniseg.StringWidth(prefix)
	suffixWidth := uniseg.StringWidth(suffix)
	if width <= prefixWidth+suffixWidth {
		return fitWidth(suffix, width)
	}
	filterWidth := width - prefixWidth - suffixWidth
	return prefix + fitSuffix(sanitizeText(filter), filterWidth) + suffix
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

func splitLine(left, right string, leftWidth int) string {
	return " " + padWidth(left, leftWidth) + "│" + right
}

func scrollLines(lines []string, selectedLine, height int) []string {
	if height <= 0 {
		return nil
	}
	if len(lines) <= height {
		return lines
	}
	start := 0
	if selectedLine >= 0 {
		start = max(0, selectedLine-height/2)
		start = min(start, len(lines)-height)
	}
	return lines[start : start+height]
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
