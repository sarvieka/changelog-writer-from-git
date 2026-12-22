// Package cli validates command-line options and runs the changelog pipeline.
package cli

import (
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"

	"github.com/sarvieka/changelog-writer-from-git/internal/changelog"
	"github.com/sarvieka/changelog-writer-from-git/internal/git"
	"github.com/sarvieka/changelog-writer-from-git/internal/parser"
	"github.com/sarvieka/changelog-writer-from-git/internal/renderer"
)

type config struct {
	repo   string
	from   string
	to     string
	format string
	output string
}

// Run parses arguments, generates the requested changelog, and writes it to a file.
func Run(args []string) error {
	options, err := parseArgs(args)
	if err != nil {
		return err
	}

	content, err := generate(options)
	if err != nil {
		return err
	}
	if err := os.WriteFile(options.output, []byte(content), 0o644); err != nil {
		return fmt.Errorf("write changelog to %q: %w", options.output, err)
	}
	return nil
}

func parseArgs(args []string) (config, error) {
	repo, err := os.Getwd()
	if err != nil {
		return config{}, fmt.Errorf("get current directory: %w", err)
	}

	options := config{repo: repo, to: "HEAD", format: "markdown"}
	flags := flag.NewFlagSet("changelog-writer", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.StringVar(&options.repo, "repo", options.repo, "Git repository path (default: current directory)")
	flags.StringVar(&options.from, "from", "", "starting Git revision (required)")
	flags.StringVar(&options.to, "to", options.to, "ending Git revision (default: HEAD)")
	flags.StringVar(&options.format, "format", options.format, "output format: markdown or json")
	flags.StringVar(&options.output, "output", "", "output file path (default: CHANGELOG.md or CHANGELOG.json)")

	if err := flags.Parse(args); err != nil {
		return config{}, fmt.Errorf("parse arguments: %w", err)
	}

	if flags.NArg() != 0 {
		return config{}, fmt.Errorf("unexpected positional arguments: %s", strings.Join(flags.Args(), " "))
	}
	
	if strings.TrimSpace(options.from) == "" {
		return config{}, fmt.Errorf("--from is required; provide the starting Git revision")
	}
	if strings.TrimSpace(options.repo) == "" {
		return config{}, fmt.Errorf("--repo cannot be empty")
	}

	options.format = strings.ToLower(strings.TrimSpace(options.format))
	switch options.format {
	case "markdown", "json":
	default:
		return config{}, fmt.Errorf("unsupported --format %q; use markdown or json", options.format)
	}
	if options.output == "" {
		if options.format == "json" {
			options.output = "CHANGELOG.json"
		} else {
			options.output = "CHANGELOG.md"
		}
	}
	return options, nil
}

func generate(options config) (string, error) {
	raw, err := git.RunGitLog(options.repo, options.from, options.to)
	if err != nil {
		return "", fmt.Errorf("extract Git commits in range %q..%q: %w", options.from, options.to, err)
	}
	commits, err := git.ParseGitLog(raw)
	if err != nil {
		return "", fmt.Errorf("parse Git log output: %w", err)
	}
	if err := git.ValidateCommits(commits); err != nil {
		return "", fmt.Errorf("validate Git commits: %w", err)
	}

	parsed := make([]parser.ParsedCommit, 0, len(commits))
	for _, commit := range commits {
		message, err := readCommitMessage(options.repo, commit.Hash)
		if err != nil {
			return "", fmt.Errorf("retrieve full message for commit %s: %w", commit.Hash, err)
		}
		parsed = append(parsed, parser.ParseCommit(commit, message))
	}

	document := changelog.BuildChangelog(parsed)
	switch options.format {
	case "markdown":
		content, err := renderer.RenderMarkdown(document)
		if err != nil {
			return "", fmt.Errorf("render Markdown changelog: %w", err)
		}
		return content, nil
	case "json":
		content, err := renderer.RenderJSON(document)
		if err != nil {
			return "", fmt.Errorf("render JSON changelog: %w", err)
		}
		return content, nil
	default:
		return "", fmt.Errorf("unsupported output format %q", options.format)
	}
}

func readCommitMessage(repo, hash string) (string, error) {
	cmd := exec.Command("git", "-C", repo, "show", "-s", "--format=%B", hash)
	message, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return string(message), nil
}
