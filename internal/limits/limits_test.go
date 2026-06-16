package limits

import (
	"os"
	"strings"
	"testing"
)

const validRow = `
schema_version = 1
[[tool]]
name = "codex"
aliases = ["openai-codex"]
file = "AGENTS.md"
limit = 32768
unit = "bytes"
source = "https://example.com/bug"
last_verified = "2026-06-16"
`

func TestLoadValid(t *testing.T) {
	db, err := Load([]byte(validRow))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	tool, ok := db.Lookup("CODEX")
	if !ok {
		t.Fatal("expected case-insensitive lookup of codex")
	}
	if tool.Limit != 32768 || tool.Unit != Bytes {
		t.Errorf("got limit=%d unit=%s", tool.Limit, tool.Unit)
	}
	if _, ok := db.Lookup("openai-codex"); !ok {
		t.Error("expected alias lookup to succeed")
	}
}

func TestRejectMissingSource(t *testing.T) {
	src := strings.Replace(validRow, `source = "https://example.com/bug"`, "", 1)
	if _, err := Load([]byte(src)); err == nil || !strings.Contains(err.Error(), "source") {
		t.Fatalf("expected missing-source error, got %v", err)
	}
}

func TestRejectBadUnit(t *testing.T) {
	src := strings.Replace(validRow, `unit = "bytes"`, `unit = "tokens"`, 1)
	if _, err := Load([]byte(src)); err == nil || !strings.Contains(err.Error(), "unit") {
		t.Fatalf("expected bad-unit error, got %v", err)
	}
}

func TestRejectBadDate(t *testing.T) {
	src := strings.Replace(validRow, `last_verified = "2026-06-16"`, `last_verified = "yesterday"`, 1)
	if _, err := Load([]byte(src)); err == nil || !strings.Contains(err.Error(), "last_verified") {
		t.Fatalf("expected bad-date error, got %v", err)
	}
}

func TestRejectDuplicate(t *testing.T) {
	src := validRow + `
[[tool]]
name = "codex"
file = "AGENTS.md"
limit = 100
unit = "bytes"
source = "https://example.com/other"
last_verified = "2026-06-16"
`
	if _, err := Load([]byte(src)); err == nil || !strings.Contains(err.Error(), "duplicate") {
		t.Fatalf("expected duplicate error, got %v", err)
	}
}

func TestRejectUnknownSchemaVersion(t *testing.T) {
	src := strings.Replace(validRow, "schema_version = 1", "schema_version = 99", 1)
	if _, err := Load([]byte(src)); err == nil || !strings.Contains(err.Error(), "schema_version") {
		t.Fatalf("expected schema_version error, got %v", err)
	}
}

// TestShippedLimitsFileValid guards every contributor PR: the limits.toml we
// ship must always pass validation.
func TestShippedLimitsFileValid(t *testing.T) {
	data, err := os.ReadFile("../../limits.toml")
	if err != nil {
		t.Fatalf("read shipped limits.toml: %v", err)
	}
	if _, err := Load(data); err != nil {
		t.Fatalf("shipped limits.toml is invalid: %v", err)
	}
}
