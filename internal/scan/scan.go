// Package scan locates agent-instruction files under the given paths.
package scan

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// DefaultNames are the instruction files dropped recognises when handed a
// directory. AGENTS.md is the converging cross-tool standard and may be nested.
var DefaultNames = []string{"AGENTS.md", "CLAUDE.md", ".cursorrules", ".windsurfrules", "GEMINI.md"}

var skipDirs = map[string]bool{
	".git":         true,
	"node_modules": true,
	"vendor":       true,
}

// Find returns instruction files under paths. A path that is a file is returned
// as-is (so you can point dropped at one file); a directory is walked for known
// instruction filenames. When only is non-empty, only that filename is matched
// (used when a --target pins a specific file like AGENTS.md).
func Find(paths []string, only string) ([]string, error) {
	var out []string
	seen := map[string]bool{}
	add := func(p string) {
		abs, err := filepath.Abs(p)
		if err != nil {
			abs = p
		}
		if !seen[abs] {
			seen[abs] = true
			out = append(out, p)
		}
	}

	for _, p := range paths {
		info, err := os.Stat(p)
		if err != nil {
			return nil, err
		}
		if !info.IsDir() {
			add(p)
			continue
		}
		walkErr := filepath.WalkDir(p, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return nil // skip unreadable entries rather than aborting
			}
			if d.IsDir() {
				if skipDirs[d.Name()] {
					return fs.SkipDir
				}
				return nil
			}
			if matches(d.Name(), only) {
				add(path)
			}
			return nil
		})
		if walkErr != nil {
			return nil, walkErr
		}
	}
	return out, nil
}

func matches(name, only string) bool {
	if only != "" {
		return strings.EqualFold(name, only)
	}
	for _, n := range DefaultNames {
		if strings.EqualFold(name, n) {
			return true
		}
	}
	return false
}
