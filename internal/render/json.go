package render

import (
	"encoding/json"
	"io"

	"github.com/phrypy/dropped/internal/limits"
	"github.com/phrypy/dropped/internal/measure"
)

// jsonSchemaVersion is bumped on any breaking change to the JSON shape, so CI
// consumers can pin and detect drift.
const jsonSchemaVersion = 1

type jsonReport struct {
	SchemaVersion int         `json:"schemaVersion"`
	Tool          *jsonTool   `json:"tool,omitempty"`
	Files         []jsonFile  `json:"files"`
	Summary       jsonSummary `json:"summary"`
}

type jsonTool struct {
	Name         string `json:"name"`
	File         string `json:"file"`
	Limit        int64  `json:"limit"`
	Unit         string `json:"unit"`
	Source       string `json:"source"`
	LastVerified string `json:"lastVerified"`
}

type jsonFile struct {
	Path       string        `json:"path"`
	Unit       string        `json:"unit"`
	Total      int64         `json:"total"`
	Limit      int64         `json:"limit,omitempty"`
	HasLimit   bool          `json:"hasLimit"`
	Truncated  bool          `json:"truncated"`
	CutByte    int           `json:"cutByte"`
	CutLine    int           `json:"cutLine,omitempty"`
	CutCol     int           `json:"cutCol,omitempty"`
	SplitsRune bool          `json:"splitsRune"`
	HasBOM     bool          `json:"hasBom"`
	CRLF       bool          `json:"crlf"`
	HasImports bool          `json:"hasImports"`
	Sections   []jsonSection `json:"sections"`
}

type jsonSection struct {
	Title     string `json:"title"`
	Level     int    `json:"level"`
	StartByte int    `json:"startByte"`
	EndByte   int    `json:"endByte"`
	Status    string `json:"status"`
	KeptBytes int    `json:"keptBytes"`
	LostBytes int    `json:"lostBytes"`
}

type jsonSummary struct {
	Files          int `json:"files"`
	TruncatedFiles int `json:"truncatedFiles"`
}

// JSON writes the machine-readable report.
func JSON(w io.Writer, results []measure.Result, tool *limits.Tool) error {
	rep := jsonReport{SchemaVersion: jsonSchemaVersion}
	if tool != nil {
		rep.Tool = &jsonTool{
			Name: tool.Name, File: tool.File, Limit: tool.Limit,
			Unit: string(tool.Unit), Source: tool.Source, LastVerified: tool.LastVerified,
		}
	}
	for _, r := range results {
		f := jsonFile{
			Path: r.Path, Unit: string(r.Unit), Total: r.Total, Limit: r.Limit,
			HasLimit: r.HasLimit, Truncated: r.Truncated, CutByte: r.CutByte,
			CutLine: r.CutLine, CutCol: r.CutCol, SplitsRune: r.SplitsRune,
			HasBOM: r.HasBOM, CRLF: r.CRLF, HasImports: r.HasImports,
		}
		for _, s := range r.Sections {
			f.Sections = append(f.Sections, jsonSection{
				Title: s.Section.Title, Level: s.Section.Level,
				StartByte: s.Section.StartByte, EndByte: s.Section.EndByte,
				Status: string(s.Status), KeptBytes: s.KeptBytes, LostBytes: s.LostBytes,
			})
		}
		if r.Truncated {
			rep.Summary.TruncatedFiles++
		}
		rep.Files = append(rep.Files, f)
	}
	rep.Summary.Files = len(results)

	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(rep)
}
