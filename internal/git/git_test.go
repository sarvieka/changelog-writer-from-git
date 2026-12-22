package git

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestCommitFields(t *testing.T) {
	commit := Commit{Hash: "a1B2", Subject: "Keep this subject exactly"}
	if commit.Hash != "a1B2" || commit.Subject != "Keep this subject exactly" {
		t.Fatalf("unexpected commit fields: %#v", commit)
	}
}

func TestParseGitLog(t *testing.T) {
	raw := "a1b2\tsubject with a tab\there and trailing space \nC3D4\tsecond subject\n"
	commits, err := ParseGitLog(raw)
	if err != nil {
		t.Fatalf("ParseGitLog() error = %v", err)
	}
	want := []Commit{
		{Hash: "a1b2", Subject: "subject with a tab\there and trailing space "},
		{Hash: "C3D4", Subject: "second subject"},
	}
	if len(commits) != len(want) {
		t.Fatalf("ParseGitLog() returned %d commits, want %d", len(commits), len(want))
	}
	for i := range want {
		if commits[i] != want[i] {
			t.Errorf("commit %d = %#v, want %#v", i+1, commits[i], want[i])
		}
	}
}

func TestParseGitLogMalformedRecords(t *testing.T) {
	for _, raw := range []string{"not-tab-separated", "hash\t", "\tsubject"} {
		t.Run(raw, func(t *testing.T) {
			if _, err := ParseGitLog(raw); err == nil {
				t.Fatal("ParseGitLog() error = nil, want malformed-record error")
			}
		})
	}
}

func TestParseGitLogLongSubject(t *testing.T) {
	subject := strings.Repeat("x", 70*1024)
	commits, err := ParseGitLog("abcd\t" + subject)
	if err != nil {
		t.Fatalf("ParseGitLog() error = %v", err)
	}
	if len(commits) != 1 || commits[0].Subject != subject {
		t.Fatal("ParseGitLog() did not preserve the long subject")
	}
}

func TestRunGitLogFailure(t *testing.T) {
	if _, err := RunGitLog(filepath.Join(t.TempDir(), "missing-repo"), "a", "b"); err == nil {
		t.Fatal("RunGitLog() error = nil, want Git execution error")
	}
}

func TestValidateCommits(t *testing.T) {
	valid := []Commit{{Hash: "a1B2", Subject: " first "}, {Hash: "C3d4", Subject: "second"}}
	copyOfValid := append([]Commit(nil), valid...)
	if err := ValidateCommits(valid); err != nil {
		t.Fatalf("ValidateCommits(valid) error = %v", err)
	}
	for i := range valid {
		if valid[i] != copyOfValid[i] {
			t.Fatalf("ValidateCommits() modified commit %d", i+1)
		}
	}
}

func TestValidateCommitsRejectsInvalidInput(t *testing.T) {
	tests := []struct {
		name    string
		commits []Commit
	}{
		{name: "empty hash", commits: []Commit{{Hash: "", Subject: "subject"}}},
		{name: "whitespace hash", commits: []Commit{{Hash: " \t", Subject: "subject"}}},
		{name: "invalid hash", commits: []Commit{{Hash: "abcg", Subject: "subject"}}},
		{name: "duplicate hash", commits: []Commit{{Hash: "aBcD", Subject: "first"}, {Hash: "ABCD", Subject: "second"}}},
		{name: "empty subject", commits: []Commit{{Hash: "abcd", Subject: ""}}},
		{name: "whitespace subject", commits: []Commit{{Hash: "abcd", Subject: " \t\n"}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := ValidateCommits(tt.commits); err == nil {
				t.Fatal("ValidateCommits() error = nil, want validation error")
			}
		})
	}
}

func TestGitExtractionParsingValidationPipeline(t *testing.T) {
	repo := t.TempDir()
	runGit(t, repo, "init", "-q")
	runGit(t, repo, "config", "user.name", "Stage One Test")
	runGit(t, repo, "config", "user.email", "stage-one@example.invalid")

	writeCommit := func(filename, subject, content string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(repo, filename), []byte(content), 0o600); err != nil {
			t.Fatalf("write %s: %v", filename, err)
		}
		runGit(t, repo, "add", filename)
		runGit(t, repo, "commit", "-q", "-m", subject)
	}
	writeCommit("base.txt", "base commit", "base\n")
	start := strings.TrimSpace(runGit(t, repo, "rev-parse", "HEAD"))
	writeCommit("one.txt", "first feature", "one\n")
	writeCommit("two.txt", "second fix", "two\n")
	end := strings.TrimSpace(runGit(t, repo, "rev-parse", "HEAD"))

	raw, err := RunGitLog(repo, start, end)
	if err != nil {
		t.Fatalf("RunGitLog() error = %v", err)
	}
	commits, err := ParseGitLog(raw)
	if err != nil {
		t.Fatalf("ParseGitLog() error = %v", err)
	}
	if err := ValidateCommits(commits); err != nil {
		t.Fatalf("ValidateCommits() error = %v", err)
	}
	if len(commits) != 2 {
		t.Fatalf("pipeline returned %d commits, want 2", len(commits))
	}
	if commits[0].Subject != "second fix" || commits[1].Subject != "first feature" {
		t.Fatalf("pipeline subjects = [%q, %q], want newest-first Git order", commits[0].Subject, commits[1].Subject)
	}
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
