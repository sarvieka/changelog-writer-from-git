package repository

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Cloner downloads a public repository into an isolated temporary directory.
type Cloner struct {
	tempDir string
}

// Clone returns a local repository path and a cleanup function.
func (c Cloner) Clone(ctx context.Context, repositoryURL string) (string, func(), error) {
	root, err := os.MkdirTemp(c.tempDir, "changelog-writer-")
	if err != nil {
		return "", nil, fmt.Errorf("create temporary repository directory: %w", err)
	}
	cleanup := func() { _ = os.RemoveAll(root) }
	globalConfig := filepath.Join(root, "gitconfig")
	if err := os.WriteFile(globalConfig, nil, 0o600); err != nil {
		cleanup()
		return "", nil, fmt.Errorf("prepare isolated Git configuration: %w", err)
	}
	repoPath := filepath.Join(root, "repo")
	cmd := exec.CommandContext(ctx, "git", "clone", "--quiet", "--no-checkout", "--", repositoryURL, repoPath)
	cmd.Env = sanitizedGitEnvironment(globalConfig)
	output, err := cmd.CombinedOutput()
	if err != nil {
		cleanup()
		if ctx.Err() != nil {
			return "", nil, ctx.Err()
		}
		return "", nil, fmt.Errorf("clone public GitHub repository: %w: %s", err, string(output))
	}
	return repoPath, cleanup, nil
}

func sanitizedGitEnvironment(globalConfig string) []string {
	environment := make([]string, 0, len(os.Environ())+3)
	for _, variable := range os.Environ() {
		name, _, _ := strings.Cut(variable, "=")
		if !strings.HasPrefix(name, "GIT_") {
			environment = append(environment, variable)
		}
	}
	return append(environment,
		"GIT_CONFIG_NOSYSTEM=1",
		"GIT_CONFIG_GLOBAL="+globalConfig,
		"GIT_TERMINAL_PROMPT=0",
	)
}
