# LayerLint

[![Release](https://img.shields.io/github/v/release/vviveksharma/layerLint)](https://github.com/vviveksharma/layerLint/releases)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)
[![Go Report Card](https://goreportcard.com/badge/github.com/vviveksharma/layerLint)](https://goreportcard.com/report/github.com/vviveksharma/layerLint)
[![CI](https://github.com/vviveksharma/layerLint/actions/workflows/verify.yml/badge.svg)](https://github.com/vviveksharma/layerLint/actions/workflows/verify.yml)

Dockerfile linter that finds layer-cache anti-patterns before they slow your CI builds.

![alt text](readme.png)

## Quickstart

```bash
go install github.com/vviveksharma/layerLint/cmd/layerlint@latest
layerlint scan .
```

Sample output:

```
HIGH Dockerfile:4
Dependency install runs after broad source copy

This dependency step runs after a broad COPY/ADD, so source changes can invalidate the dependency cache.

Suggestion:
Copy dependency manifests first, install dependencies, then copy the rest of the source.
```

Other install options:

```bash
# Checksum-verified install script (Linux/macOS)
curl -sSL https://raw.githubusercontent.com/vviveksharma/layerLint/main/install.sh | sh

# From a release archive (asset name: layerlint_<version>_<Os>_<Arch>.tar.gz|zip)
# Both layerlint_* and legacy layerLint_* names work; the installer resolves the
# exact name from the release's checksums.txt.
# Example: layerLint_2.0.0_Linux_x86_64.tar.gz or layerlint_2.1.0_Linux_x86_64.tar.gz
```

Website: [https://layerlint.in](https://layerlint.in)

## What it checks

- Copying everything before `npm install` / `go mod download` (cache bust)
- Using `FROM node:latest` (non-reproducible)
- Running as root
- Missing `.dockerignore`
- And more — see [docs/rules.md](docs/rules.md) or `layerlint rules list`

## Usage

```bash
layerlint scan .                          # recursive discovery
layerlint scan Dockerfile app.dockerfile  # multiple files
layerlint scan --dockerfile Dockerfile    # backwards-compatible flag

layerlint scan . --format json --output report.json
layerlint scan . --format sarif --output results.sarif
layerlint scan . --format html --output report.html
layerlint scan . --fail-on-severity high

layerlint rules list
layerlint rules explain broad-copy-before-deps
layerlint version
```

### Exit codes

| Code | Meaning |
|------|---------|
| 0 | No findings at or above `--fail-on-severity` |
| 1 | Findings at or above the threshold |
| 2 | Usage, parse, or runtime error |

JSON schema: [docs/schema/report.schema.json](docs/schema/report.schema.json)

## MCP

LayerLint ships a read-only Model Context Protocol server over stdio. It exposes
`scan_path`, `lint_dockerfile`, `list_rules`, and `explain_rule` to AI coding
agents. See [mcp_tools.md](mcp_tools.md) for every command with real server
responses.

Listed on [MCPRush](https://mcprush.com/claim?s=layerlint-mcp). Website guide: [layerlint.in/#mcp](https://layerlint.in/#mcp).

Claude Desktop / Cursor:

```json
{"mcpServers":{"layerlint":{"command":"layerlint","args":["mcp"]}}}
```

Claude Code:

```bash
claude mcp add layerlint -- layerlint mcp
```

Codex (`~/.codex/config.toml`):

```toml
[mcp_servers.layerlint]
command = "layerlint"
args = ["mcp"]
```

## LayerLint vs Hadolint vs Dive

| Tool | What it does | When to use it |
|------|----------------|----------------|
| **LayerLint** | Static Dockerfile lint focused on **layer-cache** anti-patterns (and related reproducibility/security checks). Offline CLI + CI/Action. | You want fast CI gates for cache-busting Dockerfile patterns. |
| **Hadolint** | General Dockerfile linter (best-practice rules) that also uses ShellCheck for shell inside `RUN`. | Broad Dockerfile style/best-practice linting, including shell in `RUN`. Source: [hadolint/hadolint](https://github.com/hadolint/hadolint). |
| **Dive** | Explores a **built** image’s layers, file changes, and estimated wasted space. | After build, inspect image contents/efficiency. Source: [wagoodman/dive](https://github.com/wagoodman/dive). |

Overlap: LayerLint and Hadolint both lint Dockerfiles statically; they emphasize different rule sets. Dive analyzes images, not Dockerfiles. Many teams use a Dockerfile linter in CI and Dive when investigating image size.

## CI / GitHub Action

```yaml
- uses: vviveksharma/layerLint@main
  with:
    dockerfile: ./Dockerfile
    fail-on-severity: high
```

More examples: [docs/ci-cd-integration.md](docs/ci-cd-integration.md) and [`.github/workflows/examples/`](.github/workflows/examples/).

### Pre-commit

```yaml
# .pre-commit-config.yaml
repos:
  - repo: https://github.com/vviveksharma/layerLint
    rev: v1.0.1   # pin a release tag
    hooks:
      - id: layerlint
```

## Platform-specific install notes

<details>
<summary>macOS / Linux archive</summary>

```bash
tar -xzf layer[Ll]int_*.tar.gz
chmod +x layerlint
sudo mv layerlint /usr/local/bin/
```

</details>

<details>
<summary>Windows zip</summary>

Extract `layerlint.exe` and add its folder to `PATH`.

</details>

## Testing

```bash
go test ./...
go build -o layerlint ./cmd/layerlint
./layerlint scan --dockerfile testFiles/broad-copy-before-deps-failure
```

Fixtures in `testFiles/` are intentionally bad Dockerfiles (passed via `--dockerfile`).


### Run LayerLint MCP using Docker

LayerLint can also run as a containerized MCP server.

Pull the image:

```bash
docker pull ghcr.io/vviveksharma/layerlint:3.0.0
```

Start the MCP server:

```bash
docker run -i --rm \
  -v "$PWD":/work:ro \
  -w /work \
  ghcr.io/vviveksharma/layerlint:3.0.0 \
  mcp
```

The project directory is mounted read-only at `/work`.

Configure your MCP client:

```json
{
  "mcpServers": {
    "layerlint": {
      "command": "docker",
      "args": [
        "run",
        "-i",
        "--rm",
        "-v",
        "/absolute/path/to/project:/work:ro",
        "-w",
        "/work",
        "ghcr.io/vviveksharma/layerlint:3.0.0",
        "mcp"
      ]
    }
  }
}
```

Available MCP tools:

- `scan_path`
- `lint_dockerfile`
- `list_rules`
- `explain_rule`

See [MCP Tool Documentation](mcp_tools.md) for tool schemas and examples.


## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) and [AGENTS.md](AGENTS.md).

1. Add a rule file under `internal/rules/`
2. Implement `ID()` + `Check()`
3. Add metadata in `internal/rules/meta.go`
4. Register in `internal/scanner/scanner.go`
5. Add tests + a `testFiles/*-failure` fixture

## Links

- [Rules](docs/rules.md)
- [CI/CD](docs/ci-cd-integration.md)
- [Reports](docs/report-generation.md)
- [Releasing](RELEASING.md)
- [Releases](https://github.com/vviveksharma/layerLint/releases)

MIT License — Copyright (c) 2026 Vivek Sharma
