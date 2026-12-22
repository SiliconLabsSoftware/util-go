# util-go

[![Go](https://github.com/SiliconLabsSoftware/util-go/actions/workflows/go.yml/badge.svg)](https://github.com/SiliconLabsSoftware/util-go/actions/workflows/go.yml)
[![Security Scan](https://github.com/SiliconLabsSoftware/util-go/actions/workflows/trufflehog.yml/badge.svg)](https://github.com/SiliconLabsSoftware/util-go/actions/workflows/trufflehog.yml)

Shared Go libraries for Silicon Labs wireless tooling (SLT, package distribution, Network Analyzer–related capture formats, and supporting utilities). This repository is a **single Go module** with multiple importable packages. Package names use the `w_` prefix.

**Module path:** `github.com/SiliconLabsSoftware/util-go`
**Go version:** see [`go.mod`](go.mod).

## Using the module

Add the module to your project:

```bash
go get github.com/SiliconLabsSoftware/util-go@latest
```

If you also depend on Silicon Labs modules that are not public, set:

```bash
export GOPRIVATE=github.com/SiliconLabsSoftware/*
```

See [`go-private-modules.md`](go-private-modules.md) for private-module and workspace guidance.

Import the package you need by subdirectory, for example:

```go
import "github.com/SiliconLabsSoftware/util-go/w_go"
import "github.com/SiliconLabsSoftware/util-go/w_pkg"
```

## API reference

Per-package Markdown API docs (generated from Go comments) are in [`docs/api/`](./docs/api/). Regenerate them from the all-go workspace with `./g api-docs`.

## Packages

| Package         | Purpose                                                                                                                                                                                                                                                                                                            |
| --------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| **`w_go`**      | Cross-cutting helpers: OS/arch checks, filesystem helpers, downloads (including concurrent and [grab](https://github.com/cavaliergopher/grab)-based), hashing/crypto helpers, zip/unzip, HTTP utilities, terminal progress and yes/no prompts, emoji/feedback helpers.                                             |
| **`w_pkg`**     | **SLT / Wing archive packages:** JSON types for distro, site, and local install metadata; discovery, listing, search, install, uninstall, update, and printing of packages. Installation logic follows SLT archive package distribution conventions (under `~/.silabs/slt/installs/archive` and related metadata). |
| **`w_pcapng`**  | **PCAPNG:** block types, options, decoding/encoding, and conversion between capture-related formats. Supports Silicon Labs–specific link types (e.g. debug channel, 802.15.4 variants), custom PEN options, and conversion paths involving ISD and Network Analyzer–style logs.                                    |
| **`w_dch`**     | **Silicon Labs debug channel:** parse and build framed debug messages (protocol versions 2 and 3), timestamps, types, and helpers used with capture/export tooling.                                                                                                                                                |
| **`w_isd`**     | **ISD files:** read and write Network Analyzer ISD inputs (segments, timing, paths, decryptor metadata).                                                                                                                                                                                                           |
| **`w_net`**     | **Local simulation / discovery:** pick a free TCP port in a range, write adapter discovery JSON files (e.g. under an `.adapter`-style directory) for multi-port sim adapters.                                                                                                                                      |
| **`w_dev`**     | **Development and CI helpers:** run or build Go programs from source trees, git helpers (e.g. tagging), zip download/extract patterns—intended for build scripts and tooling.                                                                                                                                     |
| **`w_slconf`**  | **SLT configuration files (`*.slconf`):** resolve `include`/`prepend` inheritance per the SLT Configuration File Specification, typed value lookups, list-modifying helpers, discovery of the slconf file in a directory, and comment-preserving atomic writes (including text-level editing of a file's `include` array). Pluggable filesystem for testing. |
| **`w_storage`** | **Directory-backed storage:** optional lock files, touch timestamps, and JSON blob storage with URL-safe keys under a single directory.                                                                                                                                                                            |
| **`w_mcp`**     | **MCP-oriented metadata types:** structs for describing roots, tools, prompts, and resources (e.g. for documenting or generating MCP server manifests—not a full MCP protocol implementation).                                                                                                                     |
| **`w_md`**      | **Markdown helpers:** convert PDF, Word (.docx), or Excel (.xlsx) to Markdown (`FileToMarkdown` auto-detects format; pure Go).                                                                                                                                                                                 |

## Dependencies

Direct module requirements include [semver](https://github.com/Masterminds/semver), [grab](https://github.com/cavaliergopher/grab), [testify](https://github.com/stretchr/testify), [multierr](https://github.com/uber-go/multierr), [ledongthuc/pdf](https://github.com/ledongthuc/pdf), [excelize](https://github.com/xuri/excelize), [go-toml](https://github.com/pelletier/go-toml), `golang.org/x/exp`, and `golang.org/x/term`. See [`go.mod`](go.mod) for pinned versions.

## Development

For multi-module workspaces and authenticated module fetch, see [`go-private-modules.md`](go-private-modules.md).

From the repository root:

```bash
go build -v ./...
go test ./...
```

CI (on `main` and pull requests) runs the same build and test steps; the workflow is defined in [`.github/workflows/go.yml`](.github/workflows/go.yml).

## Releases

Releases are created by the [`release`](.github/workflows/release.yml) workflow when you push a **semantic-version tag** `vX.Y.Z` (digits only, e.g. `v1.2.3`).

1. **Set the version** in the root [`VERSION`](VERSION) file to `X.Y.Z` (no `v` prefix). The workflow runs `go run ./src-dev version check` (via `w_dev.MatchesVersion`); if the tag and `VERSION` differ, the job fails and no GitHub release is created.
2. **Commit** the `VERSION` update (with any other release changes) on the branch you intend to tag.
3. **Create and push the tag** from that commit, for example:

    ```bash
    git tag v1.2.3
    git push origin v1.2.3
    ```

4. **Release notes** are filled in automatically: commit subjects from the previous highest `vX.Y.Z` tag up to the new tag (chronological order), or the full history to the tag if there is no prior semver tag.

The current version recorded in `VERSION` is the source of truth for what tag you must push next.

## Contributing

See [CONTRIBUTING.md](.github/CONTRIBUTING.md). Community behaviour is governed by the [Code of Conduct](./CODE_OF_CONDUCT.md). Contributors must sign the [CLA](./CLA.md).

## License

Licensed under the [Apache License 2.0](./LICENSE.md). Source file headers may also carry Silicon Labs copyright notices.
