package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRunHelp(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := run([]string{"--help"}, &stdout, &stderr, func(string) string { return "" }); code != 0 {
		t.Fatalf("run() code = %d, stderr = %q", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "--npm [TARGETS]") {
		t.Fatalf("help output = %q", stdout.String())
	}
}

func TestRunVersion(t *testing.T) {
	previous := version
	version = "test-version"
	t.Cleanup(func() { version = previous })

	var stdout, stderr bytes.Buffer
	if code := run([]string{"--version"}, &stdout, &stderr, func(string) string { return "" }); code != 0 {
		t.Fatalf("run() code = %d, stderr = %q", code, stderr.String())
	}
	if got := strings.TrimSpace(stdout.String()); got != "test-version" {
		t.Fatalf("version output = %q", got)
	}
}

func TestRunUsageError(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := run([]string{"name"}, &stdout, &stderr, func(string) string { return "" }); code != 2 {
		t.Fatalf("run() code = %d", code)
	}
	if !strings.Contains(stderr.String(), "select at least one") {
		t.Fatalf("stderr = %q", stderr.String())
	}
}
