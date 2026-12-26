package main

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

func TestRun(t *testing.T) {
	ok := func(tea.Model) error { return nil }
	for _, tt := range []struct {
		name   string
		args   []string
		start  func(tea.Model) error
		code   int
		output string
	}{
		{"form", nil, ok, 0, ""},
		{"target", []string{"-p", "22,80", "192.0.2.1", "192.0.2.2"}, ok, 0, ""},
		{"help", []string{"-h"}, nil, 0, "Usage: catnet-tui"},
		{"version", []string{"-version"}, nil, 0, "catnet-tui "},
		{"unknown flag", []string{"-x"}, nil, 2, "Usage: catnet-tui"},
		{"invalid target", []string{"nope"}, nil, 2, `catnet-tui: "nope"`},
		{"failure", nil, func(tea.Model) error { return errors.New("no terminal") }, 1, "no terminal"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var out bytes.Buffer
			if code := run(tt.args, &out, &out, tt.start); code != tt.code {
				t.Errorf("exit code %d, want %d", code, tt.code)
			}
			if !strings.Contains(out.String(), tt.output) {
				t.Errorf("output %q does not contain %q", out.String(), tt.output)
			}
		})
	}
}
