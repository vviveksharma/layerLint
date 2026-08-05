package rules

import (
	"testing"

	"github.com/vviveksharma/layerLint/internal/models"
)

func TestBroadCopyBeforeDeps(t *testing.T) {
	rule := BroadCopyBeforeDepsRule{}

	tests := []struct {
		name         string
		instructions []models.Instruction
		wantCount    int
	}{
		{
			name: "broad copy then dep install",
			instructions: []models.Instruction{
				{Command: "FROM", Args: "FROM node:18", Line: 1},
				{Command: "COPY", Args: "COPY . .", Line: 2},
				{Command: "RUN", Args: "RUN npm install", Line: 3},
			},
			wantCount: 1,
		},
		{
			name: "proper ordering is clean",
			instructions: []models.Instruction{
				{Command: "FROM", Args: "FROM node:18", Line: 1},
				{Command: "COPY", Args: "COPY package.json ./", Line: 2},
				{Command: "RUN", Args: "RUN npm install", Line: 3},
				{Command: "COPY", Args: "COPY . .", Line: 4},
			},
			wantCount: 0,
		},
		{
			name: "multi-stage resets state",
			instructions: []models.Instruction{
				{Command: "FROM", Args: "FROM node:18 AS builder", Line: 1},
				{Command: "COPY", Args: "COPY . .", Line: 2},
				{Command: "FROM", Args: "FROM node:18-slim", Line: 5},
				{Command: "COPY", Args: "COPY package.json ./", Line: 6},
				{Command: "RUN", Args: "RUN npm ci", Line: 7},
			},
			wantCount: 0,
		},
		{
			name: "ADD broad copy also detected",
			instructions: []models.Instruction{
				{Command: "FROM", Args: "FROM golang:1.22", Line: 1},
				{Command: "ADD", Args: "ADD . .", Line: 2},
				{Command: "RUN", Args: "RUN go mod download", Line: 3},
			},
			wantCount: 1,
		},
		{
			name: "no dep install is clean",
			instructions: []models.Instruction{
				{Command: "FROM", Args: "FROM node:18", Line: 1},
				{Command: "COPY", Args: "COPY . .", Line: 2},
				{Command: "RUN", Args: "RUN echo hello", Line: 3},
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
