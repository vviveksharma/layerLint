package rules

import (
	"testing"

	"github.com/vviveksharma/layerLint/internal/models"
)

func TestMissingHealthcheck(t *testing.T) {
	rule := MissingHealthcheck{}

	tests := []struct {
		name         string
		instructions []models.Instruction
		wantCount    int
	}{
		{
			name: "entrypoint without healthcheck flagged",
			instructions: []models.Instruction{
				{Command: "FROM", Args: "FROM node:18", Line: 1},
				{Command: "CMD", Args: "CMD [\"node\", \"app.js\"]", Line: 10},
			},
			wantCount: 1,
		},
		{
			name: "entrypoint with healthcheck is clean",
			instructions: []models.Instruction{
				{Command: "FROM", Args: "FROM node:18", Line: 1},
				{Command: "HEALTHCHECK", Args: "HEALTHCHECK --interval=30s CMD curl -f http://localhost:3000/health || exit 1", Line: 8},
				{Command: "CMD", Args: "CMD [\"node\", \"app.js\"]", Line: 10},
			},
			wantCount: 0,
		},
		{
			name: "no entrypoint is clean",
			instructions: []models.Instruction{
				{Command: "FROM", Args: "FROM node:18", Line: 1},
				{Command: "COPY", Args: "COPY . .", Line: 2},
			},
			wantCount: 0,
		},
		{
			name: "multi-stage: final stage without healthcheck flagged",
			instructions: []models.Instruction{
				{Command: "FROM", Args: "FROM golang:1.22 AS build", Line: 1},
				{Command: "RUN", Args: "RUN go build -o app", Line: 5},
				{Command: "FROM", Args: "FROM alpine:3.21", Line: 10},
				{Command: "COPY", Args: "COPY --from=build /app /app", Line: 12},
				{Command: "CMD", Args: "CMD [\"/app\"]", Line: 15},
			},
			wantCount: 1,
		},
		{
			name: "multi-stage: final stage with healthcheck is clean",
			instructions: []models.Instruction{
				{Command: "FROM", Args: "FROM golang:1.22 AS build", Line: 1},
				{Command: "RUN", Args: "RUN go build -o app", Line: 5},
				{Command: "FROM", Args: "FROM alpine:3.21", Line: 10},
				{Command: "COPY", Args: "COPY --from=build /app /app", Line: 12},
				{Command: "HEALTHCHECK", Args: "HEALTHCHECK CMD wget -qO- http://localhost:8080/health || exit 1", Line: 14},
				{Command: "CMD", Args: "CMD [\"/app\"]", Line: 15},
			},
			wantCount: 0,
		},
		{
			name: "ENTRYPOINT variant also flagged",
			instructions: []models.Instruction{
				{Command: "FROM", Args: "FROM python:3.12", Line: 1},
				{Command: "ENTRYPOINT", Args: "ENTRYPOINT [\"python\", \"app.py\"]", Line: 20},
			},
			wantCount: 1,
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
