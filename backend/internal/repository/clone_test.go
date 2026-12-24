package repository

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestCloneCleansTemporaryDataOnFailure(t *testing.T) {
	root := t.TempDir()
	cloner := Cloner{tempDir: root}
	if _, cleanup, err := cloner.Clone(context.Background(), filepath.Join(root, "missing-repository")); err == nil || cleanup != nil {
		t.Fatalf("Clone() cleanup handle present=%t, error %v; want failed clone with no cleanup handle", cleanup != nil, err)
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("temporary clone data was not removed: %v", entries)
	}
}

func TestCloneReturnsCleanupForSuccessfulClone(t *testing.T) {
	root := t.TempDir()
	source := filepath.Join(root, "source")
	if err := os.Mkdir(source, 0o700); err != nil {
		t.Fatal(err)
	}
	runGit(t, source, "init", "-q")
	runGit(t, source, "config", "user.name", "Clone Test")
	runGit(t, source, "config", "user.email", "clone-test@example.invalid")
	if err := os.WriteFile(filepath.Join(source, "file.txt"), []byte("content"), 0o600); err != nil {
		t.Fatal(err)
	}
	runGit(t, source, "add", "file.txt")
	runGit(t, source, "commit", "-q", "-m", "feat: initial")

	tempRoot := filepath.Join(root, "temporary")
	if err := os.Mkdir(tempRoot, 0o700); err != nil {
		t.Fatal(err)
	}
	repoPath, cleanup, err := (Cloner{tempDir: tempRoot}).Clone(context.Background(), source)
	if err != nil {
		t.Fatalf("Clone() error = %v", err)
	}
	if _, err := os.Stat(filepath.Join(repoPath, ".git")); err != nil {
		t.Fatalf("cloned repository missing .git: %v", err)
	}
	cleanup()
	entries, err := os.ReadDir(tempRoot)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("temporary clone was not removed: %v", entries)
	}
}

func runGit(t *testing.T, repo string, args ...string) {
	t.Helper()
	commandArgs := append([]string{"-C", repo}, args...)
	output, err := exec.Command("git", commandArgs...).CombinedOutput()
	if err != nil {
		t.Fatalf("git %v failed: %v\n%s", args, err, output)
	}
}
