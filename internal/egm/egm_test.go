package egm

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestExtract(t *testing.T) {
	dest := filepath.Join(t.TempDir(), "egm")

	count, err := Extract(dest)
	if err != nil {
		t.Fatalf("Extract(%q) failed: %v", dest, err)
	}
	if count == 0 {
		t.Fatal("expected Extract to write at least one file")
	}

	required := []string{
		"plugin.json",
		"README.md",
		"LICENSE",
		filepath.Join("assets", "icon.svg"),
		filepath.Join("resources", "execution_instructions.md"),
		filepath.Join("resources", "document_standards", "zoom-out-standard.md"),
		filepath.Join("resources", "document_standards", "feature-spec-standard.md"),
		filepath.Join("resources", "document_standards", "implementation-readiness-standard.md"),
		filepath.Join("agents", "zoom_out.md"),
		filepath.Join("agents", "design_critic.md"),
		filepath.Join("agents", "comprehension.md"),
		filepath.Join("skills", "egm-brainstorm", "SKILL.md"),
		filepath.Join("skills", "egm-draft", "SKILL.md"),
		filepath.Join("skills", "egm-review", "SKILL.md"),
		filepath.Join("skills", "egm-review-loop", "SKILL.md"),
		filepath.Join("skills", "egm-resolve", "SKILL.md"),
		filepath.Join("skills", "egm-bootstrap", "SKILL.md"),
		filepath.Join("skills", "egm-drift-report", "SKILL.md"),
		filepath.Join("skills", "egm-lite", "SKILL.md"),
	}

	for _, rel := range required {
		p := filepath.Join(dest, rel)
		info, err := os.Stat(p)
		if err != nil {
			t.Errorf("expected extracted file %s: %v", rel, err)
			continue
		}
		if info.Size() == 0 {
			t.Errorf("expected non-empty extracted file %s", rel)
		}
	}

	if agyPath, err := exec.LookPath("agy"); err == nil {
		cmd := exec.Command(agyPath, "plugin", "validate", "--strict", dest)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("agy plugin validate --strict failed: %v\n%s", err, string(out))
		}
	}
}

func TestExtractEmptyDest(t *testing.T) {
	if _, err := Extract("   "); err == nil {
		t.Fatal("expected error for empty destination")
	}
}
