// Command dropped shows exactly what an AI coding agent reads from your
// instruction files — and what it silently drops when the file is over a tool's
// hard limit.
package main

import (
	_ "embed"
	"errors"
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/phrypy/dropped/internal/limits"
	"github.com/phrypy/dropped/internal/measure"
	"github.com/phrypy/dropped/internal/parse"
	"github.com/phrypy/dropped/internal/render"
	"github.com/phrypy/dropped/internal/scan"
)

//go:embed limits.toml
var defaultLimits []byte

// version is overridden at release time via -ldflags "-X main.version=...".
var version = "dev"

const (
	exitOK       = 0
	exitTruncate = 1
	exitUsage    = 2
)

func main() { os.Exit(run(os.Args[1:])) }

func run(args []string) int {
	fs := flag.NewFlagSet("dropped", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	var (
		target     = fs.String("target", "", "tool to check against (e.g. codex); see --list-tools")
		limitFlag  = fs.String("limit", "", "manual limit, e.g. 32k or 32768 (overrides --target)")
		unitFlag   = fs.String("unit", "bytes", "unit for --limit: bytes | chars")
		jsonOut    = fs.Bool("json", false, "emit JSON (schemaVersion-tagged)")
		ciMode     = fs.Bool("ci", false, "exit 1 if any file would be truncated")
		limitsPath = fs.String("limits", "", "path to a custom limits.toml")
		listTools  = fs.Bool("list-tools", false, "list known tools and their sourced limits")
		showVer    = fs.Bool("version", false, "print version and exit")
		noColor    = fs.Bool("no-color", false, "disable colored output")
	)
	fs.Usage = func() { usage(fs) }

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exitOK
		}
		return exitUsage
	}
	if *showVer {
		fmt.Println("dropped", version)
		return exitOK
	}

	db, err := loadDB(*limitsPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		return exitUsage
	}
	if *listTools {
		render.ListTools(os.Stdout, db)
		return exitOK
	}

	limit, unit, hasLimit, fileOnly, tool, code := resolveLimit(db, *target, *limitFlag, *unitFlag)
	if code != exitOK {
		return code
	}

	paths := fs.Args()
	if len(paths) == 0 {
		paths = []string{"."}
	}
	files, err := scan.Find(paths, fileOnly)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		return exitUsage
	}
	if len(files) == 0 {
		render.NoFiles(os.Stdout, paths, fileOnly)
		return exitOK
	}

	var results []measure.Result
	anyTrunc := false
	for _, f := range files {
		raw, err := os.ReadFile(f)
		if err != nil {
			fmt.Fprintf(os.Stderr, "warning: skipping %s: %v\n", f, err)
			continue
		}
		doc := parse.Parse(f, raw)
		res := measure.Analyze(doc, limit, unit, hasLimit)
		results = append(results, res)
		if res.Truncated {
			anyTrunc = true
		}
	}

	if *jsonOut {
		if err := render.JSON(os.Stdout, results, tool); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			return exitUsage
		}
	} else {
		render.Human(os.Stdout, results, tool, colorEnabled(*noColor))
	}

	if *ciMode && anyTrunc {
		return exitTruncate
	}
	return exitOK
}

func resolveLimit(db *limits.DB, target, limitFlag, unitFlag string) (limit int64, unit limits.Unit, hasLimit bool, fileOnly string, tool *limits.Tool, code int) {
	unit = limits.Bytes
	switch {
	case limitFlag != "":
		v, err := parseSize(limitFlag)
		if err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			return 0, unit, false, "", nil, exitUsage
		}
		u := limits.Unit(unitFlag)
		if !u.Valid() {
			fmt.Fprintf(os.Stderr, "error: --unit must be %q or %q\n", limits.Bytes, limits.Chars)
			return 0, unit, false, "", nil, exitUsage
		}
		return v, u, true, "", nil, exitOK
	case target != "":
		t, ok := db.Lookup(target)
		if !ok {
			fmt.Fprintf(os.Stderr, "error: unknown tool %q. Known: %s\n", target, strings.Join(db.Names(), ", "))
			return 0, unit, false, "", nil, exitUsage
		}
		return t.Limit, t.Unit, true, t.File, t, exitOK
	default:
		// Measurement-only mode: no verdict, just sizes.
		return 0, unit, false, "", nil, exitOK
	}
}

func loadDB(path string) (*limits.DB, error) {
	data := defaultLimits
	if path != "" {
		b, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		data = b
	}
	return limits.Load(data)
}

// parseSize parses "32768", "32k", "32K", "1m" into a count. k/m/g are binary
// (1024-based), matching how byte limits like Codex's "32 KiB" are expressed.
func parseSize(s string) (int64, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, errors.New("empty --limit")
	}
	mult := int64(1)
	last := s[len(s)-1]
	switch last {
	case 'k', 'K':
		mult, s = 1024, s[:len(s)-1]
	case 'm', 'M':
		mult, s = 1024*1024, s[:len(s)-1]
	case 'g', 'G':
		mult, s = 1024*1024*1024, s[:len(s)-1]
	}
	n, err := strconv.ParseInt(strings.TrimSpace(s), 10, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid --limit %q", s)
	}
	if n <= 0 {
		return 0, errors.New("--limit must be > 0")
	}
	return n * mult, nil
}

func colorEnabled(noColor bool) bool {
	if noColor || os.Getenv("NO_COLOR") != "" {
		return false
	}
	info, err := os.Stdout.Stat()
	if err != nil {
		return false
	}
	return info.Mode()&os.ModeCharDevice != 0
}

func usage(fs *flag.FlagSet) {
	fmt.Fprint(os.Stderr, `dropped — see what your AI coding agent silently drops

USAGE:
  dropped [flags] [paths...]

  Paths may be files or directories. Directories are scanned for AGENTS.md
  (nested), CLAUDE.md and .cursorrules. Defaults to the current directory.

EXAMPLES:
  dropped --target codex                 check AGENTS.md against Codex's limit
  dropped --target codex --ci .          fail CI if anything is truncated
  dropped --limit 12000 --unit chars f   check against a manual char limit
  dropped AGENTS.md                       measurement only (no verdict)
  dropped --list-tools                    show known tools and their sources

FLAGS:
`)
	fs.PrintDefaults()
}
