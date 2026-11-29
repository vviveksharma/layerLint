package rules

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
)

// RenderMarkdown renders the complete rule reference used by docs/rules.md.
// The output is deterministic so `make check-rules` can detect stale docs.
func RenderMarkdown() string {
	var b strings.Builder
	b.WriteString("# Rules\n\n")
	b.WriteString("What LayerLint checks for and why it matters. This file is generated from\n")
	b.WriteString("`internal/rules/meta.go`; run `make gen-rules` after changing rule metadata.\n\n")
	b.WriteString("Rule IDs use the form `dockerfile/<kebab-name>`. Per-rule pages live at\n")
	b.WriteString("`https://layerlint.in/rules/<kebab-name>`.\n")

	for _, m := range AllMeta() {
		fmt.Fprintf(&b, "\n## %s\n\n", m.Slug)
		fmt.Fprintf(&b, "**%s severity** · %s\n\n", titleCase(m.DefaultSeverity), m.Category)
		fmt.Fprintf(&b, "`%s`\n\n", m.ID)
		fmt.Fprintf(&b, "%s\n\n", m.Description)
		fmt.Fprintf(&b, "**Why it matters:** %s\n\n", m.Why)
		fmt.Fprintf(&b, "**Impact:** %s\n\n", m.Impact)
		if m.BadExample != "" {
			b.WriteString("Bad:\n```dockerfile\n")
			b.WriteString(m.BadExample)
			b.WriteString("\n```\n\n")
		}
		if m.GoodExample != "" {
			b.WriteString("Good:\n```dockerfile\n")
			b.WriteString(m.GoodExample)
			b.WriteString("\n```\n\n")
		}
		fmt.Fprintf(&b, "**Fix:** %s\n", m.Fix)
	}
	return b.String()
}

// RenderJSON returns the canonical generated JSON consumed by the website.
func RenderJSON() ([]byte, error) {
	data, err := json.MarshalIndent(AllMeta(), "", "  ")
	if err != nil {
		return nil, err
	}
	data = append(data, '\n')
	return data, nil
}

// RenderText returns the human-readable `rules list` output.
func RenderText() string {
	var b bytes.Buffer
	for _, m := range AllMeta() {
		fmt.Fprintf(&b, "%-40s %-8s %s\n", m.ID, m.DefaultSeverity, m.Title)
	}
	return b.String()
}

func titleCase(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}
