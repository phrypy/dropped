// Package render formats analysis results for humans and for machines.
package render

import (
	"fmt"
	"io"
	"strings"

	"github.com/phrypy/dropped/internal/limits"
	"github.com/phrypy/dropped/internal/measure"
	"github.com/phrypy/dropped/internal/scan"
)

type palette struct {
	green, yellow, red, dim, bold, reset string
}

func newPalette(color bool) palette {
	if !color {
		return palette{}
	}
	return palette{
		green:  "\x1b[32m",
		yellow: "\x1b[33m",
		red:    "\x1b[31m",
		dim:    "\x1b[2m",
		bold:   "\x1b[1m",
		reset:  "\x1b[0m",
	}
}

// Human writes the human-readable report.
func Human(w io.Writer, results []measure.Result, tool *limits.Tool, color bool) {
	p := newPalette(color)
	for i, r := range results {
		if i > 0 {
			fmt.Fprintln(w)
		}
		writeFile(w, r, tool, p)
	}
}

func writeFile(w io.Writer, r measure.Result, tool *limits.Tool, p palette) {
	// Header line.
	switch {
	case !r.HasLimit:
		fmt.Fprintf(w, "%s%s%s  ·  %s  %s(measurement only, no target limit)%s\n",
			p.bold, r.Path, p.reset, amount(r.Total, r.Unit), p.dim, p.reset)
	case r.Truncated:
		fmt.Fprintf(w, "%s%s%s  ·  %s / %s (%s)  %s%s✂ TRUNCATED%s\n",
			p.bold, r.Path, p.reset, amount(r.Total, r.Unit), amount(r.Limit, r.Unit),
			targetLabel(tool, r.Unit), p.bold, p.red, p.reset)
		fmt.Fprintf(w, "  %scut at byte %d (line %d, col %d)%s\n",
			p.dim, r.CutByte, r.CutLine, r.CutCol, p.reset)
		if r.SplitsRune {
			fmt.Fprintf(w, "  %s↳ the cut falls inside a multi-byte character%s\n", p.dim, p.reset)
		}
	default:
		fmt.Fprintf(w, "%s%s%s  ·  %s / %s (%s)  %s%s✓ fits%s\n",
			p.bold, r.Path, p.reset, amount(r.Total, r.Unit), amount(r.Limit, r.Unit),
			targetLabel(tool, r.Unit), p.bold, p.green, p.reset)
	}

	if tool != nil && r.HasLimit {
		fmt.Fprintf(w, "  %ssource: %s (verified %s)%s\n", p.dim, tool.Source, tool.LastVerified, p.reset)
	}
	for _, n := range notes(r) {
		fmt.Fprintf(w, "  %snote: %s%s\n", p.dim, n, p.reset)
	}

	fmt.Fprintln(w)
	width := titleWidth(r.Sections)
	for _, s := range r.Sections {
		writeSection(w, s, r.Unit, width, p)
	}

	if !r.HasLimit {
		fmt.Fprintf(w, "\n  %sPass --target <tool> or --limit <n> to see what gets cut.%s\n", p.dim, p.reset)
	}
}

func writeSection(w io.Writer, s measure.SectionResult, unit limits.Unit, width int, p palette) {
	indent := strings.Repeat("  ", indentLevel(s.Section.Level))
	title := truncateTitle(s.Section.Title, 48)
	switch s.Status {
	case measure.Kept:
		fmt.Fprintf(w, "  %s✓%s %s%-*s  %s%s%s\n",
			p.green, p.reset, indent, width, title, p.dim, sizeOf(s.KeptBytes, unit, s.Section.Bytes()), p.reset)
	case measure.Partial:
		fmt.Fprintf(w, "  %s✂%s %s%-*s  %skept %s · %sdropped %s%s  %s← cut lands here%s\n",
			p.yellow, p.reset, indent, width, title,
			p.green, sizeOf(s.KeptBytes, unit, s.Section.Bytes()), p.red, sizeOf(s.LostBytes, unit, s.Section.Bytes()), p.reset,
			p.yellow, p.reset)
	case measure.Dropped:
		fmt.Fprintf(w, "  %s✗%s %s%-*s  %s%s dropped%s\n",
			p.red, p.reset, indent, width, title, p.red, sizeOf(s.LostBytes, unit, s.Section.Bytes()), p.reset)
	}
}

func notes(r measure.Result) []string {
	var out []string
	if r.HasImports {
		out = append(out, "contains @imports; some tools expand these before truncating, so the real total may be larger than this file alone")
	}
	if r.HasBOM {
		out = append(out, "file starts with a UTF-8 BOM (3 bytes), which counts toward byte limits")
	}
	return out
}

// ListTools prints the known tools and their sourced limits.
func ListTools(w io.Writer, db *limits.DB) {
	if len(db.Tools) == 0 {
		fmt.Fprintln(w, "no tools defined")
		return
	}
	fmt.Fprintln(w, "Known tools (from limits.toml):")
	fmt.Fprintln(w)
	for _, t := range db.Tools {
		fmt.Fprintf(w, "  %-12s %s %-5s  %s\n", t.Name, amountPlain(t.Limit, t.Unit), string(t.Unit), t.File)
		fmt.Fprintf(w, "  %-12s source: %s (verified %s)\n", "", t.Source, t.LastVerified)
		if t.Note != "" {
			fmt.Fprintf(w, "  %-12s %s\n", "", t.Note)
		}
		fmt.Fprintln(w)
	}
}

// NoFiles prints the empty-input state.
func NoFiles(w io.Writer, paths []string, only string) {
	what := strings.Join(scanNames(only), ", ")
	fmt.Fprintf(w, "No instruction files (%s) found under: %s\n", what, strings.Join(paths, ", "))
	fmt.Fprintln(w, "Nothing to inspect.")
}

func scanNames(only string) []string {
	if only != "" {
		return []string{only}
	}
	return scan.DefaultNames
}

func targetLabel(tool *limits.Tool, unit limits.Unit) string {
	if tool != nil {
		return tool.Name + ", " + string(unit)
	}
	return string(unit)
}

func indentLevel(level int) int {
	if level <= 1 {
		return 0
	}
	return level - 1
}

func titleWidth(secs []measure.SectionResult) int {
	w := 16
	for _, s := range secs {
		t := truncateTitle(s.Section.Title, 48)
		n := len(t) + 2*indentLevel(s.Section.Level)
		if n > w {
			w = n
		}
	}
	if w > 52 {
		w = 52
	}
	return w
}

func truncateTitle(t string, max int) string {
	t = strings.TrimSpace(t)
	if t == "" {
		t = "(untitled)"
	}
	if len([]rune(t)) <= max {
		return t
	}
	r := []rune(t)
	return string(r[:max-1]) + "…"
}
