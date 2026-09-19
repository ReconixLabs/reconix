package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"reconix/internal/engine"
)

func TestRunJSONFailureIsStructuredAndNonzero(t *testing.T) {
	var stdout, stderr bytes.Buffer
	err := run([]string{"--json", "-config", t.TempDir(), "example.com"}, &stdout, &stderr)
	if err == nil {
		t.Fatal("expected config failure")
	}
	if strings.TrimSpace(stderr.String()) == "" {
		t.Fatal("expected diagnostics on stderr")
	}

	var result engine.ScanResult
	if err := json.Unmarshal(stdout.Bytes(), &result); err != nil {
		t.Fatalf("stdout is not JSON: %v; output=%q", err, stdout.String())
	}
	if result.SchemaVersion != "1.0" || result.Scan.Target != "example.com" {
		t.Fatalf("unexpected error contract: %+v", result)
	}
	if result.Error == "" {
		t.Fatal("expected structured error")
	}
}

func TestRunJSONFlagAcceptsSingleDash(t *testing.T) {
	var stdout, stderr bytes.Buffer
	err := run([]string{"-json", "-config", t.TempDir(), "example.com"}, &stdout, &stderr)
	if err == nil {
		t.Fatal("expected config failure")
	}
	if !json.Valid(stdout.Bytes()) {
		t.Fatalf("stdout is not JSON: %q", stdout.String())
	}
}

func TestRunWithoutJSONKeepsUsageOutput(t *testing.T) {
	var stdout, stderr bytes.Buffer
	err := run(nil, &stdout, &stderr)
	if err == nil {
		t.Fatal("expected missing-target failure")
	}
	if !strings.Contains(stdout.String(), "Usage: reconix [flags] <target>") {
		t.Fatalf("unexpected normal-mode output: %q", stdout.String())
	}
}
