package cmd

import (
	"errors"
	"testing"

	"github.com/vviveksharma/layerLint/internal/models"
)

func TestShouldFailThresholds(t *testing.T) {
	findings := []models.Finding{
		{Severity: "low"},
		{Severity: "high"},
	}
	if !shouldFail(findings, "high") {
		t.Fatal("expected fail on high")
	}
	if shouldFail([]models.Finding{{Severity: "low"}}, "medium") {
		t.Fatal("low should not fail medium threshold")
	}
	if shouldFail(nil, "low") {
		t.Fatal("no findings should not fail")
	}
}

func TestCliErrorCodes(t *testing.T) {
	var err error = exitFindings("boom")
	var ee *CliError
	if !errors.As(err, &ee) || ee.Code != ExitFindings {
		t.Fatalf("got %#v", err)
	}
	err = exitErr("parse failed")
	if !errors.As(err, &ee) || ee.Code != ExitCodeErr {
		t.Fatalf("got %#v", err)
	}
}
