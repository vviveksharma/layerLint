package rules

import (
	"testing"

	"github.com/vviveksharma/layerLint/internal/models"
)

func TestRedundantDependencyInstall(t *testing.T) {
	rule := RedundantDependencyInstall{}

	tests := []struct {
		name         string
		instructions []models.Instruction
		wantCount    int
	}{
		{
			name: "duplicate npm install in same stage",
			instructions: []models.Instruction{
				{Command: "FROM", Args: "FROM node:18", Line: 1},
				{Command: "RUN", Args: "RUN npm install", Line: 2},
				{Command: "RUN", Args: "RUN npm install", Line: 5},
			},
			wantCount: 1,
		},
		{
			name: "single install is clean",
			instructions: []models.Instruction{
				{Command: "FROM", Args: "FROM node:18", Line: 1},
				{Command: "RUN", Args: "RUN npm install", Line: 2},
			},
			wantCount: 0,
		},
		{
			name: "different stages are independent",
			instructions: []models.Instruction{
				{Command: "FROM", Args: "FROM node:18 AS builder", Line: 1},
				{Command: "RUN", Args: "RUN npm install", Line: 2},
				{Command: "FROM", Args: "FROM node:18 AS test", Line: 5},
				{Command: "RUN", Args: "RUN npm install", Line: 6},
			},
			wantCount: 0,
		},
		{
			name: "different install commands are independent",
			instructions: []models.Instruction{
				{Command: "FROM", Args: "FROM node:18", Line: 1},
				{Command: "RUN", Args: "RUN npm install", Line: 2},
				{Command: "RUN", Args: "RUN pip install -r requirements.txt", Line: 3},
			},
			wantCount: 0,
		},
		{
			name: "triple install produces two findings",
			instructions: []models.Instruction{
				{Command: "FROM", Args: "FROM node:18", Line: 1},
				{Command: "RUN", Args: "RUN npm install", Line: 2},
				{Command: "RUN", Args: "RUN npm install", Line: 3},
				{Command: "RUN", Args: "RUN npm install", Line: 4},
			},
			wantCount: 2,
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
