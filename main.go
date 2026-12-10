// Command new-agentic-ai scaffolds a new software project directory preconfigured
// with Google's Elephant-Goldfish Model (EGM), Google Antigravity harness files,
// AI-assisted development best practices, and an initialized Git repository.
package main

import (
	"os"

	"new-agentic-ai/internal/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:], os.Stdout, os.Stderr))
}
