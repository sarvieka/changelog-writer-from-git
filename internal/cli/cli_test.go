package cli

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sarvieka/changelog-writer-from-git/internal/changelog"
)

func TestParseArgsValidationAndDefaults(t *testing.T) {
	if _, err := parseArgs(nil); err == nil || !strings.Contains(err.Error(), "--from is required") {
		t.Fatalf("parseArgs() missing --from error = %v", err)
	}

	options, err := parseArgs([]string{"--from", "v1.0.0"})
	if err != nil {
		t.Fatalf("parseArgs() error = %v", err)
	}
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if options.repo != wd || options.to != "HEAD" || options.format != "markdown" || options.output != "CHANGELOG.md" {
		t.Fatalf("unexpected defaults: %#v", options)
	}

	jsonOptions, err := parseArgs([]string{"--from", "v1.0.0", "--format", "json"})
	if err != nil {
		t.Fatalf("parseArgs(json) error = %v", err)
	}
	if jsonOptions.output != "CHANGELOG.json" {
		t.Fatalf("JSON default output = %q", jsonOptions.output)
	}
}

func TestParseArgsRejectsInvalidOptions(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want string
	}{
		{name: "unsupported format", args: []string{"--from", "base", "--format", "yaml"}, want: "unsupported --format"},
		{name: "empty from", args: []string{"--from", "  "}, want: "--from is required"},
		{name: "empty repo", args: []string{"--from", "base", "--repo", " "}, want: "--repo cannot be empty"},
		{name: "unknown flag", args: []string{"--from", "base", "--unknown"}, want: "parse arguments"},
		{name: "positional argument", args: []string{"--from", "base", "extra"}, want: "unexpected positional"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := parseArgs(tt.args); err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("parseArgs() error = %v, want containing %q", err, tt.want)
			}
		})
	}
}

func TestRunMarkdownPipelineRetrievesFullMessages(t *testing.T) {
	repo, start := makeTestRepo(t)
	commitFile(t, repo, "feature.txt", "feature", "feat(api)!: add endpoint", "BREAKING CHANGE: clients must migrate", "Migration: run migrate-v2")
	end := gitOutput(t, repo, "rev-parse", "HEAD")
	output := filepath.Join(t.TempDir(), "CHANGELOG.md")

	if err := Run([]string{"--repo", repo, "--from", start, "--to", end, "--format", "markdown", "--output", output}); err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	content, err := os.ReadFile(output)
	if err != nil {
		t.Fatalf("read output: %v", err)
	}
	for _, want := range []string{"## Features", "feat(api)!", "add endpoint", "clients must migrate", "Migration", "migrate\\-v2"} {
		if !strings.Contains(string(content), want) {
			t.Errorf("Markdown output missing %q:\n%s", want, content)
		}
	}
}

func TestRunJSONPipelineAndFormatSelection(t *testing.T) {
	repo, start := makeTestRepo(t)
	commitFile(t, repo, "fix.txt", "fix", "fix(parser): handle empty input", "Refs: issue-12")
	end := gitOutput(t, repo, "rev-parse", "HEAD")
	output := filepath.Join(t.TempDir(), "result.json")

	if err := Run([]string{"--repo", repo, "--from", start, "--to", end, "--format", "json", "--output", output}); err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	data, err := os.ReadFile(output)
	if err != nil {
		t.Fatalf("read output: %v", err)
	}
	var document changelog.Changelog
	if err := json.Unmarshal(data, &document); err != nil {
		t.Fatalf("output is not valid JSON: %v\n%s", err, data)
	}
	if len(document.Sections) != 1 || document.Sections[0].Name != "Bug Fixes" || len(document.Sections[0].Commits) != 1 {
		t.Fatalf("unexpected JSON structure: %#v", document)
	}
	commit := document.Sections[0].Commits[0]
	if commit.Type != "fix" || commit.Scope != "parser" || commit.Description != "handle empty input" {
		t.Fatalf("parsed commit fields missing: %#v", commit)
	}
}

func TestRunCompleteCLIWithAllCommitKinds(t *testing.T) {
	repo, start := makeTestRepo(t)
	commitFile(t, repo, "feature.txt", "feature", "feat: add search")
	featureHash := gitOutput(t, repo, "rev-parse", "HEAD")
	commitFile(t, repo, "fix.txt", "fix", "fix(parser): handle empty input")
	commitFile(t, repo, "api.txt", "api", "feat(api)!: replace endpoint", "BREAKING CHANGE: clients must update", "Migration: run migrate-v2")
	runGit(t, repo, "revert", "--no-edit", featureHash)
	commitFile(t, repo, "notes.txt", "notes", "Update local notes")
	end := gitOutput(t, repo, "rev-parse", "HEAD")

	markdownPath := filepath.Join(t.TempDir(), "CHANGELOG.md")
	if err := Run([]string{"--repo", repo, "--from", start, "--to", end, "--output", markdownPath}); err != nil {
		t.Fatalf("Run(markdown) error = %v", err)
	}
	markdown, err := os.ReadFile(markdownPath)
	if err != nil {
		t.Fatalf("read Markdown output: %v", err)
	}
	for _, want := range []string{
		"## Features", "## Bug Fixes", "## Other Changes", "feat(api)!", "clients must update",
		"Migration", "migrate\\-v2", "Reverts", featureHash, "Update local notes", "add search", "handle empty input",
	} {
		if !strings.Contains(string(markdown), want) {
			t.Errorf("complete Markdown output missing %q:\n%s", want, markdown)
		}
	}

	jsonPath := filepath.Join(t.TempDir(), "CHANGELOG.json")
	if err := Run([]string{"--repo", repo, "--from", start, "--to", end, "--format", "json", "--output", jsonPath}); err != nil {
		t.Fatalf("Run(json) error = %v", err)
	}
	data, err := os.ReadFile(jsonPath)
	if err != nil {
		t.Fatalf("read JSON output: %v", err)
	}
	var document changelog.Changelog
	if err := json.Unmarshal(data, &document); err != nil {
		t.Fatalf("invalid JSON output: %v\n%s", err, data)
	}
	if len(document.Sections) != 3 {
		t.Fatalf("JSON has %d sections, want 3: %#v", len(document.Sections), document.Sections)
	}
	var sawBreaking, sawMigration, sawRevert, sawNonConventional, sawFeature, sawFix bool
	for _, section := range document.Sections {
		for _, commit := range section.Commits {
			switch {
			case commit.Type == "feat" && commit.Breaking:
				sawBreaking = commit.BreakingDetails == "clients must update"
				sawMigration = len(commit.MigrationFooters) == 1 && commit.MigrationFooters[0].Value == "run migrate-v2"
			case len(commit.RevertReferences) == 1:
				sawRevert = commit.RevertReferences[0] == featureHash
			case !commit.Conventional && commit.Description == "Update local notes":
				sawNonConventional = true
			case commit.Type == "feat" && commit.Description == "add search":
				sawFeature = true
			case commit.Type == "fix" && commit.Description == "handle empty input":
				sawFix = true
			}
		}
	}
	if !sawBreaking || !sawMigration || !sawRevert || !sawNonConventional || !sawFeature || !sawFix {
		t.Fatalf("JSON output missed expected commit metadata: breaking=%t migration=%t revert=%t nonconventional=%t feature=%t fix=%t\n%#v", sawBreaking, sawMigration, sawRevert, sawNonConventional, sawFeature, sawFix, document)
	}
}

func TestRunReportsGitAndFileErrors(t *testing.T) {
	repo, start := makeTestRepo(t)
	output := filepath.Join(t.TempDir(), "unused.md")
	if err := Run([]string{"--repo", repo, "--from", "missing-revision", "--output", output}); err == nil || !strings.Contains(err.Error(), "extract Git commits") {
		t.Fatalf("invalid revision error = %v", err)
	}
	if _, err := os.Stat(output); !os.IsNotExist(err) {
		t.Fatalf("output unexpectedly exists after Git failure: %v", err)
	}

	if err := Run([]string{"--repo", repo, "--from", start, "--output", repo}); err == nil || !strings.Contains(err.Error(), "write changelog") {
		t.Fatalf("output write error = %v", err)
	}

	if err := Run([]string{"--repo", filepath.Join(t.TempDir(), "missing"), "--from", start, "--output", output}); err == nil || !strings.Contains(err.Error(), "extract Git commits") {
		t.Fatalf("Git execution failure = %v", err)
	}
}

func makeTestRepo(t *testing.T) (string, string) {
	t.Helper()
	repo := t.TempDir()
	runGit(t, repo, "init", "-q")
	runGit(t, repo, "config", "user.name", "CLI Test")
	runGit(t, repo, "config", "user.email", "cli-test@example.invalid")
	commitFile(t, repo, "base.txt", "base", "chore: base", "")
	return repo, gitOutput(t, repo, "rev-parse", "HEAD")
}

func commitFile(t *testing.T, repo, filename, content string, messageParts ...string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(repo, filename), []byte(content), 0o600); err != nil {
		t.Fatalf("write test commit file: %v", err)
	}
	runGit(t, repo, "add", filename)
	args := []string{"commit", "-q"}
	for _, part := range messageParts {
		if part != "" {
			args = append(args, "-m", part)
		}
	}
	runGit(t, repo, args...)
}

func gitOutput(t *testing.T, repo string, args ...string) string {
	t.Helper()
	return strings.TrimSpace(runGit(t, repo, args...))
}

func runGit(t *testing.T, repo string, args ...string) string {
	t.Helper()
	commandArgs := append([]string{"-C", repo}, args...)
	output, err := exec.Command("git", commandArgs...).CombinedOutput()
	if err != nil {
		t.Fatalf("git %v failed: %v\n%s", args, err, output)
	}
	return string(output)
}
