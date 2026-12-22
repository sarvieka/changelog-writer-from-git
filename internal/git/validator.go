package git

import (
	"fmt"
	"strings"
)

// It receives our collection of Commit objects and checks whether every commit is valid.
// ValidateCommits checks that commits have valid, unique hashes and non-empty subjects.
func ValidateCommits(commits []Commit) error { // if all commits are valid, returns nil, otherwise returns an error.

	seen := make(map[string]int, len(commits)) // map to track seen commit hashes and their positions in the slice

	for i, commit := range commits {
		position := i + 1
		if strings.TrimSpace(commit.Hash) == "" {
			return fmt.Errorf("commit %d has an empty hash", position)
		}

		// ignore indexing -> '_'
		for _, char := range commit.Hash {
			if !((char >= '0' && char <= '9') || (char >= 'a' && char <= 'f') || (char >= 'A' && char <= 'F')) {
				return fmt.Errorf("commit %d has a non-hexadecimal hash %q", position, commit.Hash)
			}
		}

		normalizedHash := strings.ToLower(commit.Hash)
		if firstPosition, exists := seen[normalizedHash]; exists {
			return fmt.Errorf("commit %d has duplicate hash %q (first seen at commit %d)", position, commit.Hash, firstPosition)
		}
		seen[normalizedHash] = position

		if strings.TrimSpace(commit.Subject) == "" {
			return fmt.Errorf("commit %d has an empty subject", position)
		}
	}

	return nil
}
