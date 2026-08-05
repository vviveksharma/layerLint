package rules

import (
	"testing"

	"github.com/vviveksharma/layerLint/internal/models"
)

func TestBuildWithoutCacheMount(t *testing.T) {
	rule := BuildWithoutCacheMount{}

	tests := []struct {
		name         string
		instructions []models.Instruction
		wantCount    int
	}{
		{
			name: "go build without cache mount",
			instructions: []models.Instruction{
				{Command: "RUN", Args: "RUN go build -o app", Line: 1},
			},
			wantCount: 1,
		},
		{
			name: "go build with cache mount is clean",
			instructions: []models.Instruction{
				{Command: "RUN", Args: "RUN --mount=type=cache,target=/go/pkg/mod go build -o app", Line: 1},
			},
			wantCount: 0,
		},
		{
			name: "npm ci without cache mount",
			instructions: []models.Instruction{
				{Command: "RUN", Args: "RUN npm ci", Line: 1},
			},
			wantCount: 1,
		},
		{
			name: "non-cacheable command is clean",
			instructions: []models.Instruction{
				{Command: "RUN", Args: "RUN echo hello", Line: 1},
			},
			wantCount: 0,
		},
		{
			name: "cargo build without cache",
			instructions: []models.Instruction{
				{Command: "RUN", Args: "RUN cargo build --release", Line: 1},
			},
			wantCount: 1,
		},
		{
			name: "non-RUN instruction ignored",
			instructions: []models.Instruction{
				{Command: "COPY", Args: "COPY . .", Line: 1},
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
		})
	}
}
