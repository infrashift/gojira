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
	if !strings.Contains(out.String(), "gojira") {
		t.Fatalf("stdout = %q, want gojira", out.String())
	}
}

func TestRunNilWriters(t *testing.T) {
	if code := run(context.Background(), nil, nil, nil, nil); code != 2 {
		t.Fatalf("run(nil writers) = %d, want 2", code)
	}
}
