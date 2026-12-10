// Package cli implements the command-line interface for new-agentic-ai.
package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"path/filepath"
	"strings"

	"new-agentic-ai/internal/scaffold"
)

// Version is the CLI version string; can be overridden via ldflags.
var Version = "0.1.0"

// Run executes the CLI with the given arguments and output streams.
func Run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("new-agentic-ai", flag.ContinueOnError)
	fs.SetOutput(stderr)

	var (
		parentDir   string
		description string
		branch      string
		noCommit    bool
		showVersion bool
	)

	fs.StringVar(&parentDir, "dir", ".", "Parent directory where the new project folder will be created")
	fs.StringVar(&parentDir, "d", ".", "Parent directory where the new project folder will be created (shorthand)")
	fs.StringVar(&description, "description", "", "Short project description for README.md and AGENTS.md")
	fs.StringVar(&branch, "branch", "main", "Default Git branch name")
	fs.BoolVar(&noCommit, "no-git-commit", false, "Initialize Git repository without creating an initial commit")
	fs.BoolVar(&showVersion, "version", false, "Print version information and exit")
	fs.BoolVar(&showVersion, "v", false, "Print version information and exit (shorthand)")

	fs.Usage = func() {
		printUsage(stderr)
	}

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}

	if showVersion {
		fmt.Fprintf(stdout, "new-agentic-ai v%s\n", Version)
		return 0
	}

	posArgs := fs.Args()
	if len(posArgs) != 1 {
		fmt.Fprintln(stderr, "error: exactly one <project-name> argument is required")
		fmt.Fprintln(stderr)
		printUsage(stderr)
		return 2
	}

	projectName := posArgs[0]
	res, err := scaffold.Generate(scaffold.Options{
		ProjectName: projectName,
		ParentDir:   parentDir,
		Description: description,
		Branch:      branch,
		SkipCommit:  noCommit,
	})
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}

	printSummary(stdout, res)
	return 0
}

func printUsage(w io.Writer) {
	fmt.Fprintln(w, "Usage:")
	fmt.Fprintln(w, "  new-agentic-ai [flags] <project-name>")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Creates a new project directory configured with Google's Elephant-Goldfish Model (EGM),")
	fmt.Fprintln(w, "Google Antigravity harness assets, AI development best-practice templates, and Git.")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Flags:")
	fmt.Fprintln(w, "  -d, --dir string          Parent directory where the project folder is created (default \".\")")
	fmt.Fprintln(w, "      --description string  Short project description for README.md and AGENTS.md")
	fmt.Fprintln(w, "      --branch string       Default Git branch name (default \"main\")")
	fmt.Fprintln(w, "      --no-git-commit       Initialize Git repository without an initial commit")
	fmt.Fprintln(w, "  -v, --version             Print version information and exit")
	fmt.Fprintln(w, "  -h, --help                Show this help message")
}

func printSummary(w io.Writer, res scaffold.Result) {
	fmt.Fprintf(w, "Created AI-ready project %q at %s\n", res.ProjectName, res.TargetDir)
	fmt.Fprintf(w, "  EGM plugin:        .agents/plugins/egm/ (%d files)\n", res.EGMFiles)
	fmt.Fprintf(w, "  Elephant skill:    .agents/skills/%s-elephant/SKILL.md\n", res.ProjectSlug)
	fmt.Fprintf(w, "  Antigravity rules: AGENTS.md, GEMINI.md, .agents/hooks.json\n")
	fmt.Fprintf(w, "  Design & ADRs:     docs/designs/, docs/adr/\n")
	if res.Git.Committed {
		fmt.Fprintf(w, "  Git repository:    initialized on branch %q (initial commit created)\n", res.Git.Branch)
	} else {
		fmt.Fprintf(w, "  Git repository:    initialized on branch %q (commit skipped: %s)\n", res.Git.Branch, res.Git.CommitSkippedReason)
	}
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Next steps:")
	fmt.Fprintf(w, "  cd %s\n", shellQuoteIfNeeded(filepath.Base(res.TargetDir)))
	fmt.Fprintln(w, "  agy plugin validate --strict .agents/plugins/egm")
	fmt.Fprintln(w, "  agy")
}

func shellQuoteIfNeeded(s string) string {
	if strings.ContainsAny(s, " \t'\"$&;|<>()[]{}*?!") {
		return fmt.Sprintf("%q", s)
	}
	return s
}
