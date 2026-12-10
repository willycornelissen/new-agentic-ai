package gitinit

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestInitWithCommit(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte("# test\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	gitCfg := filepath.Join(t.TempDir(), "gitconfig")
	cfgContent := "[user]\n\tname = Test User\n\temail = test@example.com\n"
	if err := os.WriteFile(gitCfg, []byte(cfgContent), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GIT_CONFIG_GLOBAL", gitCfg)
	t.Setenv("GIT_CONFIG_SYSTEM", "/dev/null")

	res, err := Init(Options{Dir: dir, Branch: "main"})
	if err != nil {
		t.Fatalf("Init failed: %v", err)
	}
	if !res.Committed {
		t.Fatalf("expected commit to succeed, skipped reason: %q", res.CommitSkippedReason)
	}
	if res.Branch != "main" {
		t.Fatalf("expected branch main, got %q", res.Branch)
	}

	branchOut, err := runGit(dir, "rev-parse", "--abbrev-ref", "HEAD")
	if err != nil {
		t.Fatalf("git rev-parse failed: %v", err)
	}
	if strings.TrimSpace(branchOut) != "main" {
		t.Fatalf("expected HEAD branch main, got %q", strings.TrimSpace(branchOut))
	}

	logOut, err := runGit(dir, "log", "-1", "--pretty=%s")
	if err != nil {
		t.Fatalf("git log failed: %v", err)
	}
	if !strings.Contains(logOut, "EGM") {
		t.Fatalf("unexpected commit message: %q", logOut)
	}
}

func TestInitSkipCommitAndCustomBranch(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte("# test\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	res, err := Init(Options{Dir: dir, Branch: "trunk", SkipCommit: true})
	if err != nil {
		t.Fatalf("Init failed: %v", err)
	}
	if res.Committed {
		t.Fatal("expected Committed to be false when SkipCommit is true")
	}
	if res.Branch != "trunk" {
		t.Fatalf("expected branch trunk, got %q", res.Branch)
	}

	headRef, err := runGit(dir, "symbolic-ref", "--short", "HEAD")
	if err != nil {
		t.Fatalf("symbolic-ref failed: %v", err)
	}
	if strings.TrimSpace(headRef) != "trunk" {
		t.Fatalf("expected branch trunk, got %q", strings.TrimSpace(headRef))
	}

	if err := exec.Command("git", "-C", dir, "rev-parse", "--verify", "HEAD").Run(); err == nil {
		t.Fatal("expected no commits yet when SkipCommit is true")
	}
}

func TestInitWithoutGitIdentitySkipsCommitGracefully(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte("# test\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	emptyHome := t.TempDir()
	t.Setenv("HOME", emptyHome)
	t.Setenv("XDG_CONFIG_HOME", emptyHome)
	t.Setenv("GIT_CONFIG_GLOBAL", filepath.Join(emptyHome, "nonexistent"))
	t.Setenv("GIT_CONFIG_SYSTEM", "/dev/null")

	res, err := Init(Options{Dir: dir})
	if err != nil {
		t.Fatalf("Init should not fail without git identity: %v", err)
	}
	if res.Committed {
		t.Fatal("expected Committed=false when git identity is absent")
	}
	if res.CommitSkippedReason == "" {
		t.Fatal("expected CommitSkippedReason to explain why commit was skipped")
	}
}
