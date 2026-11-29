package rules

import (
	"testing"

	"github.com/vviveksharma/layerLint/internal/models"
)

func TestMultipleBroadCopies(t *testing.T) {
	rule := MultipleBroadCopies{}

	tests := []struct {
		name         string
		instructions []models.Instruction
		wantCount    int
	}{
		{
			name: "two broad copies in same stage",
			instructions: []models.Instruction{
				{Command: "FROM", Args: "FROM node:18", Line: 1},
				{Command: "COPY", Args: "COPY . .", Line: 2},
				{Command: "RUN", Args: "RUN npm install", Line: 3},
				{Command: "COPY", Args: "COPY . .", Line: 4},
			},
			wantCount: 1,
		},
		{
			name: "single broad copy is clean",
			instructions: []models.Instruction{
				{Command: "FROM", Args: "FROM node:18", Line: 1},
				{Command: "COPY", Args: "COPY . .", Line: 2},
			},
			wantCount: 0,
		},
		{
			name: "one per stage in multi-stage is clean",
			instructions: []models.Instruction{
				{Command: "FROM", Args: "FROM node:18 AS builder", Line: 1},
				{Command: "COPY", Args: "COPY . .", Line: 2},
				{Command: "FROM", Args: "FROM node:18-slim", Line: 5},
				{Command: "COPY", Args: "COPY . .", Line: 6},
			},
			wantCount: 0,
		},
		{
			name: "three broad copies in same stage",
			instructions: []models.Instruction{
				{Command: "FROM", Args: "FROM node:18", Line: 1},
				{Command: "COPY", Args: "COPY . .", Line: 2},
				{Command: "COPY", Args: "COPY . /", Line: 3},
				{Command: "ADD", Args: "ADD . .", Line: 4},
			},
			wantCount: 2,
		},
		{
			name: "specific copies are clean",
			instructions: []models.Instruction{
				{Command: "FROM", Args: "FROM node:18", Line: 1},
				{Command: "COPY", Args: "COPY package.json ./", Line: 2},
				{Command: "COPY", Args: "COPY src/ ./src/", Line: 3},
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
				if f.Message == "" || containsSubstr(f.Message, "{N}") {
					t.Errorf("finding has bad message: %q", f.Message)
				}
			}
		})
	}
}

func containsSubstr(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
