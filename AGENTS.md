# AGENTS.md — util-go

Context for AI agents working in this repository.

## Project overview

**util-go** is a shared Go module (`github.com/SiliconLabsSoftware/util-go`) of Silicon Labs wireless tooling libraries. It is a **single module** with multiple importable packages; package directories use the `w_` prefix.

Consumers include Wing/SDM tooling, SLT helpers, wing-inst, gavel, and related tools. Prefer editing this library in place when a consumer uses a local `go.work` that includes `../util-go` (or similar).

See [README.md](./README.md) for package summaries, workspace setup, and release tagging.

## Repository layout

| Path        | Purpose                                                                 |
| ----------- | ----------------------------------------------------------------------- |
| `w_go/`     | Cross-cutting helpers (FS, downloads, zip, HTTP, progress, emoji)       |
| `w_pkg/`    | SLT/Wing archive package distro, install, search, update sites          |
| `w_apack/`  | Adapter pack load/run model and `apack.json` validation                 |
| `w_dev/`    | Dev/CI helpers (Go build, git, SLT locate/get, Artifactory/GitHub utils)|
| `w_pcapng/` | PCAPNG encode/decode and Silabs-oriented capture conversion             |
| `w_dch/`    | Debug-channel framed messages                                           |
| `w_isd/`    | Network Analyzer ISD read/write                                         |
| `w_net/`    | Local sim/discovery helpers                                             |
| `w_storage/`| Directory-backed JSON blob storage                                      |
| `w_mcp/`    | MCP-oriented metadata types                                             |
| `w_md/`     | Markdown helpers (PDF / Word .docx / Excel .xlsx → Markdown)            |
| `src-dev/`  | Dev/CI CLI (`go run ./src-dev …`); see **src-dev CLI** below             |
| `VERSION`   | Semver `X.Y.Z` (no `v` prefix); must match release tags                 |
| `docs/api/` | Generated Markdown API reference (GitHub-readable; do not hand-edit)    |

## src-dev CLI

Dev-time and CI-time logic for this repo belongs in [`src-dev/main.go`](./src-dev/main.go) (invoked as `go run ./src-dev …`). Prefer extending that CLI over adding ad-hoc scripts or workflow shell for the same jobs.

- Put new commands/subcommands in `src-dev/` (keep entry via `main.go`; split helpers into sibling files in `src-dev/` only when needed).
- **No Cobra, Viper, or other CLI frameworks** under `src-dev/`. Use plain `os.Args` (and stdlib only beyond this module’s own packages). Do not add dependencies to `go.mod` just for `src-dev`.
- Reusable library logic still lives in the appropriate `w_*` package (e.g. `w_dev`); `src-dev` should call those APIs.

Example: release tag vs `VERSION` is `go run ./src-dev version check <tag>` (used by `.github/workflows/release.yml`).

## API documentation (keep in sync)

API reference for this module lives in committed Markdown under [`docs/api/`](./docs/api/), generated from Go doc comments (not pkg.go.dev).

**Source of truth:** exported symbols and comments in each `w_*` package. Prefer a `doc.go` with a `// Package …` overview per package.

**How to regenerate:** from the all-go workspace root, run `./g api-docs`, or ask an agent to run the `create-api-docs` skill in that workspace. That command rewrites `docs/api/` for every library in `entities.json`, including this one.

**When agents change exported API** (new/renamed/removed exported types, funcs, methods, or meaningful doc comment changes): regenerate `docs/api/` in the same change set so GitHub stays in sync. Do not hand-edit generated `docs/api/*.md` files.

## Development commands

```bash
go build -v ./...
go test ./...
```

CI runs the same on `main` and PRs (see `.github/workflows/go.yml`).

If depending on non-public Silicon Labs modules: `export GOPRIVATE=github.com/SiliconLabsSoftware/*` (see `go-private-modules.md`).

## VERSION bump policy (required for agent work)

Every new unit of work that **starts from `main`** must bump the **patch** level in the root [`VERSION`](./VERSION) file (e.g. `0.1.8` → `0.1.9`).

When an AI agent authors changes in this repo:

1. Check the current git branch.
2. If the work is based on / started from **`main`**, verify whether `VERSION` has already been increased on the current branch relative to `origin/main` (or the merge-base with `main`).
3. **If `VERSION` has not yet been increased** for this line of work, increment the patch component automatically as part of the change set.
4. **If `VERSION` is already higher than on `main`** (bump already done on this branch), **do not bump again**.

Do not bump for drive-by reads, docs-only exploration with no repo edits, or when explicitly told not to. Releases still require tagging `vX.Y.Z` to match `VERSION` (see README).

### How to check

```bash
git branch --show-current
git show origin/main:VERSION 2>/dev/null || git show main:VERSION
cat VERSION
```

Bump only the patch segment unless the user asks for a minor/major bump.

## Coding conventions

- Match existing Go style in the package you edit (`gofmt`, copyright headers, `w_` package names).
- Keep changes scoped to the requested package; avoid drive-by refactors across unrelated `w_*` trees.
- For `w_apack` validation behavior, align with the Adapter Pack Specification and existing `ValidateApackJson` contracts (`path` → `bool`, warnings string, `error`; load via `LoadAdapterPack` after structural checks — load failures are errors, not warnings).
- Prefer extending tests next to the package (`*_test.go`) when behavior changes.
- Dev/CI tooling: extend `src-dev/` (plain Go, no Cobra/Viper); see **src-dev CLI**.

## When editing

- Library API changes affect many consumers — prefer additive, backward-compatible changes.
- After behavioral changes, run `go test` for the touched package at minimum (`go test ./w_apack/`, etc.).
- After exported API or public doc-comment changes, regenerate [`docs/api/`](./docs/api/) from the all-go workspace with `./g api-docs`.
- Do not commit `go.work` / local replace hacks into this module; consumers use workspaces.
