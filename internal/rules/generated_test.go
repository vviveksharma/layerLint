package rules_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/vviveksharma/layerLint/internal/dockerfile"
	"github.com/vviveksharma/layerLint/internal/rules"
	"github.com/vviveksharma/layerLint/internal/scanner"
)

const repoRoot = "../.."

func TestGeneratedRulesJSONIsCurrent(t *testing.T) {
	want, err := rules.RenderJSON()
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(repoRoot, "frontend", "src", "data", "rules.generated.json")
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v (run `make gen-rules`)", path, err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("%s is stale; run `make gen-rules`", path)
	}
}

func TestGeneratedRulesMarkdownIsCurrent(t *testing.T) {
	path := filepath.Join(repoRoot, "docs", "rules.md")
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v (run `make gen-rules`)", path, err)
	}
	if string(got) != rules.RenderMarkdown() {
		t.Fatalf("%s is stale; run `make gen-rules`", path)
	}
}

func TestMetaMatchesRuleImplementation(t *testing.T) {
	metas := rules.AllMeta()
	byID := map[string]rules.Meta{}
	slugs := map[string]struct{}{}
	for _, m := range metas {
		if !strings.HasPrefix(m.ID, "dockerfile/") {
			t.Fatalf("rule ID %q must use the dockerfile/ prefix", m.ID)
		}
		if m.Slug != strings.TrimPrefix(m.ID, "dockerfile/") {
			t.Fatalf("rule %q has slug %q", m.ID, m.Slug)
		}
		if _, ok := slugs[m.Slug]; ok {
			t.Fatalf("duplicate slug %q", m.Slug)
		}
		slugs[m.Slug] = struct{}{}
		if m.Title == "" || m.Description == "" || m.Why == "" || m.Impact == "" || m.Fix == "" || m.Category == "" {
			t.Fatalf("rule %q has incomplete metadata", m.ID)
		}
		if len(m.SeveritiesEmitted) == 0 {
			t.Fatalf("rule %q declares no severities", m.ID)
		}
		declared := map[string]bool{}
		for _, s := range m.SeveritiesEmitted {
			if _, ok := rules.SeverityAliases[s]; !ok {
				t.Fatalf("rule %q declares unknown severity %q", m.ID, s)
			}
			declared[s] = true
		}
		if !declared[m.DefaultSeverity] {
			t.Fatalf("rule %q default severity %q is not in severities_emitted", m.ID, m.DefaultSeverity)
		}
		byID[m.ID] = m

		fixture := filepath.Join(repoRoot, "testFiles", m.Slug+"-failure")
		if _, err := os.Stat(fixture); err != nil {
			t.Fatalf("rule %q is missing fixture %s", m.ID, fixture)
		}
	}

	implemented := map[string]struct{}{}
	for _, rule := range scanner.DefaultRules() {
		meta, ok := byID[rule.ID()]
		if !ok {
			t.Fatalf("rule %q has no metadata entry", rule.ID())
		}
		implemented[rule.ID()] = struct{}{}

		fixture := filepath.Join(repoRoot, "testFiles", meta.Slug+"-failure")
		instructions, err := dockerfile.Parse(fixture)
		if err != nil {
			t.Fatalf("parse fixture for %q: %v", rule.ID(), err)
		}
		findings := rule.Check(fixture, instructions)
		if len(findings) == 0 {
			t.Fatalf("rule %q produced no findings on its failure fixture", rule.ID())
		}
		declared := map[string]bool{}
		for _, s := range meta.SeveritiesEmitted {
			declared[s] = true
		}
		for _, f := range findings {
			if !declared[f.Severity] {
				t.Fatalf("rule %q emitted undeclared severity %q", rule.ID(), f.Severity)
			}
		}
	}
	for id := range byID {
		if _, ok := implemented[id]; !ok {
			t.Fatalf("metadata entry %q has no registered rule implementation", id)
		}
	}
}

// TestAllFixturesEmitDeclaredSeverities scans every test fixture with every
// rule. A rule that emits a severity not declared in meta.go fails here even if
// its own failure fixture does not trigger that branch.
func TestAllFixturesEmitDeclaredSeverities(t *testing.T) {
	fixtures, err := filepath.Glob(filepath.Join(repoRoot, "testFiles", "*"))
	if err != nil || len(fixtures) == 0 {
		t.Fatalf("no fixtures found: %v", err)
	}

	metas := map[string]rules.Meta{}
	for _, m := range rules.AllMeta() {
		metas[m.ID] = m
	}

	for _, fixture := range fixtures {
		instructions, err := dockerfile.Parse(fixture)
		if err != nil {
			t.Fatalf("parse fixture %s: %v", fixture, err)
		}
		for _, rule := range scanner.DefaultRules() {
			meta, ok := metas[rule.ID()]
			if !ok {
				t.Fatalf("rule %q has no metadata entry", rule.ID())
			}
			declared := map[string]bool{}
			for _, s := range meta.SeveritiesEmitted {
				declared[s] = true
			}
			for _, finding := range rule.Check(fixture, instructions) {
				if !declared[finding.Severity] {
					t.Fatalf("rule %q emitted severity %q on %s, not declared in meta.go (%v)",
						rule.ID(), finding.Severity, filepath.Base(fixture), meta.SeveritiesEmitted)
				}
			}
		}
	}
}
