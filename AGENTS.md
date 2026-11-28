# Agent guide for LayerLint

## What this repo is

Go CLI + GitHub Action that statically lints Dockerfiles for layer-cache anti-patterns. Website lives in `frontend/` (Vite + React) and deploys to https://layerlint.in.

## Build / test

```bash
go test ./...
go vet ./...
go build -o layerlint ./cmd/layerlint
./layerlint scan Dockerfile
./layerlint rules list --format json
```

Frontend:

```bash
cd frontend && npm install && npm run build
```

`npm run build` runs Vite then `scripts/prerender.mjs` (static HTML for crawlers).

## Add a rule

1. Create `internal/rules/<name>.go` implementing `models.Rule` (`ID()`, `Check()`).
2. Add metadata in `internal/rules/meta.go` (`AllMeta()`).
3. Register in `internal/scanner/scanner.go` (`DefaultRules()`).
4. Unit test in `internal/rules/*_test.go`.
5. Fixture in `testFiles/<id>-failure` (content is a Dockerfile; path is passed with `--dockerfile`).
6. Mirror the rule in `frontend/src/data/rules.js` for `/rules/<id>` pages.
7. Document in `docs/rules.md`.

Rule IDs use the form `dockerfile/<kebab-name>`.

## Exit codes

| Code | Meaning |
|------|---------|
| 0 | Clean at/above `--fail-on-severity` |
| 1 | Findings at/above threshold |
| 2 | Usage / parse / runtime error |

## JSON schema

Stable report schema: `docs/schema/report.schema.json`  
Fields: `schema_version`, `tool`, `version`, `findings[]` (`rule_id`, `severity`, `file`, `line`, `title`, `message`, `suggestion`), `summary.total`, `summary.by_severity`.

## Release asset naming

`layerlint_<version>_<Os>_<Arch>.tar.gz|zip`  
Example: `layerlint_1.0.0_Linux_x86_64.tar.gz`  
Configured via `project_name: layerlint` in `.goreleaser.yml`.

## Do not

- Invent performance claims (no “10x” style marketing).
- Push, tag, or publish from agent sessions unless explicitly asked.
- Break deterministic CI gates by making the default scan require network/LLM.
