# Contributing to LayerLint

Thanks for helping. Keep changes small, tested, and free of unverifiable marketing claims.

## Development setup

```bash
git clone https://github.com/vviveksharma/layerLint
cd layerLint
go test ./...
go build -o layerlint ./cmd/layerlint
```

Optional website:

```bash
cd frontend && npm install && npm run dev
```

## Pull requests

- Run `go vet ./... && go test ./...` before opening a PR.
- For rule changes, update `internal/rules/meta.go`, `docs/rules.md`, and `frontend/src/data/rules.js`.
- Prefer fixtures under `testFiles/` for end-to-end rule checks.
- Do not commit `.DS_Store`, secrets, or generated reports.

## Code style

- Go: standard formatting (`gofmt`), table-driven tests where practical.
- CLI errors should use exit code 2; threshold findings use exit code 1.
- Keep suggestions actionable and specific to the finding.

## License

By contributing, you agree your contributions are licensed under the MIT License (see `LICENSE`).
