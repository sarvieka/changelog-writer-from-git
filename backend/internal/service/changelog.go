package service

import (
	"context"
	"errors"
	"fmt"
	"os/exec"

	"github.com/sarvieka/changelog-writer-from-git/backend/internal/repository"
	"github.com/sarvieka/changelog-writer-from-git/backend/internal/validation"
	"github.com/sarvieka/changelog-writer-from-git/internal/changelog"
	"github.com/sarvieka/changelog-writer-from-git/internal/git"
	"github.com/sarvieka/changelog-writer-from-git/internal/parser"
	"github.com/sarvieka/changelog-writer-from-git/internal/renderer"
)

var (
	ErrCloneFailed    = errors.New("repository clone failed")
	ErrInvalidRange   = errors.New("invalid revision range")
	ErrPipelineFailed = errors.New("changelog pipeline failed")
)

// RepositoryCloner supplies an isolated local checkout and its cleanup function.
type RepositoryCloner interface {
	Clone(context.Context, string) (string, func(), error)
}

// Changelog generates output by composing the existing Stage 1–4 packages.
type Changelog struct {
	cloner RepositoryCloner
}

// New returns a changelog service using a temporary-directory GitHub cloner.
func New() Changelog {
	return Changelog{cloner: repository.Cloner{}}
}

// Generate runs the existing extraction, parsing, validation, grouping and rendering pipeline.
func (s Changelog) Generate(ctx context.Context, request validation.Request) (string, error) {
	repoPath, cleanup, err := s.cloner.Clone(ctx, request.RepositoryURL)
	if err != nil {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		return "", fmt.Errorf("%w: %v", ErrCloneFailed, err)
	}
	defer cleanup()

	raw, err := git.RunGitLogContext(ctx, repoPath, request.From, request.To)
	if err != nil {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		return "", fmt.Errorf("%w: %v", ErrInvalidRange, err)
	}
	commits, err := git.ParseGitLog(raw)
	if err != nil {
		return "", fmt.Errorf("%w: parse Git log: %v", ErrPipelineFailed, err)
	}
	if err := git.ValidateCommits(commits); err != nil {
		return "", fmt.Errorf("%w: validate Git commits: %v", ErrPipelineFailed, err)
	}

	parsed := make([]parser.ParsedCommit, 0, len(commits))
	for _, commit := range commits {
		message, err := readCommitMessage(ctx, repoPath, commit.Hash)
		if err != nil {
			if ctx.Err() != nil {
				return "", ctx.Err()
			}
			return "", fmt.Errorf("%w: retrieve full message for commit %s: %v", ErrPipelineFailed, commit.Hash, err)
		}
		parsed = append(parsed, parser.ParseCommit(commit, message))
	}

	document := changelog.BuildChangelog(parsed)
	if request.Format == "json" {
		output, err := renderer.RenderJSON(document)
		if err != nil {
			return "", fmt.Errorf("%w: render JSON: %v", ErrPipelineFailed, err)
		}
		return output, nil
	}
	output, err := renderer.RenderMarkdown(document)
	if err != nil {
		return "", fmt.Errorf("%w: render Markdown: %v", ErrPipelineFailed, err)
	}
	return output, nil
}

func readCommitMessage(ctx context.Context, repoPath, hash string) (string, error) {
	cmd := exec.CommandContext(ctx, "git", "-C", repoPath, "show", "-s", "--format=%B", hash)
	output, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return string(output), nil
}
