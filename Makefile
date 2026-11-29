.PHONY: generate-build gen-rules check-rules test

generate-build:
	go build -o layerlint ./cmd/layerlint

# Regenerate every artifact derived from internal/rules/meta.go.
gen-rules:
	go run ./cmd/layerlint rules list --format json > frontend/src/data/rules.generated.json
	go run ./cmd/layerlint rules docs > docs/rules.md

# Fail if generated files are stale or rule metadata and implementations drift.
check-rules:
	go test ./internal/rules/ -run 'TestGeneratedRules|TestMetaMatchesRuleImplementation|TestAllFixturesEmitDeclaredSeverities'

test:
	go test ./...
