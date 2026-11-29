package cmd

import (
	"errors"
	"testing"
)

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
