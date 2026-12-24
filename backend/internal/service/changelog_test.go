package service

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sarvieka/changelog-writer-from-git/backend/internal/validation"
)

type fixedCloner struct {
	path     string
	cleaned  bool
	cloneErr error
}

func (c *fixedCloner) Clone(context.Context, string) (string, func(), error) {
	return c.path, func() { c.cleaned = true }, c.cloneErr
}

func TestGenerateReusesPipelineAndCleansCheckout(t *testing.T) {
	repo, start := serviceTestRepo(t)
	service := Changelog{cloner: &fixedCloner{path: repo}}
	request := validation.Request{RepositoryURL: "https://github.com/example/repo.git", From: start, To: "HEAD", Format: "markdown"}
	content, err := service.Generate(context.Background(), request)
	if err != nil {
		t.Fatalf("Generate() error = %v", err)
	}
	if !strings.Contains(content, "## Features") || !strings.Contains(content, "run migration") || !strings.Contains(content, "breaking API") {
		t.Fatalf("generated output missing parsed metadata:\n%s", content)
	}
	if !service.cloner.(*fixedCloner).cleaned {
		t.Fatal("temporary checkout cleanup was not called")
	}
}

func TestGenerateReturnsCloneFailure(t *testing.T) {
	cloner := &fixedCloner{cloneErr: os.ErrPermission}
	service := Changelog{cloner: cloner}
	_, err := service.Generate(context.Background(), validation.Request{RepositoryURL: "https://github.com/example/repo.git"})
	if err == nil || !strings.Contains(err.Error(), "repository clone failed") {
		t.Fatalf("Generate() error = %v", err)
	}
}

func TestGenerateCleansCheckoutWhenRevisionRangeFails(t *testing.T) {
	repo, _ := serviceTestRepo(t)
	cloner := &fixedCloner{path: repo}
	service := Changelog{cloner: cloner}
	_, err := service.Generate(context.Background(), validation.Request{From: "missing-revision", To: "HEAD", Format: "markdown"})
	if !errors.Is(err, ErrInvalidRange) {
		t.Fatalf("Generate() error = %v, want invalid range", err)
	}
	if !cloner.cleaned {
		t.Fatal("temporary checkout was not cleaned after pipeline failure")
	}
}

func serviceTestRepo(t *testing.T) (string, string) {
	t.Helper()
	repo := t.TempDir()
	serviceGit(t, repo, "init", "-q")
	serviceGit(t, repo, "config", "user.name", "Backend Service Test")
	serviceGit(t, repo, "config", "user.email", "backend-test@example.invalid")
	writeAndCommit := func(name, content string, messages ...string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(repo, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		serviceGit(t, repo, "add", name)
		args := []string{"commit", "-q"}
		for _, message := range messages {
			args = append(args, "-m", message)
		}
		serviceGit(t, repo, args...)
	}
	writeAndCommit("base", "base", "chore: base")
	start := strings.TrimSpace(serviceGit(t, repo, "rev-parse", "HEAD"))
	writeAndCommit("feature", "feature", "feat!: breaking API", "BREAKING CHANGE: clients migrate", "Migration: run migration")
	return repo, start
}

func serviceGit(t *testing.T, repo string, args ...string) string {
	t.Helper()
	commandArgs := append([]string{"-C", repo}, args...)
	output, err := exec.Command("git", commandArgs...).CombinedOutput()
	if err != nil {
		t.Fatalf("git %v failed: %v\n%s", args, err, output)
	}
	return string(output)
}
