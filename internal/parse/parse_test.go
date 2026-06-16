package parse

import "testing"

func titles(doc *Document) []string {
	out := make([]string, len(doc.Sections))
	for i, s := range doc.Sections {
		out[i] = s.Title
	}
	return out
}

func TestHeadingsInsideFenceIgnored(t *testing.T) {
	src := "# Real Heading\n" +
		"text\n" +
		"```sh\n" +
		"# this is a shell comment, NOT a heading\n" +
		"echo hi\n" +
		"```\n" +
		"## Second Real\n" +
		"more\n"
	doc := Parse("x.md", []byte(src))
	got := titles(doc)
	want := []string{"Real Heading", "Second Real"}
	if len(got) != len(want) {
		t.Fatalf("sections = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("section[%d] = %q, want %q", i, got[i], want[i])
		}
	}
}

func TestFrontmatterIsItsOwnSpan(t *testing.T) {
	src := "---\ntitle: x\n---\n# Heading\nbody\n"
	doc := Parse("x.md", []byte(src))
	if len(doc.Sections) < 1 || doc.Sections[0].Title != "(frontmatter)" {
		t.Fatalf("expected frontmatter span first, got %v", titles(doc))
	}
	if doc.Sections[0].Level != 0 {
		t.Errorf("frontmatter level = %d, want 0", doc.Sections[0].Level)
	}
}

func TestPreambleBeforeFirstHeading(t *testing.T) {
	src := "intro line\nmore intro\n# Heading\nbody\n"
	doc := Parse("x.md", []byte(src))
	if titles(doc)[0] != "(preamble)" {
		t.Fatalf("expected preamble first, got %v", titles(doc))
	}
}

func TestSectionOffsetsReconstructRaw(t *testing.T) {
	src := "# A\naaa\n## B\nbbb\n"
	raw := []byte(src)
	doc := Parse("x.md", raw)
	// Every section span must be a valid slice of raw, and spans must tile
	// the file with no gaps or overlaps.
	prevEnd := 0
	for _, s := range doc.Sections {
		if s.StartByte != prevEnd {
			t.Errorf("gap/overlap: section %q starts at %d, prev ended at %d", s.Title, s.StartByte, prevEnd)
		}
		if s.StartByte < 0 || s.EndByte > len(raw) || s.StartByte > s.EndByte {
			t.Fatalf("section %q has invalid span [%d,%d)", s.Title, s.StartByte, s.EndByte)
		}
		prevEnd = s.EndByte
	}
	if prevEnd != len(raw) {
		t.Errorf("sections end at %d, want %d", prevEnd, len(raw))
	}
}

func TestBOMandCRLFDetected(t *testing.T) {
	src := append([]byte{0xEF, 0xBB, 0xBF}, []byte("# H\r\nbody\r\n")...)
	doc := Parse("x.md", src)
	if !doc.HasBOM {
		t.Error("expected HasBOM=true")
	}
	if !doc.CRLF {
		t.Error("expected CRLF=true")
	}
}

func TestImportsDetected(t *testing.T) {
	src := "# H\n@import ./other.md\nbody\n"
	doc := Parse("x.md", []byte(src))
	if !doc.HasImports {
		t.Error("expected HasImports=true")
	}
}
