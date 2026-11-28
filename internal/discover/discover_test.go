package discover

import (
	"os"
	"path/filepath"
	"testing"
)

func TestIsDockerfileName(t *testing.T) {
	cases := map[string]bool{
		"Dockerfile":         true,
		"Dockerfile.prod":    true,
		"app.dockerfile":     true,
		"App.Dockerfile":     true,
		"docker-compose.yml": false,
		"Dockerfilebak":      false,
	}
	for name, want := range cases {
		if got := IsDockerfileName(name); got != want {
			t.Errorf("IsDockerfileName(%q)=%v want %v", name, got, want)
		}
	}
}

func TestFindInDirSkipsAndRecurses(t *testing.T) {
	root := t.TempDir()
	mustWrite(t, filepath.Join(root, "Dockerfile"), "FROM scratch\n")
	mustWrite(t, filepath.Join(root, "services", "api", "Dockerfile.prod"), "FROM scratch\n")
	mustWrite(t, filepath.Join(root, "services", "api", "api.dockerfile"), "FROM scratch\n")
	mustWrite(t, filepath.Join(root, "node_modules", "pkg", "Dockerfile"), "FROM scratch\n")
	mustWrite(t, filepath.Join(root, ".git", "Dockerfile"), "FROM scratch\n")
	mustWrite(t, filepath.Join(root, "vendor", "lib", "Dockerfile"), "FROM scratch\n")

	found, err := FindInDir(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(found) != 3 {
		t.Fatalf("found %d files, want 3: %v", len(found), found)
	}
}

func TestResolveTargetsFileAndDir(t *testing.T) {
	root := t.TempDir()
	file := filepath.Join(root, "Dockerfile")
	mustWrite(t, file, "FROM scratch\n")
	mustWrite(t, filepath.Join(root, "nested", "Dockerfile"), "FROM scratch\n")

	got, err := ResolveTargets([]string{file, filepath.Join(root, "nested")})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("got %v", got)
	}
}

func mustWrite(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}
