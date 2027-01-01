package ui

import (
	"html"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/rivo/uniseg"
	"github.com/rouri404/gh-tui/internal/demo"
)

var terminalSGR = regexp.MustCompile(`\x1b\[([0-9;]*)m`)
var terminalSpan = regexp.MustCompile(`</?span(?:\s+[^>]*)?>`)
var emptyTerminalSpan = regexp.MustCompile(`<span(?:\s+[^>]*)?></span>`)
var terminalSymbolSpan = regexp.MustCompile(`<span class="term-symbol">[●✓✗○▯▮]</span>`)
var terminalSymbols = regexp.MustCompile(`[●✓✗○▯▮]`)

func TestSiteStatesMatchGoRender(t *testing.T) {
	t.Setenv("NO_COLOR", "")
	sitePath := "../../site/index.html"
	site, err := os.ReadFile(sitePath)
	if err != nil {
		t.Fatal(err)
	}

	var wideRender string
	for state := 0; state < len(demo.Queue()); state++ {
		model := NewModel(demo.Queue())
		model.width, model.height, model.cursor = 120, 30, state
		wideRender = render(model)
		site = updateSiteState(t, site, "desktop-state", state, wideRender)

		mobileRender := renderSiteMobileState(model)
		if width := lipgloss.Width(mobileRender); width > 40 {
			t.Errorf("mobile state %d is %d cells wide, want at most 40", state, width)
		}
		site = updateSiteState(t, site, "mobile-state", state, mobileRender)
	}

	if os.Getenv("UPDATE_SITE_STATES") == "1" {
		if err := os.WriteFile(sitePath, site, 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile("../../site/queue-preview.svg", []byte(renderToSVG(wideRender)), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}

	for _, class := range []string{"desktop-state", "mobile-state"} {
		if count := strings.Count(string(site), `class="go-state `+class+` terminal-code"`); count != len(demo.Queue()) {
			t.Errorf("site has %d %s renders, want %d", count, class, len(demo.Queue()))
		}
	}
	screenshot, err := os.ReadFile("../../site/queue-preview.svg")
	if err != nil {
		t.Fatal(err)
	}
	model := NewModel(demo.Queue())
	model.width, model.height = 120, 30
	model.cursor = len(demo.Queue()) - 1
	if string(screenshot) != renderToSVG(render(model)) {
		t.Error("README queue preview diverges from the 120x30 Go render")
	}
}

func updateSiteState(t *testing.T, site []byte, class string, state int, rendered string) []byte {
	t.Helper()
	re := regexp.MustCompile(`(?s)(<pre class="[^"]*\b` + class + `[^"]*" data-state="` +
		strconv.Itoa(state) + `"(?: hidden)? *>).*?(</pre>)`)
	match := re.FindSubmatchIndex(site)
	if match == nil {
		t.Fatalf("site has no %s render for state %d", class, state)
	}
	if os.Getenv("UPDATE_SITE_STATES") != "1" {
		sampleHTML := string(site[match[3]:match[4]])
		wantSymbols := terminalSymbols.FindAllString(terminalSGR.ReplaceAllString(rendered, ""), -1)
		if gotSymbols := len(terminalSymbolSpan.FindAllString(sampleHTML, -1)); gotSymbols != len(wantSymbols) {
			t.Errorf("%s state %d wrapped %d of %d symbols in one-cell spans",
				class, state, gotSymbols, len(wantSymbols))
		}
		if emptyTerminalSpan.MatchString(sampleHTML) {
			t.Errorf("%s state %d contains an empty styling span", class, state)
		}
		got := html.UnescapeString(terminalSpan.ReplaceAllString(sampleHTML, ""))
		got = strings.TrimSuffix(got, "\n")
		want := terminalSGR.ReplaceAllString(rendered, "")
		if got != want {
			t.Errorf("%s state %d diverges from Go render", class, state)
		}
		return site
	}

	replacement := append([]byte(nil), site[:match[3]]...)
	replacement = append(replacement, ansiToHTML(rendered)...)
	replacement = append(replacement, '\n')
	return append(replacement, site[match[4]:]...)
}

func TestSiteResponsiveAndMetadataContract(t *testing.T) {
	site, err := os.ReadFile("../../site/index.html")
	if err != nil {
		t.Fatal(err)
	}
	for _, required := range []string{
		`<title>gh-tui: some jobs fail by going quiet</title>`,
		`property="og:title"`,
		`property="og:description"`,
		`property="og:image"`,
		`name="twitter:image"`,
		`name="theme-color" content="#0F1A33"`,
		`clamp(38px, 6.2vw, 76px)`,
		`FamiljenGrotesk-latin.woff2`,
		`Some jobs fail by going quiet.`,
		`gh-tui is a terminal queue for your GitHub work. It uses the GitHub CLI, and approves, merges or comments only when you ask. This page shows sample data.`,
		`A terminal queue for the GitHub work that is waiting on you.`,
		"git clone <span class=\"nowrap\">https://github.com/rouri404/gh-tui.git</span>\ncd gh-tui\ngo run ./cmd/gh-tui</code>",
		`Needs Go 1.26, a 60x15 terminal and a signed-in GitHub CLI.`,
		`Press K to move up the queue.`,
		`width: 120ch`,
		`width: 40ch`,
		`.term-divider`,
		`.term-selection`,
		`id="desktop-states"`,
		`id="mobile-states"`,
		`aria-live="polite"`,
		`data-action="next"`,
		`data-action="previous"`,
		`html:not(.js) .keys, html:not(.js) .copy-button { display: none; }`,
		`nightly.yml has not run for 3 days.`,
		`Sample data. Expected daily at 02:00 UTC. Detecting missed runs is planned, not built.`,
		`border-style: dashed`,
		`class="github-link" href="https://github.com/rouri404/gh-tui">GitHub</a>`,
		`MIT License`,
		`Not affiliated with GitHub`,
		`class="site-footer"`,
	} {
		if !strings.Contains(string(site), required) {
			t.Errorf("site is missing required contract fragment %q", required)
		}
	}
	for _, forbidden := range []string{
		"Works today", "Planned", "<ul", "<table", "https://fonts.googleapis.com",
		"gradient(", "feTurbulence", "city-", "cat-art", "quiet-note", "quiet-underline",
		"try-button", "command-row", `data-action="last"`, `data-action="try"`,
	} {
		if strings.Contains(string(site), forbidden) {
			t.Errorf("site contains forbidden fragment %q", forbidden)
		}
	}
	// Without JavaScript each set must show only the stalled workflow, the last item.
	last := strconv.Itoa(len(demo.Queue()) - 1)
	for _, class := range []string{"desktop-state", "mobile-state"} {
		re := regexp.MustCompile(`<pre class="go-state ` + class + ` terminal-code" data-state="(\d+)"( hidden)?`)
		for _, match := range re.FindAllStringSubmatch(string(site), -1) {
			if visible := match[2] == ""; visible != (match[1] == last) {
				t.Errorf("%s state %s visible = %t in static HTML", class, match[1], visible)
			}
		}
	}
	script, err := os.ReadFile("../../site/demo.js")
	if err != nil {
		t.Fatal(err)
	}
	for _, required := range []string{
		`j: selected + 1`, `k: selected - 1`, `g: 0`, `G: count - 1`,
		`!terminalInView()`, `navigator.clipboard.writeText`,
	} {
		if !strings.Contains(string(script), required) {
			t.Errorf("site interaction script omits %q", required)
		}
	}
}

type terminalRun struct {
	text       string
	color      string
	background string
	bold       bool
}

func parseTerminalRuns(text string) []terminalRun {
	var runs []terminalRun
	bold, color, background := false, "", ""
	position := 0
	appendRun := func(value string) {
		if value != "" {
			runs = append(runs, terminalRun{text: value, color: color, background: background, bold: bold})
		}
	}
	for _, match := range terminalSGR.FindAllStringSubmatchIndex(text, -1) {
		appendRun(text[position:match[0]])
		codes := strings.Split(text[match[2]:match[3]], ";")
		for i := 0; i < len(codes); i++ {
			switch codes[i] {
			case "", "0":
				bold, color, background = false, "", ""
			case "1":
				bold = true
			case "22":
				bold = false
			case "39":
				color = ""
			case "49":
				background = ""
			case "38", "48":
				if i+4 < len(codes) && codes[i+1] == "2" {
					rgb := strings.Join(codes[i+2:i+5], ";")
					if codes[i] == "38" {
						color = rgb
					} else {
						background = rgb
					}
					i += 4
				}
			}
		}
		position = match[1]
	}
	appendRun(text[position:])
	return runs
}

func ansiToHTML(text string) string {
	var out strings.Builder
	for _, run := range parseTerminalRuns(text) {
		var classes []string
		if class := terminalColorClass(run.color); class != "" {
			classes = append(classes, class)
		}
		if class := terminalBackgroundClass(run.background); class != "" {
			classes = append(classes, class)
		}
		if run.bold {
			classes = append(classes, "term-bold")
		}
		if len(classes) > 0 {
			out.WriteString(`<span class="` + strings.Join(classes, " ") + `">`)
			out.WriteString(escapeTerminalText(run.text))
			out.WriteString("</span>")
		} else {
			out.WriteString(escapeTerminalText(run.text))
		}
	}
	return out.String()
}

func escapeTerminalText(text string) string {
	escaped := strings.ReplaceAll(html.EscapeString(text), " ", "&#32;")
	return terminalSymbols.ReplaceAllStringFunc(escaped, func(symbol string) string {
		return `<span class="term-symbol">` + symbol + `</span>`
	})
}

func terminalColorClass(rgb string) string {
	switch rgb {
	case "45;212;191":
		return "term-teal"
	case "240;198;116":
		return "term-amber"
	case "248;113;113":
		return "term-red"
	case "134;239;172":
		return "term-green"
	case "138;148;168":
		return "term-gray"
	case "51;64;92":
		return "term-divider"
	default:
		return ""
	}
}

func terminalBackgroundClass(rgb string) string {
	switch rgb {
	case "26;36;64":
		return "term-selection"
	case "220;227;234":
		return "term-selection-light"
	default:
		return ""
	}
}

func renderToSVG(text string) string {
	lines := strings.Split(text, "\n")
	height := len(lines)*21 + 40
	var out strings.Builder
	out.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="1040" height="`)
	out.WriteString(strconv.Itoa(height))
	out.WriteString(`" viewBox="0 0 1040 `)
	out.WriteString(strconv.Itoa(height))
	out.WriteString(`">`)
	out.WriteString(`<rect width="1040" height="100%" fill="#0B1020"/>`)
	for row, line := range lines {
		out.WriteString(ansiLineToSVG(line, 28+row*21))
	}
	out.WriteString("</svg>\n")
	return out.String()
}

func ansiLineToSVG(line string, baseline int) string {
	var out strings.Builder
	runs := parseTerminalRuns(line)
	cellOffset := 0
	for _, run := range runs {
		width := uniseg.StringWidth(run.text)
		if fill := terminalBackgroundHex(run.background); fill != "" && width > 0 {
			x := 16 + float64(cellOffset)*8.4
			rectWidth := float64(width) * 8.4
			out.WriteString(`<rect x="` + strconv.FormatFloat(x, 'f', 1, 64) + `" y="`)
			out.WriteString(strconv.Itoa(baseline - 16))
			out.WriteString(`" width="` + strconv.FormatFloat(rectWidth, 'f', 1, 64) + `" height="21" fill="` + fill + `"/>`)
		}
		cellOffset += width
	}
	out.WriteString(`<text x="16" y="` + strconv.Itoa(baseline) +
		`" xml:space="preserve" font-family="JetBrains Mono, monospace" font-size="14">`)
	for _, run := range runs {
		fill := "#E6EAF2"
		if run.color != "" {
			fill = terminalColorHex(run.color)
		}
		out.WriteString(`<tspan fill="` + fill + `"`)
		if run.bold {
			out.WriteString(` font-weight="700"`)
		}
		out.WriteString(`>` + html.EscapeString(run.text) + `</tspan>`)
	}
	out.WriteString("</text>")
	return out.String()
}

func terminalBackgroundHex(rgb string) string {
	switch rgb {
	case "26;36;64":
		return "#1A2440"
	case "220;227;234":
		return "#DCE3EA"
	default:
		return ""
	}
}

func terminalColorHex(rgb string) string {
	switch rgb {
	case "45;212;191":
		return "#2DD4BF"
	case "240;198;116":
		return "#F0C674"
	case "248;113;113":
		return "#F87171"
	case "134;239;172":
		return "#86EFAC"
	case "138;148;168":
		return "#8A94A8"
	case "51;64;92":
		return "#33405C"
	default:
		return "#E6EAF2"
	}
}
