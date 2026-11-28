package cmd

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/vviveksharma/layerLint/internal/report"
)

func TestScanDirectoryDiscoversDockerfiles(t *testing.T) {
	root := t.TempDir()
	mustWrite(t, filepath.Join(root, "Dockerfile"), "FROM alpine:3.20\nUSER nobody\nCMD [\"/bin/true\"]\n")
	mustWrite(t, filepath.Join(root, "svc", "app.dockerfile"), "FROM alpine:3.20\nUSER nobody\nCMD [\"/bin/true\"]\n")
	mustWrite(t, filepath.Join(root, "node_modules", "x", "Dockerfile"), "FROM alpine:latest\n")

	scanCmd.SetArgs([]string{root, "--format", "json", "--fail-on-severity", "high"})
	buf := new(bytes.Buffer)
	scanCmd.SetOut(buf)
	scanCmd.SetErr(buf)

	// Reset flag defaults between tests.
	outputFormat = "json"
	outputPath = ""
	failOnSeverity = "high"
	dockerfilePath = "Dockerfile"
	dockerfileSet = false

	err := scanCmd.RunE(scanCmd, []string{root})
	if err != nil {
		// May fail on findings depending on rules; still validate discovery via JSON if produced.
		t.Logf("scan returned: %v", err)
	}

	// Directly exercise collectTargets.
	targets, err := collectTargets([]string{root})
	if err != nil {
		t.Fatal(err)
	}
	if len(targets) != 2 {
		t.Fatalf("targets=%v want 2 (node_modules skipped)", targets)
	}
}

func TestScanJSONStableKeys(t *testing.T) {
	dir := t.TempDir()
	df := filepath.Join(dir, "Dockerfile")
	mustWrite(t, df, "FROM node:latest\nCOPY . .\nRUN npm ci\n")
	out := filepath.Join(dir, "out.json")

	outputFormat = "json"
	outputPath = out
	failOnSeverity = "high"
	dockerfilePath = df
	dockerfileSet = true

	_ = scanCmd.RunE(scanCmd, nil)

	data, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	var parsed report.JSONReport
	if err := json.Unmarshal(data, &parsed); err != nil {
		t.Fatal(err)
	}
	if parsed.SchemaVersion != report.SchemaVersion {
		t.Fatalf("schema_version=%q", parsed.SchemaVersion)
	}
	if parsed.Summary.BySeverity == nil {
		t.Fatal("missing by_severity")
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
