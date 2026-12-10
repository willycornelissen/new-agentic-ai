package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunHelpAndVersion(t *testing.T) {
	var stdout, stderr bytes.Buffer

	if code := Run([]string{"--help"}, &stdout, &stderr); code != 0 {
		t.Fatalf("--help exited %d, stderr=%s", code, stderr.String())
	}
	if !strings.Contains(stderr.String(), "new-agentic-ai [flags] <project-name>") {
		t.Errorf("unexpected help output: %s", stderr.String())
	}

	stdout.Reset()
	stderr.Reset()
	if code := Run([]string{"--version"}, &stdout, &stderr); code != 0 {
		t.Fatalf("--version exited %d", code)
	}
	if !strings.Contains(stdout.String(), Version) {
		t.Errorf("expected version %s in stdout, got %q", Version, stdout.String())
	}
}

func TestRunArgErrors(t *testing.T) {
	var stdout, stderr bytes.Buffer

	if code := Run([]string{}, &stdout, &stderr); code != 2 {
		t.Fatalf("expected exit 2 for missing project name, got %d", code)
	}

	stdout.Reset()
	stderr.Reset()
	if code := Run([]string{"a", "b"}, &stdout, &stderr); code != 2 {
		t.Fatalf("expected exit 2 for extra args, got %d", code)
	}
}

func TestRunSuccess(t *testing.T) {
	parent := t.TempDir()
	var stdout, stderr bytes.Buffer

	code := Run([]string{"--dir", parent, "--no-git-commit", "billing-core"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("Run failed with code %d: %s", code, stderr.String())
	}

	target := filepath.Join(parent, "billing-core")
	if _, err := os.Stat(filepath.Join(target, ".git")); err != nil {
		t.Fatalf("expected .git in %s: %v", target, err)
	}
	if _, err := os.Stat(filepath.Join(target, ".agents", "plugins", "egm", "plugin.json")); err != nil {
		t.Fatalf("expected EGM plugin in %s: %v", target, err)
	}
	if !strings.Contains(stdout.String(), "billing-core-elephant") {
		t.Errorf("expected Elephant skill path in output, got:\n%s", stdout.String())
	}
}
