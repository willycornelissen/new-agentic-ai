package scaffold

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestValidateProjectName(t *testing.T) {
	valid := []string{"my-app", "DemoProject", "app_v2", "a1"}
	for _, name := range valid {
		if err := ValidateProjectName(name); err != nil {
			t.Errorf("ValidateProjectName(%q) unexpected error: %v", name, err)
		}
	}

	invalid := []string{"", "   ", " leading", "trailing ", ".", "..", "-flag", "a/b", `a\b`, "bad\nname", "---", "!!!"}
	for _, name := range invalid {
		if err := ValidateProjectName(name); err == nil {
			t.Errorf("ValidateProjectName(%q) expected error, got nil", name)
		}
	}
}

func TestSlugify(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"MyApp", "myapp"},
		{"My App v2", "my-app-v2"},
		{"crypto_oracle.cli", "crypto-oracle-cli"},
		{"--Hello--World--", "hello-world"},
	}
	for _, tc := range cases {
		if got := Slugify(tc.in); got != tc.want {
			t.Errorf("Slugify(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestGenerate(t *testing.T) {
	parent := t.TempDir()
	fixedTime := func() time.Time {
		return time.Date(2026, 12, 10, 14, 0, 0, 0, time.UTC)
	}

	gitCfg := filepath.Join(t.TempDir(), "gitconfig")
	if err := os.WriteFile(gitCfg, []byte("[user]\n\tname = Tester\n\temail = tester@example.com\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GIT_CONFIG_GLOBAL", gitCfg)
	t.Setenv("GIT_CONFIG_SYSTEM", "/dev/null")

	res, err := Generate(Options{
		ProjectName: "Payment_Service",
		ParentDir:   parent,
		Description: "Payment orchestration service",
		Now:         fixedTime,
	})
	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}

	if res.ProjectSlug != "payment-service" {
		t.Fatalf("expected slug payment-service, got %q", res.ProjectSlug)
	}
	if !res.Git.Committed {
		t.Fatalf("expected initial git commit, got skipped: %q", res.Git.CommitSkippedReason)
	}

	expectedFiles := []string{
		"AGENTS.md",
		"GEMINI.md",
		"README.md",
		"CONTRIBUTING.md",
		".gitignore",
		".editorconfig",
		filepath.Join(".github", "PULL_REQUEST_TEMPLATE.md"),
		filepath.Join(".agents", "hooks.json"),
		filepath.Join(".agents", "scripts", "check-design-gate.sh"),
		filepath.Join(".agents", "skills", "payment-service-elephant", "SKILL.md"),
		filepath.Join(".agents", "plugins", "egm", "plugin.json"),
		filepath.Join(".agents", "plugins", "egm", "skills", "egm-review", "SKILL.md"),
		filepath.Join("docs", "designs", "SITEMAP.md"),
		filepath.Join("docs", "designs", "TEMPLATE.md"),
		filepath.Join("docs", "adr", "README.md"),
		filepath.Join("docs", "adr", "0001-adopt-egm-and-antigravity.md"),
	}

	for _, rel := range expectedFiles {
		p := filepath.Join(res.TargetDir, rel)
		if _, err := os.Stat(p); err != nil {
			t.Errorf("missing expected file %s: %v", rel, err)
		}
	}

	// Verify hooks.json is valid JSON.
	hooksRaw, err := os.ReadFile(filepath.Join(res.TargetDir, ".agents", "hooks.json"))
	if err != nil {
		t.Fatal(err)
	}
	var hooksObj map[string]any
	if err := json.Unmarshal(hooksRaw, &hooksObj); err != nil {
		t.Fatalf("invalid hooks.json: %v", err)
	}

	// Verify design template contains EGM semantic split heading.
	tmplRaw, err := os.ReadFile(filepath.Join(res.TargetDir, "docs", "designs", "TEMPLATE.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(tmplRaw), "## Detailed Implementation Plan") {
		t.Error("docs/designs/TEMPLATE.md missing '## Detailed Implementation Plan' heading")
	}

	// Verify description and deterministic date rendered into AGENTS.md and ADR.
	agentsRaw, err := os.ReadFile(filepath.Join(res.TargetDir, "AGENTS.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(agentsRaw), "Payment orchestration service") {
		t.Error("AGENTS.md missing custom description")
	}

	adrRaw, err := os.ReadFile(filepath.Join(res.TargetDir, "docs", "adr", "0001-adopt-egm-and-antigravity.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(adrRaw), "2026-12-10") {
		t.Error("ADR 0001 missing rendered date")
	}

	// Verify safety hook script behavior and executable permissions.
	scriptPath := filepath.Join(res.TargetDir, ".agents", "scripts", "check-design-gate.sh")
	info, err := os.Stat(scriptPath)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode()&0o111 == 0 {
		t.Errorf("expected %s to be executable, mode=%v", scriptPath, info.Mode())
	}

	safeCmd := exec.Command(scriptPath)
	safeCmd.Stdin = strings.NewReader(`{"toolCall":{"name":"run_command","args":{"CommandLine":"go test ./..."}}}`)
	safeOut, err := safeCmd.Output()
	if err != nil {
		t.Fatalf("hook script failed on safe input: %v", err)
	}
	if !bytes.Contains(safeOut, []byte(`"decision":"allow"`)) {
		t.Errorf("expected allow decision, got %s", string(safeOut))
	}

	riskyCmd := exec.Command(scriptPath)
	riskyCmd.Stdin = strings.NewReader(`{"toolCall":{"name":"run_command","args":{"CommandLine":"rm -rf /"}}}`)
	riskyOut, err := riskyCmd.Output()
	if err != nil {
		t.Fatalf("hook script failed on risky input: %v", err)
	}
	if !bytes.Contains(riskyOut, []byte(`"decision":"ask"`)) {
		t.Errorf("expected ask decision, got %s", string(riskyOut))
	}
}

func TestGenerateFailsIfTargetExists(t *testing.T) {
	parent := t.TempDir()
	existing := filepath.Join(parent, "existing-proj")
	if err := os.MkdirAll(existing, 0o755); err != nil {
		t.Fatal(err)
	}
	sentinel := filepath.Join(existing, "keep.txt")
	if err := os.WriteFile(sentinel, []byte("keep"), 0o644); err != nil {
		t.Fatal(err)
	}

	_, err := Generate(Options{
		ProjectName: "existing-proj",
		ParentDir:   parent,
	})
	if err == nil {
		t.Fatal("expected error when target directory already exists")
	}

	data, readErr := os.ReadFile(sentinel)
	if readErr != nil || string(data) != "keep" {
		t.Fatalf("existing directory should not have been modified, readErr=%v", readErr)
	}
}
