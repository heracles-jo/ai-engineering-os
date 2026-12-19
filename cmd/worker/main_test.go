package main

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
)

func TestRunIsDisabled(t *testing.T) {
	cmd := newRootCmd()
	cmd.SetArgs([]string{"run"})
	cmd.SetOut(io.Discard)
	cmd.SetErr(io.Discard)
	if err := cmd.Execute(); !errors.Is(err, errDisabled) {
		t.Fatalf("run error = %v, want errDisabled", err)
	}
}

func TestVersion(t *testing.T) {
	var out bytes.Buffer
	cmd := newRootCmd()
	cmd.SetArgs([]string{"version"})
	cmd.SetOut(&out)
	if err := cmd.Execute(); err != nil {
		t.Fatalf("version: %v", err)
	}
	if !strings.HasPrefix(out.String(), binary+" ") {
		t.Fatalf("output = %q, want prefix %q", out.String(), binary)
	}
}
