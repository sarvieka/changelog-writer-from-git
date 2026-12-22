// Package changelog groups parsed commits into deterministic changelog sections.
package changelog

import (
	"strings"

	"github.com/sarvieka/changelog-writer-from-git/internal/parser"
)

// Changelog is an ordered collection of non-empty sections.
type Changelog struct {
	Sections []Section
}

// Section groups commits under a human-readable category name.
type Section struct {
	Name    string
	Commits []parser.ParsedCommit
}

var sectionOrder = []string{
	"Features",
	"Bug Fixes",
	"Performance",
	"Documentation",
	"Refactoring",
	"Tests",
	"Other Changes",
}

// BuildChangelog groups commits by category. It preserves input order within
// each section and places unknown or unclassified commits under Other Changes.
func BuildChangelog(commits []parser.ParsedCommit) Changelog {
	grouped := make(map[string][]parser.ParsedCommit, len(sectionOrder))
	for _, commit := range commits {
		category := categoryForType(commit.Type)
		grouped[category] = append(grouped[category], commit)
	}

	result := Changelog{Sections: make([]Section, 0, len(grouped))}
	for _, name := range sectionOrder {
		if sectionCommits := grouped[name]; len(sectionCommits) > 0 {
			result.Sections = append(result.Sections, Section{Name: name, Commits: sectionCommits})
		}
	}
	return result
}

func categoryForType(typ string) string {
	switch strings.ToLower(typ) {
	case "feat":
		return "Features"
	case "fix":
		return "Bug Fixes"
	case "perf":
		return "Performance"
	case "docs":
		return "Documentation"
	case "refactor":
		return "Refactoring"
	case "test":
		return "Tests"
	case "build", "ci", "chore", "style":
		return "Other Changes"
	default:
		return "Other Changes"
	}
}
