package ui

import (
	"html"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/rivo/uniseg"
	"github.com/rouri404/gh-tui/internal/demo"
)

var terminalSGR = regexp.MustCompile(`\x1b\[([0-9;]*)m`)
var terminalSpan = regexp.MustCompile(`</?span(?:\s+[^>]*)?>`)
var emptyTerminalSpan = regexp.MustCompile(`<span(?:\s+[^>]*)?></span>`)
var terminalSymbolSpan = regexp.MustCompile(`<span class="term-symbol">[●✓✗○▯▮]</span>`)
var terminalSymbols = regexp.MustCompile(`[●✓✗○▯▮]`)

func TestSiteTerminalSamplesMatchRender(t *testing.T) {
	t.Setenv("NO_COLOR", "")
	sitePath := "../../site/index.html"
	site, err := os.ReadFile(sitePath)
	if err != nil {
		t.Fatal(err)
	}

	samples := []struct {
		class      string
		width      int
		height     int
		cursorLast bool
	}{
		{class: "wide", width: 120, height: 30, cursorLast: true},
		{class: "medium", width: 80, height: 25},
		{class: "narrow", width: 60, height: 30},
	}
	var wideRender string
	for _, sample := range samples {
		model := NewModel(demo.Queue())
		model.width, model.height = sample.width, sample.height
		if sample.cursorLast {
			model.cursor = len(model.visibleItems()) - 1
		}
		re, err := regexp.Compile(`(?s)(<pre class="` + sample.class + `"[^>]*>).*?(</pre>)`)
		if err != nil {
			t.Fatal(err)
		}
		match := re.FindSubmatchIndex(site)
		if match == nil {
			t.Fatalf("site has no %s terminal sample", sample.class)
		}
		rendered := render(model)
		if os.Getenv("UPDATE_SITE_TERMINALS") == "1" {
			replacement := append([]byte(nil), site[:match[3]]...)
			replacement = append(replacement, ansiToHTML(rendered)...)
			replacement = append(replacement, '\n')
			site = append(replacement, site[match[4]:]...)
			if sample.class == "wide" {
				wideRender = rendered
			}
			continue
		}
		sampleHTML := string(site[match[3]:match[4]])
		wantSymbols := terminalSymbols.FindAllString(terminalSGR.ReplaceAllString(rendered, ""), -1)
		if gotSymbols := len(terminalSymbolSpan.FindAllString(sampleHTML, -1)); gotSymbols != len(wantSymbols) {
			t.Errorf("%s terminal wrapped %d of %d symbols in one-cell spans", sample.class, gotSymbols, len(wantSymbols))
		}
		if emptyTerminalSpan.MatchString(sampleHTML) {
			t.Errorf("%s terminal contains an empty styling span", sample.class)
		}
		got := html.UnescapeString(terminalSpan.ReplaceAllString(sampleHTML, ""))
		got = strings.TrimSuffix(got, "\n")
		want := terminalSGR.ReplaceAllString(rendered, "")
		if got != want {
			t.Errorf("%s terminal diverges from the %dx%d TUI render", sample.class, sample.width, sample.height)
		}
		if sample.class == "medium" &&
			(!strings.Contains(got, "nightly.yml") ||
				!strings.Contains(got, "3d") ||
				!strings.Contains(got, "demo/backup · scheduled run missing")) {
			t.Error("80-column sample must show the final item's age and reason")
		}
		if sample.class == "wide" {
			wideRender = rendered
		}
	}

	if os.Getenv("UPDATE_SITE_TERMINALS") == "1" {
		if err := os.WriteFile(sitePath, site, 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile("../../site/queue-preview.svg", []byte(renderToSVG(wideRender)), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}

	if strings.Contains(string(site), `<div class="terminal" role="img"`) ||
		!strings.Contains(string(site), `id="terminal-description"`) {
		t.Fatal("terminal must expose its text and provide a screen-reader description")
	}
	if !strings.Contains(string(site), `class="term-selection`) {
		t.Fatal("site terminal omits the selected-row background")
	}
	screenshot, err := os.ReadFile("../../site/queue-preview.svg")
	if err != nil {
		t.Fatal(err)
	}
	if string(screenshot) != renderToSVG(wideRender) {
		t.Error("README queue preview diverges from the 120x30 TUI render")
	}
}

func TestSiteResponsiveAndMetadataContract(t *testing.T) {
	site, err := os.ReadFile("../../site/index.html")
	if err != nil {
		t.Fatal(err)
	}
	for _, required := range []string{
		`property="og:title"`,
		`property="og:description"`,
		`property="og:image"`,
		`name="theme-color"`,
		`BricolageGrotesque-Variable.woff2`,
		`JetBrainsMono-Variable.woff2`,
		`text-wrap: balance`,
		`@media (min-width: 769px) and (max-width: 1079px)`,
		`@media (min-width: 1080px)`,
		`.terminal pre.narrow { font-size: 9px; }`,
		`width: calc(100% - 32px)`,
		`height: 96px`,
		`.term-divider`,
		`.term-selection`,
		`preserveAspectRatio="none"`,
		`An offline demo of a GitHub-themed queue`,
		`>GitHub repository</a>`,
	} {
		if !strings.Contains(string(site), required) {
			t.Errorf("site is missing required contract fragment %q", required)
		}
	}
	for _, forbidden := range []string{"scaleX(", ".ttf", "<script"} {
		if strings.Contains(string(site), forbidden) {
			t.Errorf("site contains forbidden fragment %q", forbidden)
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
	escaped := html.EscapeString(text)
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
