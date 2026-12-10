// Package gitinit initializes a Git repository and optionally creates an initial commit.
package gitinit

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
)

// Options configures Git repository initialization.
type Options struct {
	Dir        string
	Branch     string
	SkipCommit bool
}

// Result describes the outcome of Git initialization.
type Result struct {
	Branch              string
	Committed           bool
	CommitSkippedReason string
}

// Init initializes a Git repository in opts.Dir, stages all files, and creates
// an initial commit unless SkipCommit is true or Git user identity is missing.
func Init(opts Options) (Result, error) {
	if strings.TrimSpace(opts.Dir) == "" {
		return Result{}, fmt.Errorf("repository directory must not be empty")
	}

	branch := strings.TrimSpace(opts.Branch)
	if branch == "" {
		branch = "main"
	}

	if _, err := exec.LookPath("git"); err != nil {
		return Result{}, fmt.Errorf("git executable not found in PATH: %w", err)
	}

	if err := initRepo(opts.Dir, branch); err != nil {
		return Result{}, err
	}

	if _, err := runGit(opts.Dir, "add", "-A"); err != nil {
		return Result{}, fmt.Errorf("stage generated files: %w", err)
	}

	res := Result{Branch: branch}
	if opts.SkipCommit {
		res.CommitSkippedReason = "skipped via --no-git-commit flag"
		return res, nil
	}

	if !hasGitIdentity(opts.Dir) {
		res.CommitSkippedReason = "git user.name or user.email is not configured"
		return res, nil
	}

	if _, err := runGit(opts.Dir, "commit", "-m", "chore: initialize project with EGM and Google Antigravity harness"); err != nil {
		return Result{}, fmt.Errorf("create initial commit: %w", err)
	}
	res.Committed = true

	return res, nil
}

func initRepo(dir, branch string) error {
	if _, err := runGit(dir, "init", "-b", branch); err == nil {
		return nil
	}

	// Fallback for Git versions prior to 2.28 that lack `git init -b`.
	if _, err := runGit(dir, "init"); err != nil {
		return fmt.Errorf("git init: %w", err)
	}
	if _, err := runGit(dir, "symbolic-ref", "HEAD", "refs/heads/"+branch); err != nil {
		return fmt.Errorf("set default branch %q: %w", branch, err)
	}
	return nil
}

func hasGitIdentity(dir string) bool {
	name, err := runGit(dir, "config", "--get", "user.name")
	if err != nil || strings.TrimSpace(name) == "" {
		return false
	}
	email, err := runGit(dir, "config", "--get", "user.email")
	if err != nil || strings.TrimSpace(email) == "" {
		return false
	}
	return true
}

func runGit(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		detail := strings.TrimSpace(stderr.String())
		if detail == "" {
			detail = strings.TrimSpace(stdout.String())
		}
		if detail != "" {
			return "", fmt.Errorf("%w: %s", err, detail)
		}
		return "", err
	}
	return stdout.String(), nil
}
