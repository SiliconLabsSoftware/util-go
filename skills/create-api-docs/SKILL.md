---
name: create-api-docs
description: >-
  Generate GitHub-readable Markdown API reference for util-go packages from Go
  doc comments using gomarkdoc into docs/api/. Use when the user asks to create,
  regenerate, refresh, or sync API documentation, godoc Markdown, or docs/api.
---

# Create API docs

Generate committed Markdown API docs under `docs/api/` from Go source comments.
This is the repo’s GitHub-native API reference (private module; do not rely on pkg.go.dev).

## When to run

- User asks to create/regenerate API docs
- Exported API changed and docs should stay in sync (see AGENTS.md)

## Prerequisites

- Repo root is the util-go module
- Network available for `go run` the first time gomarkdoc is fetched

## Workflow

Copy and track:

```
API docs:
- [ ] Ensure package overviews (doc.go)
- [ ] Run scripts/generate-api-docs.sh
- [ ] Confirm docs/api/ looks right
- [ ] Link from README if missing
```

### 1. Package overviews

Each `w_*` package should have a `doc.go` with a proper package comment:

```go
/*
Copyright © YYYY Silicon Labs
*/

// Package w_example provides …
package w_example
```

Rules:

- Put the real overview in `// Package <name> …` immediately above `package` (only in `doc.go`).
- **Any comment glued to `package` (no blank line) becomes package documentation** and is concatenated across files. That is why repeated `Copyright` lines appeared in Markdown.
- Keep a blank line between copyright / file notes and `package` in every other `.go` file so they are *not* package docs.
- Prefer additive `doc.go` files over rewriting every file header.
- Do not invent detailed per-symbol docs in this skill unless the user asks; generation uses existing comments.

If a package already has a correct `doc.go`, leave it alone. Before generating, if package Markdown still shows `Copyright` spam or unrelated file blurbs, insert the missing blank lines and regenerate.

### 2. Generate

From the repository root, run:

```bash
./scripts/generate-api-docs.sh
```

The script:

- Runs `gomarkdoc` (via `go run`, pinned version) for all module packages
- Writes `docs/api/<package>.md` (e.g. `docs/api/w_go.md`)
- Writes `docs/api/README.md` index linking those files

Do not hand-edit generated `docs/api/*.md` except `README.md` only if the script’s index is insufficient—prefer fixing the script.

### 3. Verify

- `docs/api/README.md` lists every `w_*` package from `go list ./...`
- Spot-check one package page for import path and exported symbols
- Root [README.md](../../README.md) should link to `docs/api/` (add a short “API reference” link if missing)

### 4. Out of scope

- VERSION bump only if this change set also edits the repo under normal AGENTS.md policy
- pkg.go.dev / GitHub Pages setup
- Rewriting all copyright headers repo-wide (optional follow-up if package docs show copyright noise)

## Output layout

```
docs/api/
  README.md    # index (generated)
  w_go.md
  w_pkg.md
  …
```
