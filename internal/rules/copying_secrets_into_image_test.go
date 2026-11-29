package rules

import (
	"testing"

	"github.com/vviveksharma/layerLint/internal/models"
)

func TestCopyingSecretsIntoImage(t *testing.T) {
	rule := CopyingSecretsintoImage{}

	tests := []struct {
		name         string
		instructions []models.Instruction
		wantCount    int
	}{
		{
			name: "copy env file flagged",
			instructions: []models.Instruction{
				{Command: "COPY", Args: "COPY .env ./", Line: 1},
			},
			wantCount: 1,
		},
		{
			name: "copy id_rsa flagged",
			instructions: []models.Instruction{
				{Command: "COPY", Args: "COPY id_rsa /root/.ssh/", Line: 1},
			},
			wantCount: 1,
		},
		{
			name: "copy pem file flagged",
			instructions: []models.Instruction{
				{Command: "COPY", Args: "COPY server.pem /etc/ssl/", Line: 1},
			},
			wantCount: 1,
		},
		{
			name: "copy key file flagged",
			instructions: []models.Instruction{
				{Command: "COPY", Args: "COPY server.key /etc/ssl/", Line: 1},
			},
			wantCount: 1,
		},
		{
			name: "inter-stage copy is safe",
			instructions: []models.Instruction{
				{Command: "COPY", Args: "COPY --from=builder /app/binary /app/", Line: 1},
			},
			wantCount: 0,
		},
		{
			name: "normal file is clean",
			instructions: []models.Instruction{
				{Command: "COPY", Args: "COPY package.json ./", Line: 1},
			},
			wantCount: 0,
		},
		{
			name: "environment txt not false positive",
			instructions: []models.Instruction{
				{Command: "COPY", Args: "COPY environment.txt ./", Line: 1},
			},
			wantCount: 0,
		},
		{
			name: "rule ID has dockerfile prefix",
			instructions: []models.Instruction{
				{Command: "COPY", Args: "COPY .env ./", Line: 1},
			},
			wantCount: 1,
		},
		{
			name: "ADD with secret also flagged",
			instructions: []models.Instruction{
				{Command: "ADD", Args: "ADD .npmrc ./", Line: 1},
			},
			wantCount: 1,
		},
		{
			name: "RUN instruction ignored",
			instructions: []models.Instruction{
				{Command: "RUN", Args: "RUN echo .env", Line: 1},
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

			for _, f := range findings {
				if f.RuleID != "dockerfile/copying-secrets-into-image" {
					t.Errorf("unexpected rule ID: %q", f.RuleID)
				}
			}
		})
	}
}
