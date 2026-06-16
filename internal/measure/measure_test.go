package measure

import (
	"testing"

	"github.com/phrypy/dropped/internal/limits"
	"github.com/phrypy/dropped/internal/parse"
)

func TestCutByteOffsetBytes(t *testing.T) {
	raw := make([]byte, 100)
	off, trunc := CutByteOffset(raw, 60, limits.Bytes)
	if !trunc || off != 60 {
		t.Fatalf("got (off=%d, trunc=%v), want (60, true)", off, trunc)
	}
	off, trunc = CutByteOffset(raw, 200, limits.Bytes)
	if trunc || off != 100 {
		t.Fatalf("got (off=%d, trunc=%v), want (100, false)", off, trunc)
	}
}

func TestCutByteOffsetChars(t *testing.T) {
	// "héllo" — é is 2 bytes, so 5 chars span 6 bytes.
	raw := []byte("héllo")
	if got := Count(raw, limits.Chars); got != 5 {
		t.Fatalf("char count = %d, want 5", got)
	}
	if got := Count(raw, limits.Bytes); got != 6 {
		t.Fatalf("byte count = %d, want 6", got)
	}
	// Limit of 3 chars: h, é, l -> cut after 'l', which is byte offset 4
	// (h=1 byte, é=2 bytes, l=1 byte).
	off, trunc := CutByteOffset(raw, 3, limits.Chars)
	if !trunc || off != 4 {
		t.Fatalf("got (off=%d, trunc=%v), want (4, true)", off, trunc)
	}
}

func TestSplitsRuneDetected(t *testing.T) {
	raw := []byte("aé") // bytes: 'a'(1) then é(2) at offsets 1,2
	// A byte limit of 2 cuts between the two bytes of é.
	off, trunc := CutByteOffset(raw, 2, limits.Bytes)
	if !trunc {
		t.Fatal("expected truncation")
	}
	if !splitsRune(raw, off) {
		t.Errorf("expected splitsRune=true at offset %d", off)
	}
}

func TestSectionStatuses(t *testing.T) {
	// Three 10-byte sections tiling a 30-byte file; cut at byte 15 lands inside
	// the middle section.
	raw := make([]byte, 30)
	doc := &parse.Document{
		Path: "x.md",
		Raw:  raw,
		Sections: []parse.Section{
			{Title: "A", StartByte: 0, EndByte: 10},
			{Title: "B", StartByte: 10, EndByte: 20},
			{Title: "C", StartByte: 20, EndByte: 30},
		},
	}
	res := Analyze(doc, 15, limits.Bytes, true)
	if !res.Truncated || res.CutByte != 15 {
		t.Fatalf("got truncated=%v cut=%d, want true 15", res.Truncated, res.CutByte)
	}
	wantStatus := []Status{Kept, Partial, Dropped}
	for i, s := range res.Sections {
		if s.Status != wantStatus[i] {
			t.Errorf("section[%d] status = %s, want %s", i, s.Status, wantStatus[i])
		}
	}
	if res.Sections[1].KeptBytes != 5 || res.Sections[1].LostBytes != 5 {
		t.Errorf("partial section kept/lost = %d/%d, want 5/5",
			res.Sections[1].KeptBytes, res.Sections[1].LostBytes)
	}
}

func TestMeasurementOnlyKeepsEverything(t *testing.T) {
	raw := make([]byte, 50)
	doc := &parse.Document{
		Path:     "x.md",
		Raw:      raw,
		Sections: []parse.Section{{Title: "A", StartByte: 0, EndByte: 50}},
	}
	res := Analyze(doc, 0, limits.Bytes, false)
	if res.Truncated {
		t.Error("measurement-only mode should never report truncation")
	}
	if res.Sections[0].Status != Kept {
		t.Errorf("status = %s, want kept", res.Sections[0].Status)
	}
}
