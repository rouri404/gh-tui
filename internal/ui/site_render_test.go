package ui

import (
	"html"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/rouri404/gh-tui/internal/demo"
)

var terminalSGR = regexp.MustCompile(`\x1b\[([0-9;]*)m`)
var terminalSpan = regexp.MustCompile(`</?span(?:\s+[^>]*)?>`)
var emptyTerminalSpan = regexp.MustCompile(`<span(?:\s+[^>]*)?>\s*</span>`)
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
		class  string
		width  int
		height int
	}{
		{class: "wide", width: 120, height: 25},
		{class: "medium", width: 80, height: 25},
		{class: "narrow", width: 60, height: 30},
	}
	var wideRender string
	for _, sample := range samples {
		model := NewModel(demo.Queue())
		model.width, model.height = sample.width, sample.height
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
	screenshot, err := os.ReadFile("../../site/queue-preview.svg")
	if err != nil {
		t.Fatal(err)
	}
	if string(screenshot) != renderToSVG(wideRender) {
		t.Error("README queue preview diverges from the 120x25 TUI render")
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

func ansiToHTML(text string) string {
	var out strings.Builder
	bold, color := false, ""
	openClass := ""
	position := 0
	writeText := func(text string) {
		if text == "" {
			return
		}
		class := color
		if bold {
			class = strings.TrimSpace(class + " term-bold")
		}
		if class != openClass {
			if openClass != "" {
				out.WriteString("</span>")
			}
			if class != "" {
				out.WriteString(`<span class="` + class + `">`)
			}
			openClass = class
		}
		out.WriteString(escapeTerminalText(text))
	}
	for _, match := range terminalSGR.FindAllStringSubmatchIndex(text, -1) {
		writeText(text[position:match[0]])
		codes := strings.Split(text[match[2]:match[3]], ";")
		for i := 0; i < len(codes); i++ {
			switch codes[i] {
			case "", "0":
				bold, color = false, ""
			case "1":
				bold = true
			case "22":
				bold = false
			case "39":
				color = ""
			case "38":
				if i+4 < len(codes) && codes[i+1] == "2" {
					color = terminalColorClass(strings.Join(codes[i+2:i+5], ";"))
					i += 4
				}
			}
		}
		position = match[1]
	}
	writeText(text[position:])
	if openClass != "" {
		out.WriteString("</span>")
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
		out.WriteString(`<text x="16" y="`)
		out.WriteString(strconv.Itoa(28 + row*21))
		out.WriteString(`" xml:space="preserve" font-family="JetBrains Mono, monospace" font-size="14">`)
		out.WriteString(ansiLineToSVG(line))
		out.WriteString(`</text>`)
	}
	out.WriteString("</svg>\n")
	return out.String()
}

func ansiLineToSVG(line string) string {
	var out strings.Builder
	bold, color := false, ""
	position := 0
	writeRun := func(text string) {
		if text == "" {
			return
		}
		fill := "#E6EAF2"
		if color != "" {
			fill = terminalColorHex(color)
		}
		out.WriteString(`<tspan fill="` + fill + `"`)
		if bold {
			out.WriteString(` font-weight="700"`)
		}
		out.WriteString(`>` + html.EscapeString(text) + `</tspan>`)
	}
	for _, match := range terminalSGR.FindAllStringSubmatchIndex(line, -1) {
		writeRun(line[position:match[0]])
		codes := strings.Split(line[match[2]:match[3]], ";")
		for i := 0; i < len(codes); i++ {
			switch codes[i] {
			case "", "0":
				bold, color = false, ""
			case "1":
				bold = true
			case "22":
				bold = false
			case "39":
				color = ""
			case "38":
				if i+4 < len(codes) && codes[i+1] == "2" {
					color = strings.Join(codes[i+2:i+5], ";")
					i += 4
				}
			}
		}
		position = match[1]
	}
	writeRun(line[position:])
	return out.String()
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
	default:
		return "#E6EAF2"
	}
}
