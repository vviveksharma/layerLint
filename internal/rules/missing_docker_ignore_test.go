package rules

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/vviveksharma/layerLint/internal/models"
)

func TestMissingDockerIgnore(t *testing.T) {
	rule := MissingDockerIgnore{}

	t.Run("missing dockerignore produces finding", func(t *testing.T) {

		tmpDir := t.TempDir()
		dockerfilePath := filepath.Join(tmpDir, "Dockerfile")
		os.WriteFile(dockerfilePath, []byte("FROM node:18\n"), 0644)

		findings := rule.Check(dockerfilePath, []models.Instruction{
			{Command: "FROM", Args: "FROM node:18", Line: 1},
		})
		if len(findings) != 1 {
			t.Errorf("got %d findings, want 1", len(findings))
		}
	})

	t.Run("existing dockerignore is clean", func(t *testing.T) {
		tmpDir := t.TempDir()
		dockerfilePath := filepath.Join(tmpDir, "Dockerfile")
		os.WriteFile(dockerfilePath, []byte("FROM node:18\n"), 0644)
		os.WriteFile(filepath.Join(tmpDir, ".dockerignore"), []byte("node_modules\n"), 0644)

		findings := rule.Check(dockerfilePath, []models.Instruction{
			{Command: "FROM", Args: "FROM node:18", Line: 1},
		})
		if len(findings) != 0 {
			t.Errorf("got %d findings, want 0", len(findings))
		}
	})
}
