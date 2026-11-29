package rules

import (
	"testing"

	"github.com/vviveksharma/layerLint/internal/models"
)

func TestAptUpdateWithoutInstall(t *testing.T) {
	rule := AptUpdateWithoutInstall{}

	tests := []struct {
		name         string
		instructions []models.Instruction
		wantCount    int
		checkTitles  []string
	}{
		{
			name: "update alone produces two findings",
			instructions: []models.Instruction{
				{Command: "RUN", Args: "RUN apt-get update", Line: 1},
			},
			wantCount:   2,
			checkTitles: []string{"apt-get update without install in same layer", "apt-get update without list cleanup"},
		},
		{
			name: "update with install but no cleanup",
			instructions: []models.Instruction{
				{Command: "RUN", Args: "RUN apt-get update && apt-get install -y curl", Line: 1},
			},
			wantCount:   2,
			checkTitles: []string{"apt-get update without list cleanup", "apt-get install without --no-install-recommends"},
		},
		{
			name: "update with install and cleanup but no --no-install-recommends",
			instructions: []models.Instruction{
				{Command: "RUN", Args: "RUN apt-get update && apt-get install -y curl && rm -rf /var/lib/apt/lists/*", Line: 1},
			},
			wantCount:   1,
			checkTitles: []string{"apt-get install without --no-install-recommends"},
		},
		{
			name: "update with install cleanup and --no-install-recommends is clean",
			instructions: []models.Instruction{
				{Command: "RUN", Args: "RUN apt-get update && apt-get install -y --no-install-recommends curl && rm -rf /var/lib/apt/lists/*", Line: 1},
			},
			wantCount: 0,
		},
		{
			name: "non-RUN instruction ignored",
			instructions: []models.Instruction{
				{Command: "COPY", Args: "COPY . .", Line: 1},
			},
			wantCount: 0,
		},
		{
			name: "RUN without apt-get ignored",
			instructions: []models.Instruction{
				{Command: "RUN", Args: "RUN echo hello", Line: 1},
			},
			wantCount: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			findings := rule.Check("Dockerfile", tt.instructions)
			if len(findings) != tt.wantCount {
				t.Errorf("got %d findings, want %d. Findings: %+v", len(findings), tt.wantCount, findings)
			}
			for i, title := range tt.checkTitles {
				if i < len(findings) && findings[i].Title != title {
					t.Errorf("finding[%d].Title = %q, want %q", i, findings[i].Title, title)
				}
			}

			for i, f := range findings {
				if f.Title == "" {
					t.Errorf("finding[%d] has empty Title", i)
				}
			}
		})
	}
}
