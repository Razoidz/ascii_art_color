package main

import (
	"os/exec"
	"strings"
	"testing"
)

// Helper to run the program as a CLI and capture stdout
func run(args ...string) (string, error) {
	cmd := exec.Command("go", append([]string{"run", "."}, args...)...)
	out, err := cmd.CombinedOutput()
	return string(out), err
}

// Check if ANSI color exists in output
func containsColor(output, colorCode string) bool {
	return strings.Contains(output, colorCode)
}

func TestAuditRequirements(t *testing.T) {
	tests := []struct {
		name     string
		text     string
		sub      string
		color    string // color flag to pass
		contains string // ANSI code to look for
	}{
		{
			name:     "Basic: Red Banana",
			text:     "banana",
			sub:      "",
			color:    "red",
			contains: "\033[31m",
		},
		{
			name:     "Basic: Red Hello World",
			text:     "hello world",
			sub:      "",
			color:    "red",
			contains: "\033[31m",
		},
		{
			name:     "Special: Green Equations",
			text:     "1 + 1 = 2",
			sub:      "",
			color:    "green",
			contains: "\033[32m",
		},
		{
			name:     "Special: Yellow Symbols",
			text:     "(%&) ??",
			sub:      "",
			color:    "yellow",
			contains: "\033[33m",
		},
		{
			name:     "Substring: Orange GuYs",
			text:     "HeY GuYs",
			sub:      "GuYs",
			color:    "orange",
			contains: "\033[38;5;208m",
		},
		{
			name:     "Single Letter: Blue B in RGB()",
			text:     "RGB()",
			sub:      "B",
			color:    "blue",
			contains: "\033[34m",
		},
		{
			name:     "Multi-Line Input",
			text:     "hello\nworld",
			sub:      "l",
			color:    "red",
			contains: "\033[31m",
		},
		{
			name:	"Multi color: Two Notations",
			text:	"Mu in Multi",
			sub:	"Mu",
			color:	"red",
			contains: "\033[31m",
		},

	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var args []string
			if tt.sub == "" {
				// Call CLI without substring argument
				args = []string{"--color=" + tt.color, tt.text}
			} else {
				// Call CLI with substring
				args = []string{"--color=" + tt.color, tt.sub, tt.text}
			}

			output, err := run(args...)
			t.Logf("output: \n%s",output)
			if err != nil {
				t.Fatalf("Program failed: %v\nOutput:\n%s", err, output)
			}

			if !containsColor(output, tt.contains) {
				t.Errorf("Expected color code %q not found in output:\n%s", tt.contains, output)
			}
		})
	}
}

func TestInvalidColor(t *testing.T) {
	output, _ := run("--color=invalid", "hello")
	if !strings.Contains(output, "Error") {
		t.Errorf("Expected error message for invalid color, got:\n%s", output)
	}
}

func TestMissingArgs(t *testing.T) {
	output, _ := run()
	if !strings.Contains(output, "Error") {
		t.Errorf("Expected error message for missing arguments, got:\n%s", output)
	}
}