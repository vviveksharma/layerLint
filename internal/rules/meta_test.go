package rules

import "testing"

func TestAllMetaCoversDefaultRules(t *testing.T) {
	metas := AllMeta()
	if len(metas) < 10 {
		t.Fatalf("expected at least 10 rules, got %d", len(metas))
	}
	seen := map[string]struct{}{}
	for _, m := range metas {
		if m.ID == "" || m.DefaultSeverity == "" || m.Title == "" {
			t.Fatalf("incomplete meta: %+v", m)
		}
		if _, ok := seen[m.ID]; ok {
			t.Fatalf("duplicate id %s", m.ID)
		}
		seen[m.ID] = struct{}{}
	}
}

func TestLookupMeta(t *testing.T) {
	m, ok := LookupMeta("broad-copy-before-deps")
	if !ok || m.ID != "dockerfile/broad-copy-before-deps" {
		t.Fatalf("got %+v ok=%v", m, ok)
	}
	_, ok = LookupMeta("does-not-exist")
	if ok {
		t.Fatal("expected miss")
	}
}
