package main

import (
	"fmt"
	"html"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

const (
	cellWidth  = 8.4
	lineHeight = 20.0
	padding    = 18.0
	titleBar   = 34.0
	captionBar = 40.0

	background = "#0D0F12"
	chrome     = "#15181D"
	edge       = "#2A2F37"
	foreground = "#E9ECEF"
	muted      = "#9AA1AA"
	accent     = "#4FD1C5"
)

// frame is one state of the screen and how long it stays up.
type frame struct {
	rows    [][]cell
	key     string
	caption string
	seconds float64
}

type style struct {
	fg, bg string
	bold   bool
}

type cell struct {
	char  rune
	style style
}

// parse turns rendered text into cells. It understands the sequences Lip Gloss
// writes in true color: reset, bold, and 24-bit foreground and background.
func parse(view string, width int) [][]cell {
	var rows [][]cell
	for _, line := range strings.Split(view, "\n") {
		row := make([]cell, 0, width)
		current := style{fg: foreground}
		for len(line) > 0 {
			if rest, ok := strings.CutPrefix(line, "\x1b["); ok {
				codes, after, _ := strings.Cut(rest, "m")
				current = current.apply(strings.Split(codes, ";"))
				line = after
				continue
			}
			char, size := utf8.DecodeRuneInString(line)
			row = append(row, cell{char, current})
			line = line[size:]
		}
		rows = append(rows, row)
	}
	return rows
}

func (s style) apply(codes []string) style {
	for i := 0; i < len(codes); i++ {
		switch codes[i] {
		case "", "0":
			s = style{fg: foreground}
		case "1":
			s.bold = true
		case "38", "48":
			var rgb [3]int
			for channel := range rgb {
				rgb[channel], _ = strconv.Atoi(codes[i+2+channel])
			}
			color := fmt.Sprintf("#%02X%02X%02X", rgb[0], rgb[1], rgb[2])
			if codes[i] == "38" {
				s.fg = color
			} else {
				s.bg = color
			}
			i += 4
		}
	}
	return s
}

// render draws one frame as a still, or several as a looping animation. Each
// line is drawn once for every stretch of time it stays the same, and CSS shows
// it for that stretch.
func render(title string, frames []frame) string {
	columns, lines := 0, len(frames[0].rows)
	for _, f := range frames {
		for _, row := range f.rows {
			columns = max(columns, len(row))
		}
	}
	animated := len(frames) > 1
	width := 2*padding + float64(columns)*cellWidth
	screenBottom := titleBar + 2*padding + float64(lines)*lineHeight
	height := screenBottom
	if animated {
		height += captionBar
	}

	var body strings.Builder
	timeline := newTimeline(frames)
	for line := range lines {
		y := titleBar + padding + float64(line)*lineHeight
		timeline.draw(&body, func(f frame) string { return drawRow(f.rows[line], y) })
	}
	if animated {
		fmt.Fprintf(&body, `<path d="M0 %s H%s" stroke="%s"/>`, num(screenBottom), num(width), edge)
		timeline.draw(&body, func(f frame) string { return drawCaption(f, screenBottom) })
	}

	var out strings.Builder
	fmt.Fprintf(&out, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %s %s" width="%s" height="%s" role="img" aria-label="%s">`,
		num(width), num(height), num(width), num(height), html.EscapeString(title))
	fmt.Fprintf(&out, "\n<title>%s</title>\n<style>\n", html.EscapeString(title))
	out.WriteString("text{font:14px ui-monospace,SFMono-Regular,'SF Mono',Menlo,Consolas,'Liberation Mono',monospace;white-space:pre}\n.b{font-weight:700}\n")
	out.WriteString(timeline.css())
	out.WriteString("</style>\n")
	fmt.Fprintf(&out, `<rect x=".5" y=".5" width="%s" height="%s" rx="10" fill="%s" stroke="%s"/>`,
		num(width-1), num(height-1), background, edge)
	fmt.Fprintf(&out, `<path d="M1 %s V10.5 A9.5 9.5 0 0 1 10.5 1 H%s A9.5 9.5 0 0 1 %s 10.5 V%s Z" fill="%s"/>`,
		num(titleBar), num(width-10.5), num(width-1), num(titleBar), chrome)
	for i := range 3 {
		fmt.Fprintf(&out, `<circle cx="%d" cy="17" r="5" fill="%s"/>`, 20+i*17, edge)
	}
	fmt.Fprintf(&out, `<text x="%s" y="22" fill="%s" text-anchor="middle">pmon</text>`, num(width/2), muted)
	out.WriteString("\n")
	out.WriteString(body.String())
	out.WriteString("</svg>\n")
	return out.String()
}

func drawRow(row []cell, top float64) string {
	var out strings.Builder
	for start := 0; start < len(row); {
		end := start + 1
		for end < len(row) && row[end].style == row[start].style {
			end++
		}
		if bg := row[start].style.bg; bg != "" {
			fmt.Fprintf(&out, `<rect x="%s" y="%s" width="%s" height="%s" fill="%s"/>`,
				num(column(start)), num(top), num(float64(end-start)*cellWidth), num(lineHeight), bg)
		}
		drawRun(&out, row[start:end], start, top)
		start = end
	}
	return out.String()
}

// drawRun draws cells that share a style. Blocks and borders become shapes, so
// they join up whatever font the reader has.
func drawRun(out *strings.Builder, run []cell, start int, top float64) {
	for i := 0; i < len(run); {
		if run[i].char == ' ' {
			i++
			continue
		}
		if shape := drawShape(run[i], column(start+i), top); shape != "" {
			out.WriteString(shape)
			i++
			continue
		}
		end := i
		var word []rune
		for end < len(run) && drawShape(run[end], 0, 0) == "" {
			if run[end].char == ' ' && (end+1 == len(run) || run[end+1].char == ' ') {
				break
			}
			word = append(word, run[end].char)
			end++
		}
		class := ""
		if run[i].style.bold {
			class = ` class="b"`
		}
		fmt.Fprintf(out, `<text%s x="%s" y="%s" fill="%s" textLength="%s" lengthAdjust="spacingAndGlyphs">%s</text>`,
			class, num(column(start+i)), num(top+14.5), run[i].style.fg,
			num(float64(len(word))*cellWidth), html.EscapeString(string(word)))
		i = end
	}
}

func drawShape(c cell, x, top float64) string {
	const radius = 4.0
	middle, center := top+lineHeight/2, x+cellWidth/2
	right, bottom := x+cellWidth, top+lineHeight
	var path string
	switch c.char {
	case '─':
		path = fmt.Sprintf("M%s %s H%s", num(x), num(middle), num(right))
	case '│':
		path = fmt.Sprintf("M%s %s V%s", num(center), num(top), num(bottom))
	case '╭':
		path = fmt.Sprintf("M%s %s V%s Q%s %s %s %s H%s", num(center), num(bottom), num(middle+radius), num(center), num(middle), num(center+radius), num(middle), num(right))
	case '╮':
		path = fmt.Sprintf("M%s %s H%s Q%s %s %s %s V%s", num(x), num(middle), num(center-radius), num(center), num(middle), num(center), num(middle+radius), num(bottom))
	case '╰':
		path = fmt.Sprintf("M%s %s V%s Q%s %s %s %s H%s", num(center), num(top), num(middle-radius), num(center), num(middle), num(center+radius), num(middle), num(right))
	case '╯':
		path = fmt.Sprintf("M%s %s H%s Q%s %s %s %s V%s", num(x), num(middle), num(center-radius), num(center), num(middle), num(center), num(middle-radius), num(top))
	case '▏':
		return fmt.Sprintf(`<rect x="%s" y="%s" width="1.5" height="16" fill="%s"/>`, num(x+1), num(top+2), c.style.fg)
	default:
		level := slices.Index([]rune("▁▂▃▄▅▆▇█"), c.char)
		if level < 0 {
			return ""
		}
		height := float64(level+1) * 2
		return fmt.Sprintf(`<rect x="%s" y="%s" width="%s" height="%s" fill="%s"/>`,
			num(x), num(top+17-height), num(cellWidth-1), num(height), c.style.fg)
	}
	return fmt.Sprintf(`<path d="%s" fill="none" stroke="%s" stroke-width="1.3"/>`, path, c.style.fg)
}

func drawCaption(f frame, top float64) string {
	var out strings.Builder
	x, baseline := padding, top+25
	if f.key != "" {
		keyWidth := float64(len(f.key))*cellWidth + 16
		fmt.Fprintf(&out, `<rect x="%s" y="%s" width="%s" height="24" rx="5" fill="%s" stroke="%s"/>`,
			num(x), num(top+8), num(keyWidth), chrome, accent)
		fmt.Fprintf(&out, `<text class="b" x="%s" y="%s" fill="%s" text-anchor="middle">%s</text>`,
			num(x+keyWidth/2), num(baseline), accent, html.EscapeString(f.key))
		x += keyWidth + 12
	}
	fmt.Fprintf(&out, `<text x="%s" y="%s" fill="%s">%s</text>`, num(x), num(baseline), foreground, html.EscapeString(f.caption))
	return out.String()
}

// timeline shows pieces of the drawing for part of the loop.
type timeline struct {
	frames []frame
	starts []float64 // start of each frame as a percentage, then 100
	total  float64
	spans  map[[2]int]bool
	poster int
}

func newTimeline(frames []frame) *timeline {
	t := &timeline{frames: frames, spans: map[[2]int]bool{}}
	for _, f := range frames {
		t.total += f.seconds
	}
	elapsed := 0.0
	for i, f := range frames {
		t.starts = append(t.starts, elapsed/t.total*100)
		elapsed += f.seconds
		// Readers who turned animation off see the frame that stays up longest.
		if f.seconds > frames[t.poster].seconds {
			t.poster = i
		}
	}
	t.starts = append(t.starts, 100)
	return t
}

func (t *timeline) draw(out *strings.Builder, part func(frame) string) {
	for start := 0; start < len(t.frames); {
		drawn := part(t.frames[start])
		end := start + 1
		for end < len(t.frames) && part(t.frames[end]) == drawn {
			end++
		}
		switch {
		case drawn == "":
		case start == 0 && end == len(t.frames):
			out.WriteString(drawn + "\n")
		default:
			t.spans[[2]int{start, end}] = true
			fmt.Fprintf(out, "<g class=\"s%d_%d\">%s</g>\n", start, end, drawn)
		}
		start = end
	}
}

func (t *timeline) css() string {
	spans := make([][2]int, 0, len(t.spans))
	for span := range t.spans {
		spans = append(spans, span)
	}
	slices.SortFunc(spans, func(a, b [2]int) int { return slices.Compare(a[:], b[:]) })

	var still, moving strings.Builder
	for _, span := range spans {
		start, end := span[0], span[1]
		name := fmt.Sprintf("s%d_%d", start, end)
		if t.poster < start || t.poster >= end {
			fmt.Fprintf(&still, ".%s{opacity:0}\n", name)
		}
		fmt.Fprintf(&moving, ".%s{animation:%s %ss step-end infinite}\n@keyframes %s{", name, name, num(t.total), name)
		if start > 0 {
			moving.WriteString("0%{opacity:0}")
		}
		fmt.Fprintf(&moving, "%s%%{opacity:1}", percent(t.starts[start]))
		if end < len(t.frames) {
			fmt.Fprintf(&moving, "%s%%{opacity:0}100%%{opacity:0}", percent(t.starts[end]))
		} else {
			moving.WriteString("100%{opacity:1}")
		}
		moving.WriteString("}\n")
	}
	if moving.Len() == 0 {
		return ""
	}
	return still.String() + "@media (prefers-reduced-motion:no-preference){\n" + moving.String() + "}\n"
}

func column(index int) float64 { return padding + float64(index)*cellWidth }

func num(value float64) string { return strconv.FormatFloat(round(value, 100), 'f', -1, 64) }

func percent(value float64) string { return strconv.FormatFloat(round(value, 1000), 'f', -1, 64) }

func round(value, scale float64) float64 { return float64(int(value*scale+0.5)) / scale }
