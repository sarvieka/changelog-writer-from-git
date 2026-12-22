package git

// executor.go retrieves the Git history.
import (
	"fmt"     // System.out equivalent for java
	"os/exec" // running external commands (like git log / git status etc.)
)

// RunGitLog returns the commits from startRevision through endRevision.
// It communicates with Git, asks Git for commit history within a specified revision range, and returns that history as a string.
// revision: referring to a specific commit in git.
// startRevision: the commit hash from which we want to start the log
// endRevision: the commit hash at which we want to end the log
// exec.Command: function that prepares external system commands to be run from the go program. it takes 2 parameters: the command to run (git) "string" and the arguments to pass to that command (like -C, repoPath, log, --format=%H%x09%s, startRevision+".."+endRevision)

func RunGitLog(repoPath string, startRevision string, endRevision string) (string, error) {
	cmd := exec.Command("git", "-C", repoPath, "log", "--format=%H%x09%s", startRevision+".."+endRevision) // git -C /path/to/repo log --format=%H%x09%s v1.0.0..HEAD
	output, err := cmd.Output()
	// if there is an error:
	if err != nil {
		return "", fmt.Errorf("git log failed: %w", err)
	}

	return string(output), nil
}
