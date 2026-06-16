// Package limits loads and validates the community-editable table of per-tool
// truncation limits (limits.toml).
//
// Every row must cite a source and a verification date. An unsourced limit is
// exactly how this tool would ship a false positive, so validation is strict on
// purpose — see validate.
package limits

import (
	"fmt"
	"strings"
	"time"

	"github.com/BurntSushi/toml"
)

// Unit is how a tool measures its instruction file before truncating.
type Unit string

const (
	// Bytes counts raw file bytes (e.g. Codex's 32 KiB project_doc_max_bytes).
	Bytes Unit = "bytes"
	// Chars counts Unicode code points (runes).
	Chars Unit = "chars"
)

// Valid reports whether u is a unit dropped understands.
func (u Unit) Valid() bool { return u == Bytes || u == Chars }

// Tool is one row in limits.toml.
type Tool struct {
	Name         string   `toml:"name"`
	Aliases      []string `toml:"aliases"`
	File         string   `toml:"file"`          // the instruction file this limit applies to, e.g. "AGENTS.md"
	Limit        int64    `toml:"limit"`         // the hard cut, expressed in Unit
	Unit         Unit     `toml:"unit"`          // bytes | chars
	Source       string   `toml:"source"`        // link to vendor bug / doc / commit proving the limit
	LastVerified string   `toml:"last_verified"` // YYYY-MM-DD
	Note         string   `toml:"note"`
}

// DB is the parsed limits.toml.
type DB struct {
	SchemaVersion int    `toml:"schema_version"`
	Tools         []Tool `toml:"tool"`
}

// Load parses and validates a limits.toml document.
func Load(data []byte) (*DB, error) {
	var db DB
	if err := toml.Unmarshal(data, &db); err != nil {
		return nil, fmt.Errorf("parse limits: %w", err)
	}
	if err := db.validate(); err != nil {
		return nil, err
	}
	return &db, nil
}

func (db *DB) validate() error {
	if db.SchemaVersion != 1 {
		return fmt.Errorf("unsupported schema_version %d (this build understands 1)", db.SchemaVersion)
	}
	seen := map[string]bool{}
	for i := range db.Tools {
		t := &db.Tools[i]
		where := t.Name
		if where == "" {
			where = fmt.Sprintf("tool[%d]", i)
		}
		if t.Name == "" {
			return fmt.Errorf("%s: missing name", where)
		}
		if t.File == "" {
			return fmt.Errorf("%s: missing file", where)
		}
		if t.Limit <= 0 {
			return fmt.Errorf("%s: limit must be > 0", where)
		}
		if !t.Unit.Valid() {
			return fmt.Errorf("%s: unit must be %q or %q, got %q", where, Bytes, Chars, t.Unit)
		}
		// Provenance is mandatory. A limit nobody can verify is a false positive
		// waiting to happen, and a false positive is how this tool loses trust.
		if strings.TrimSpace(t.Source) == "" {
			return fmt.Errorf("%s: missing source (cite the vendor bug/doc/commit that proves this limit)", where)
		}
		if _, err := time.Parse("2006-01-02", t.LastVerified); err != nil {
			return fmt.Errorf("%s: last_verified must be YYYY-MM-DD, got %q", where, t.LastVerified)
		}
		key := strings.ToLower(t.Name)
		if seen[key] {
			return fmt.Errorf("duplicate tool name %q", t.Name)
		}
		seen[key] = true
	}
	return nil
}

// Lookup finds a tool by name or alias, case-insensitively.
func (db *DB) Lookup(name string) (*Tool, bool) {
	n := strings.ToLower(strings.TrimSpace(name))
	for i := range db.Tools {
		t := &db.Tools[i]
		if strings.ToLower(t.Name) == n {
			return t, true
		}
		for _, a := range t.Aliases {
			if strings.ToLower(a) == n {
				return t, true
			}
		}
	}
	return nil, false
}

// Names returns the canonical tool names, for help and error messages.
func (db *DB) Names() []string {
	out := make([]string, 0, len(db.Tools))
	for _, t := range db.Tools {
		out = append(out, t.Name)
	}
	return out
}
