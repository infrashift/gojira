package main

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

func TestRunVersion(t *testing.T) {
	var out bytes.Buffer
	var errOut bytes.Buffer
	code := run(context.Background(), []string{"--version"}, &bytes.Buffer{}, &out, &errOut)
	if code != 0 {
		t.Fatalf("run returned %d, stderr=%q", code, errOut.String())
	}
	if !strings.Contains(out.String(), "mcp-jira") {
		t.Fatalf("stdout = %q, want mcp-jira", out.String())
	}
}

func TestRunNilWriters(t *testing.T) {
	if code := run(context.Background(), nil, nil, nil, nil); code != 2 {
		t.Fatalf("run(nil writers) = %d, want 2", code)
	}
}
