package rules

import (
	"testing"

	"github.com/vviveksharma/layerLint/internal/models"
)

func TestUnpinnedBaseImageTag(t *testing.T) {
	rule := UnpinnedBaseImageTag{}

	tests := []struct {
		name         string
		instructions []models.Instruction
		wantCount    int
	}{
		{
			name: "no tag means unpinned",
			instructions: []models.Instruction{
				{Command: "FROM", Args: "FROM node", Line: 1},
			},
			wantCount: 1,
		},
		{
			name: "explicit latest is unpinned",
			instructions: []models.Instruction{
				{Command: "FROM", Args: "FROM node:latest", Line: 1},
			},
			wantCount: 1,
		},
		{
			name: "specific tag is pinned",
			instructions: []models.Instruction{
				{Command: "FROM", Args: "FROM node:18.20.0", Line: 1},
			},
			wantCount: 0,
		},
		{
			name: "scratch is exempt",
			instructions: []models.Instruction{
				{Command: "FROM", Args: "FROM scratch", Line: 1},
			},
			wantCount: 0,
		},
		{
			name: "scratch with AS alias is exempt",
			instructions: []models.Instruction{
				{Command: "FROM", Args: "FROM scratch AS final", Line: 1},
			},
			wantCount: 0,
		},
		{
			name: "digest pinned is exempt",
			instructions: []models.Instruction{
				{Command: "FROM", Args: "FROM node@sha256:abc123def456", Line: 1},
			},
			wantCount: 0,
		},
		{
			name: "variable image is exempt",
			instructions: []models.Instruction{
				{Command: "FROM", Args: "FROM ${BASE_IMAGE}", Line: 1},
			},
			wantCount: 0,
		},
		{
			name: "platform flag with unpinned",
			instructions: []models.Instruction{
				{Command: "FROM", Args: "FROM --platform=$BUILDPLATFORM golang", Line: 1},
			},
			wantCount: 1,
		},
		{
			name: "platform flag with pinned",
			instructions: []models.Instruction{
				{Command: "FROM", Args: "FROM --platform=$BUILDPLATFORM golang:1.22", Line: 1},
			},
			wantCount: 0,
		},
		{
			name: "dumbproxy multi-stage",
			instructions: []models.Instruction{
				{Command: "FROM", Args: "FROM --platform=$BUILDPLATFORM golang AS build", Line: 1},
				{Command: "RUN", Args: "RUN go build -a", Line: 5},
				{Command: "FROM", Args: "FROM scratch AS scratch", Line: 9},
				{Command: "COPY", Args: "COPY --from=build /go/src/app /", Line: 10},
			},
			wantCount: 1,
		},
		{
			name: "dumbproxy full with alpine",
			instructions: []models.Instruction{
				{Command: "FROM", Args: "FROM --platform=$BUILDPLATFORM golang AS build", Line: 1},
				{Command: "RUN", Args: "RUN go build -a", Line: 5},
				{Command: "FROM", Args: "FROM scratch AS scratch", Line: 9},
				{Command: "COPY", Args: "COPY --from=build /go/src/app /", Line: 10},
				{Command: "FROM", Args: "FROM alpine AS alpine", Line: 16},
				{Command: "COPY", Args: "COPY --from=build /go/src/app /", Line: 17},
			},
			wantCount: 2,
		},
		{
			name: "alpine with specific tag is pinned",
			instructions: []models.Instruction{
				{Command: "FROM", Args: "FROM alpine:3.21", Line: 1},
			},
			wantCount: 0,
		},
		{
			name: "registry with path and no tag",
			instructions: []models.Instruction{
				{Command: "FROM", Args: "FROM registry.example.com/myapp/image", Line: 1},
			},
			wantCount: 1,
		},
		{
			name: "registry with path and tag",
			instructions: []models.Instruction{
				{Command: "FROM", Args: "FROM registry.example.com/myapp/image:1.0", Line: 1},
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

func TestExtractImageName(t *testing.T) {
	tests := []struct {
		name string
		args string
		want string
	}{
		{"simple image", "FROM node", "node"},
		{"image with tag", "FROM node:18", "node:18"},
		{"image with AS", "FROM node:18 AS builder", "node:18"},
		{"platform flag equals", "FROM --platform=$BUILDPLATFORM golang", "golang"},
		{"platform flag space", "FROM --platform linux/amd64 golang:1.22", "golang:1.22"},
		{"scratch", "FROM scratch", "scratch"},
		{"digest", "FROM node@sha256:abc123", "node@sha256:abc123"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := extractImageName(tt.args); got != tt.want {
				t.Errorf("extractImageName(%q) = %q, want %q", tt.args, got, tt.want)
			}
		})
	}
}
