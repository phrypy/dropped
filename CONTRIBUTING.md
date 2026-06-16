# Contributing to dropped

The most valuable contribution is **adding a tool's truncation limit**. It's a one-block change and it makes the tool useful for more people instantly.

## Add a tool limit (the 3-step PR)

1. **Add a block to [`limits.toml`](limits.toml):**

   ```toml
   [[tool]]
   name = "yourtool"
   aliases = ["alt-name"]        # optional
   file = "AGENTS.md"            # which instruction file the limit applies to
   limit = 12000                 # the hard cut
   unit = "chars"                # "bytes" or "chars" (chars = Unicode code points)
   source = "https://github.com/owner/repo/issues/123"   # REQUIRED: proof of the limit
   last_verified = "2026-06-16"  # REQUIRED: the date you confirmed it
   note = "When it truncates and how to work around it."
   ```

2. **Cite a real source.** A linked bug report, changelog, doc, or commit that shows the limit. PRs without a verifiable source can't be merged — an unsourced number is how this tool would ship a false positive, which is the one thing that kills trust in a linter.

3. **Open the PR.** CI runs `go test ./...`, which includes a check that `limits.toml` is valid. If it's green, you're done.

> Not sure of the exact number? Open an issue with what you've observed and a link — half a verified data point is still useful.

## What belongs in v1

`dropped` ships only **deterministic, verifiable** checks: hard byte/char limits you can confirm by hand. We deliberately do **not** add:

- token-window estimates against proprietary tokenizers (can't be verified),
- runtime hooks into agents,
- noisy heuristics that produce false positives.

If a proposed feature can cry wolf, it needs to be opt-in and clearly labeled, or it doesn't ship. When in doubt, open an issue first.

## Code changes

```sh
go test ./...     # must pass
go vet ./...      # must be clean
gofmt -l .        # must print nothing
```

- Keep the core honest: byte offsets are the source of truth; sections are an annotation on top.
- New parsing behavior needs a fixture or table test — especially anything touching encodings (BOM, CRLF), code fences, or frontmatter, which are the false-positive landmines.

## Reporting a wrong number

If `dropped` reports a cut that doesn't match reality, that's the highest-priority bug. Open an issue with the file (or a redacted repro), the `--target`/`--limit` used, and what the tool actually did. Include `dropped --json` output if you can.
