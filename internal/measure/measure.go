// Package measure computes, for a parsed document and a tool's limit, exactly
// where the file is cut and which sections survive, are partially cut, or are
// dropped entirely.
package measure

import (
	"unicode/utf8"

	"github.com/phrypy/dropped/internal/limits"
	"github.com/phrypy/dropped/internal/parse"
)

// Count returns the size of raw in the given unit.
func Count(raw []byte, unit limits.Unit) int64 {
	if unit == limits.Chars {
		return int64(utf8.RuneCount(raw))
	}
	return int64(len(raw))
}

// CutByteOffset returns the byte offset at which raw is truncated for the given
// limit+unit, and whether truncation happens at all. The offset is always a
// byte index, even when the limit is expressed in chars, because that is where
// the bytes physically stop.
func CutByteOffset(raw []byte, limit int64, unit limits.Unit) (offset int, truncated bool) {
	if unit == limits.Chars {
		var count int64
		for i := 0; i < len(raw); {
			if count >= limit {
				return i, true
			}
			_, sz := utf8.DecodeRune(raw[i:])
			i += sz
			count++
		}
		return len(raw), false
	}
	// bytes
	if int64(len(raw)) <= limit {
		return len(raw), false
	}
	return int(limit), true
}

// Status describes a section's fate relative to the cut.
type Status string

const (
	Kept    Status = "kept"
	Partial Status = "partial"
	Dropped Status = "dropped"
)

// SectionResult is one section's fate. KeptBytes+LostBytes always sum to the
// section's raw size.
type SectionResult struct {
	Section   parse.Section
	Status    Status
	KeptBytes int
	LostBytes int
}

// Result is the full analysis of one file.
type Result struct {
	Path       string
	Unit       limits.Unit
	Total      int64 // total size in Unit
	Limit      int64 // limit in Unit; meaningful only when HasLimit
	HasLimit   bool
	Truncated  bool
	CutByte    int  // byte offset of the cut (== len(raw) when not truncated)
	CutLine    int  // 1-based line the cut lands on (0 when not truncated)
	CutCol     int  // 1-based rune column within that line
	SplitsRune bool // the cut falls in the middle of a multi-byte rune
	HasBOM     bool
	CRLF       bool
	HasImports bool
	Sections   []SectionResult
}

// Analyze computes the cut and per-section fates. When hasLimit is false the
// file is reported as fully kept (measurement-only mode).
func Analyze(doc *parse.Document, limit int64, unit limits.Unit, hasLimit bool) Result {
	res := Result{
		Path:       doc.Path,
		Unit:       unit,
		Total:      Count(doc.Raw, unit),
		Limit:      limit,
		HasLimit:   hasLimit,
		HasBOM:     doc.HasBOM,
		CRLF:       doc.CRLF,
		HasImports: doc.HasImports,
	}

	cut := len(doc.Raw)
	if hasLimit {
		cut, res.Truncated = CutByteOffset(doc.Raw, limit, unit)
	}
	res.CutByte = cut
	if res.Truncated {
		res.CutLine, res.CutCol = lineCol(doc.Raw, cut)
		res.SplitsRune = splitsRune(doc.Raw, cut)
	}

	for _, s := range doc.Sections {
		sr := SectionResult{Section: s}
		switch {
		case !hasLimit || s.EndByte <= cut:
			sr.Status = Kept
			sr.KeptBytes = s.Bytes()
		case s.StartByte >= cut:
			sr.Status = Dropped
			sr.LostBytes = s.Bytes()
		default:
			sr.Status = Partial
			sr.KeptBytes = cut - s.StartByte
			sr.LostBytes = s.EndByte - cut
		}
		res.Sections = append(res.Sections, sr)
	}
	return res
}

// lineCol returns the 1-based line and rune column for a byte offset.
func lineCol(raw []byte, off int) (line, col int) {
	if off > len(raw) {
		off = len(raw)
	}
	line = 1
	lastNL := -1
	for i := 0; i < off; i++ {
		if raw[i] == '\n' {
			line++
			lastNL = i
		}
	}
	col = utf8.RuneCount(raw[lastNL+1:off]) + 1
	return line, col
}

// splitsRune reports whether the cut offset falls inside a multi-byte rune.
func splitsRune(raw []byte, off int) bool {
	if off <= 0 || off >= len(raw) {
		return false
	}
	return !utf8.RuneStart(raw[off])
}
