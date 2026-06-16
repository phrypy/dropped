// Package parse turns a raw instruction file into a tree of sections, tracking
// exact byte offsets so a truncation cut can be located precisely.
//
// The cardinal rule: byte offsets are the truth. Sections are an annotation
// drawn on top of those offsets — never the unit of truncation. A cut can (and
// usually does) land in the middle of a section, and the renderer must show
// that honestly rather than rounding to whole sections.
package parse

import (
	"bytes"
	"strings"
)

var bom = []byte{0xEF, 0xBB, 0xBF}

// Section is a span of the file delimited by a markdown heading. StartByte is
// inclusive, EndByte exclusive, both into the raw bytes (BOM included).
type Section struct {
	Title     string
	Level     int // 1-6 for ATX headings; 0 for synthetic spans (frontmatter, preamble)
	StartByte int
	EndByte   int
}

// Bytes is the raw size of the section.
func (s Section) Bytes() int { return s.EndByte - s.StartByte }

// Document is a parsed instruction file.
type Document struct {
	Path       string
	Raw        []byte
	HasBOM     bool // a UTF-8 BOM, which still counts toward byte limits
	CRLF       bool // CRLF line endings present (each adds a byte over LF)
	HasImports bool // contains @-style includes some tools expand before truncating
	Sections   []Section
}

type lineSpan struct {
	start int // inclusive byte offset
	end   int // exclusive byte offset, includes the trailing \n if present
	text  string
}

// Parse splits raw markdown into sections by ATX heading, ignoring headings
// that appear inside fenced code blocks, and recognising a leading YAML
// frontmatter block as its own span.
func Parse(path string, raw []byte) *Document {
	doc := &Document{Path: path, Raw: raw}
	doc.HasBOM = bytes.HasPrefix(raw, bom)
	doc.CRLF = bytes.Contains(raw, []byte("\r\n"))

	lines := splitLines(raw)

	var secs []Section
	var cur *Section
	closeInto := func(endByte int) {
		if cur != nil {
			cur.EndByte = endByte
			// Keep real spans; drop a synthetic span (preamble) that is only
			// whitespace, which is noise rather than instruction content.
			if cur.Bytes() > 0 && !(cur.Level == 0 && isBlank(raw[cur.StartByte:cur.EndByte])) {
				secs = append(secs, *cur)
			}
			cur = nil
		}
	}

	// Frontmatter: a leading "---" line (after any BOM) up to the next "---"/"...".
	li := 0
	if fm, next, ok := frontmatter(lines, doc.HasBOM); ok {
		secs = append(secs, fm)
		li = next
	}

	inFence := false
	var fenceChar byte
	for ; li < len(lines); li++ {
		ln := lines[li]
		trimmed := strings.TrimSpace(stripEOL(ln.text))

		if isFence(trimmed) {
			if !inFence {
				inFence, fenceChar = true, trimmed[0]
			} else if trimmed[0] == fenceChar {
				inFence = false
			}
		}
		if strings.HasPrefix(trimmed, "@") {
			doc.HasImports = true
		}

		if !inFence && isHeading(trimmed) {
			closeInto(ln.start)
			lvl, title := heading(trimmed)
			cur = &Section{Title: title, Level: lvl, StartByte: ln.start}
			continue
		}
		if cur == nil {
			// Content before any heading becomes a synthetic preamble span.
			cur = &Section{Title: "(preamble)", Level: 0, StartByte: ln.start}
		}
	}
	closeInto(len(raw))

	doc.Sections = secs
	return doc
}

func splitLines(raw []byte) []lineSpan {
	var lines []lineSpan
	i, n := 0, len(raw)
	for i < n {
		j := i
		for j < n && raw[j] != '\n' {
			j++
		}
		if j < n {
			j++ // include the newline
		}
		lines = append(lines, lineSpan{start: i, end: j, text: string(raw[i:j])})
		i = j
	}
	return lines
}

func frontmatter(lines []lineSpan, hasBOM bool) (Section, int, bool) {
	if len(lines) == 0 {
		return Section{}, 0, false
	}
	first := stripEOL(lines[0].text)
	if hasBOM {
		first = strings.TrimPrefix(first, string(bom))
	}
	if strings.TrimSpace(first) != "---" {
		return Section{}, 0, false
	}
	for k := 1; k < len(lines); k++ {
		t := strings.TrimSpace(stripEOL(lines[k].text))
		if t == "---" || t == "..." {
			return Section{
				Title:     "(frontmatter)",
				Level:     0,
				StartByte: lines[0].start,
				EndByte:   lines[k].end,
			}, k + 1, true
		}
	}
	return Section{}, 0, false
}

func stripEOL(s string) string { return strings.TrimRight(s, "\r\n") }

func isBlank(b []byte) bool { return len(bytes.TrimSpace(b)) == 0 }

func isFence(trimmed string) bool {
	return strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~")
}

// isHeading reports whether trimmed is an ATX heading line (# .. ###### ).
func isHeading(trimmed string) bool {
	i := 0
	for i < len(trimmed) && trimmed[i] == '#' {
		i++
	}
	return i >= 1 && i <= 6 && i < len(trimmed) && (trimmed[i] == ' ' || trimmed[i] == '\t')
}

func heading(trimmed string) (level int, title string) {
	i := 0
	for i < len(trimmed) && trimmed[i] == '#' {
		i++
	}
	// Trim leading whitespace and any trailing closing hashes (### Foo ###).
	return i, strings.TrimSpace(strings.Trim(strings.TrimSpace(trimmed[i:]), "#"))
}
