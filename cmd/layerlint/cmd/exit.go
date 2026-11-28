package cmd

import "fmt"

const (
	ExitOK       = 0
	ExitFindings = 1
	ExitCodeErr  = 2
)

// CliError carries a process exit code through cobra's error path.
type CliError struct {
	Code    int
	Message string
}

func (e *CliError) Error() string {
	if e.Message == "" {
		return fmt.Sprintf("exit %d", e.Code)
	}
	return e.Message
}

func exitFindings(msg string) error {
	return &CliError{Code: ExitFindings, Message: msg}
}

func exitErr(msg string) error {
	return &CliError{Code: ExitCodeErr, Message: msg}
}
