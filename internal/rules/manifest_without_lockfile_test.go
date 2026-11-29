package rules

import (
	"testing"

	"github.com/vviveksharma/layerLint/internal/models"
)

func TestManifestWithoutLockfile(t *testing.T) {
	rule := ManifestWithoutLockfile{}

	tests := []struct {
		name         string
		instructions []models.Instruction
		wantCount    int
	}{
		{
			name: "npm ci without lock file",
			instructions: []models.Instruction{
				{Command: "FROM", Args: "FROM node:18", Line: 1},
				{Command: "COPY", Args: "COPY package.json ./", Line: 2},
				{Command: "RUN", Args: "RUN npm ci", Line: 3},
			},
			wantCount: 1,
		},
		{
			name: "npm ci with lock file is clean",
			instructions: []models.Instruction{
				{Command: "FROM", Args: "FROM node:18", Line: 1},
				{Command: "COPY", Args: "COPY package.json package-lock.json ./", Line: 2},
				{Command: "RUN", Args: "RUN npm ci", Line: 3},
			},
			wantCount: 0,
		},
		{
			name: "go mod download without go.sum",
			instructions: []models.Instruction{
				{Command: "FROM", Args: "FROM golang:1.22", Line: 1},
				{Command: "COPY", Args: "COPY go.mod ./", Line: 2},
				{Command: "RUN", Args: "RUN go mod download", Line: 3},
			},
			wantCount: 1,
		},
		{
			name: "go mod download with go.sum is clean",
			instructions: []models.Instruction{
				{Command: "FROM", Args: "FROM golang:1.22", Line: 1},
				{Command: "COPY", Args: "COPY go.mod go.sum ./", Line: 2},
				{Command: "RUN", Args: "RUN go mod download", Line: 3},
			},
			wantCount: 0,
		},
		{
			name: "multi-stage resets copied files",
			instructions: []models.Instruction{
				{Command: "FROM", Args: "FROM node:18 AS builder", Line: 1},
				{Command: "COPY", Args: "COPY package.json package-lock.json ./", Line: 2},
				{Command: "RUN", Args: "RUN npm ci", Line: 3},
				{Command: "FROM", Args: "FROM node:18-slim", Line: 5},
				{Command: "COPY", Args: "COPY package.json ./", Line: 6},
				{Command: "RUN", Args: "RUN npm ci", Line: 7},
			},
			wantCount: 1,
		},
		{
			name: "copy with chown flag still detects file",
			instructions: []models.Instruction{
				{Command: "FROM", Args: "FROM node:18", Line: 1},
				{Command: "COPY", Args: "COPY --chown=node package.json package-lock.json ./", Line: 2},
				{Command: "RUN", Args: "RUN npm ci", Line: 3},
			},
			wantCount: 0,
		},
		{
			name: "yarn install without yarn.lock",
			instructions: []models.Instruction{
				{Command: "FROM", Args: "FROM node:18", Line: 1},
				{Command: "COPY", Args: "COPY package.json ./", Line: 2},
				{Command: "RUN", Args: "RUN yarn install", Line: 3},
			},
			wantCount: 1,
		},
		{
			name: "pnpm install without pnpm-lock.yaml",
			instructions: []models.Instruction{
				{Command: "FROM", Args: "FROM node:18", Line: 1},
				{Command: "COPY", Args: "COPY package.json ./", Line: 2},
				{Command: "RUN", Args: "RUN pnpm install", Line: 3},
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
