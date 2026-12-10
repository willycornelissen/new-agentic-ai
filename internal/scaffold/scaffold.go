// Package scaffold generates an AI-ready project workspace configured with
// Google's Elephant-Goldfish Model (EGM), Google Antigravity harness assets,
// AI engineering best-practice templates, and an initialized Git repository.
package scaffold

import (
	"bytes"
	"embed"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"text/template"
	"time"
	"unicode"

	"new-agentic-ai/internal/egm"
	"new-agentic-ai/internal/gitinit"
)

//go:embed all:templates
var templatesFS embed.FS

// DefaultDescription is used when the caller does not provide a project description.
const DefaultDescription = "AI-ready software project powered by Google EGM and Google Antigravity."

// Options configures workspace generation.
type Options struct {
	ProjectName string
	ParentDir   string
	Description string
	Branch      string
	SkipCommit  bool
	Now         func() time.Time
}

// Result summarizes the generated workspace.
type Result struct {
	TargetDir    string
	ProjectName  string
	ProjectSlug  string
	FilesWritten int
	EGMFiles     int
	Git          gitinit.Result
}

type templateData struct {
	ProjectName string
	ProjectSlug string
	Description string
	Date        string
}

type fileSpec struct {
	template string
	dest     string
	mode     fs.FileMode
}

// ValidateProjectName checks that name is a safe single directory name and
// contains at least one ASCII alphanumeric character for skill naming.
func ValidateProjectName(name string) error {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return fmt.Errorf("project name must not be empty")
	}
	if trimmed != name {
		return fmt.Errorf("project name must not have leading or trailing whitespace")
	}
	if name == "." || name == ".." {
		return fmt.Errorf("project name %q is not allowed", name)
	}
	if strings.HasPrefix(name, "-") {
		return fmt.Errorf("project name %q must not start with '-'", name)
	}
	if strings.ContainsAny(name, `/\`) {
		return fmt.Errorf("project name %q must not contain path separators", name)
	}
	for _, r := range name {
		if unicode.IsControl(r) {
			return fmt.Errorf("project name must not contain control characters")
		}
	}
	if Slugify(name) == "" {
		return fmt.Errorf("project name %q must contain at least one ASCII letter or digit", name)
	}
	return nil
}

// Slugify converts a project name into a lowercase hyphenated identifier
// suitable for Antigravity skill names.
func Slugify(name string) string {
	var b strings.Builder
	prevHyphen := false
	for _, r := range strings.ToLower(name) {
		switch {
		case (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9'):
			b.WriteRune(r)
			prevHyphen = false
		case !prevHyphen && b.Len() > 0:
			b.WriteByte('-')
			prevHyphen = true
		}
	}
	return strings.TrimRight(b.String(), "-")
}

// Generate creates the new project folder, populates all EGM, Antigravity, and
// best-practice files, and initializes a Git repository inside it.
func Generate(opts Options) (Result, error) {
	if err := ValidateProjectName(opts.ProjectName); err != nil {
		return Result{}, err
	}

	parentDir := opts.ParentDir
	if strings.TrimSpace(parentDir) == "" {
		parentDir = "."
	}
	absParent, err := filepath.Abs(parentDir)
	if err != nil {
		return Result{}, fmt.Errorf("resolve parent directory %q: %w", parentDir, err)
	}

	targetDir := filepath.Join(absParent, opts.ProjectName)
	if _, err := os.Stat(targetDir); err == nil {
		return Result{}, fmt.Errorf("target directory %q already exists", targetDir)
	} else if !os.IsNotExist(err) {
		return Result{}, fmt.Errorf("inspect target directory %q: %w", targetDir, err)
	}

	if err := os.MkdirAll(targetDir, 0o755); err != nil {
		return Result{}, fmt.Errorf("create project directory %q: %w", targetDir, err)
	}

	cleanup := true
	defer func() {
		if cleanup {
			_ = os.RemoveAll(targetDir)
		}
	}()

	nowFn := opts.Now
	if nowFn == nil {
		nowFn = time.Now
	}

	desc := strings.TrimSpace(opts.Description)
	if desc == "" {
		desc = DefaultDescription
	}

	slug := Slugify(opts.ProjectName)
	data := templateData{
		ProjectName: opts.ProjectName,
		ProjectSlug: slug,
		Description: desc,
		Date:        nowFn().Format("2006-01-02"),
	}

	filesWritten, err := writeTemplates(targetDir, data)
	if err != nil {
		return Result{}, err
	}

	egmDir := filepath.Join(targetDir, ".agents", "plugins", "egm")
	egmCount, err := egm.Extract(egmDir)
	if err != nil {
		return Result{}, err
	}

	gitRes, err := gitinit.Init(gitinit.Options{
		Dir:        targetDir,
		Branch:     opts.Branch,
		SkipCommit: opts.SkipCommit,
	})
	if err != nil {
		return Result{}, err
	}

	cleanup = false
	return Result{
		TargetDir:    targetDir,
		ProjectName:  opts.ProjectName,
		ProjectSlug:  slug,
		FilesWritten: filesWritten + egmCount,
		EGMFiles:     egmCount,
		Git:          gitRes,
	}, nil
}

func writeTemplates(targetDir string, data templateData) (int, error) {
	specs := []fileSpec{
		{template: "templates/AGENTS.md.tmpl", dest: "AGENTS.md", mode: 0o644},
		{template: "templates/GEMINI.md.tmpl", dest: "GEMINI.md", mode: 0o644},
		{template: "templates/README.md.tmpl", dest: "README.md", mode: 0o644},
		{template: "templates/CONTRIBUTING.md.tmpl", dest: "CONTRIBUTING.md", mode: 0o644},
		{template: "templates/gitignore.tmpl", dest: ".gitignore", mode: 0o644},
		{template: "templates/editorconfig.tmpl", dest: ".editorconfig", mode: 0o644},
		{template: "templates/pull_request_template.md.tmpl", dest: filepath.Join(".github", "PULL_REQUEST_TEMPLATE.md"), mode: 0o644},
		{template: "templates/hooks.json.tmpl", dest: filepath.Join(".agents", "hooks.json"), mode: 0o644},
		{template: "templates/check_design_gate.sh.tmpl", dest: filepath.Join(".agents", "scripts", "check-design-gate.sh"), mode: 0o755},
		{template: "templates/elephant_skill.md.tmpl", dest: filepath.Join(".agents", "skills", data.ProjectSlug+"-elephant", "SKILL.md"), mode: 0o644},
		{template: "templates/designs_sitemap.md.tmpl", dest: filepath.Join("docs", "designs", "SITEMAP.md"), mode: 0o644},
		{template: "templates/design_template.md.tmpl", dest: filepath.Join("docs", "designs", "TEMPLATE.md"), mode: 0o644},
		{template: "templates/adr_readme.md.tmpl", dest: filepath.Join("docs", "adr", "README.md"), mode: 0o644},
		{template: "templates/adr_0001.md.tmpl", dest: filepath.Join("docs", "adr", "0001-adopt-egm-and-antigravity.md"), mode: 0o644},
	}

	for _, spec := range specs {
		if err := renderTemplateFile(targetDir, spec, data); err != nil {
			return 0, err
		}
	}
	return len(specs), nil
}

func renderTemplateFile(targetDir string, spec fileSpec, data templateData) error {
	raw, err := templatesFS.ReadFile(spec.template)
	if err != nil {
		return fmt.Errorf("read template %s: %w", spec.template, err)
	}

	tmpl, err := template.New(filepath.Base(spec.template)).Parse(string(raw))
	if err != nil {
		return fmt.Errorf("parse template %s: %w", spec.template, err)
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return fmt.Errorf("render template %s: %w", spec.template, err)
	}

	destPath := filepath.Join(targetDir, spec.dest)
	if err := os.MkdirAll(filepath.Dir(destPath), 0o755); err != nil {
		return fmt.Errorf("create directory for %s: %w", destPath, err)
	}

	if err := os.WriteFile(destPath, buf.Bytes(), spec.mode); err != nil {
		return fmt.Errorf("write %s: %w", destPath, err)
	}
	return nil
}
