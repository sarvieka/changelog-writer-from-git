// Package parser classifies commit subjects and extracts relevant message footers.
package parser


/*
Stage 1 output: 

git.Commit{
    Hash:    "a81f23",
    Subject: "feat(auth): add Google login",
}


Stage 2: parsing
Hash        = a81f23
Type        = feat
Scope       = auth
Description = add Google login
Breaking    = false
	
*/

import (
	"regexp"
	"strings"

	"github.com/sarvieka/changelog-writer-from-git/internal/git"
)

var revertCommitPattern = regexp.MustCompile(`(?i)This reverts commit ([0-9a-f]+)\.`)

// ParseCommit parses a commit subject and, when supplied, its full commit message.
// Non-conventional subjects are returned as unclassified commits with the original
// subject in Description; they do not cause an error. message may be empty or may
// contain the full message, including the subject as its first line.
func ParseCommit(commit git.Commit, message string) ParsedCommit {
	parsed := ParsedCommit{
		Hash:        commit.Hash,
		Description: commit.Subject,
	}

	if typ, scope, description, breaking, ok := parseHeader(commit.Subject); ok {
		parsed.Type = typ
		parsed.Scope = scope
		parsed.Description = description
		parsed.Conventional = true
		parsed.Breaking = breaking
	}

	for _, match := range revertCommitPattern.FindAllStringSubmatch(message, -1) {
		parsed.RevertReferences = append(parsed.RevertReferences, match[1])
	}

	for _, footer := range parseFooters(message, commit.Subject) {
		key := strings.ToLower(footer.Token)
		switch key {
		case "breaking change", "breaking-change":
			parsed.Breaking = true
			if parsed.BreakingDetails == "" {
				parsed.BreakingDetails = footer.Value
			}
		case "reverts", "revert":
			if footer.Value != "" {
				parsed.RevertReferences = append(parsed.RevertReferences, footer.Value)
			}
		}
		if strings.Contains(key, "migration") {
			parsed.MigrationFooters = append(parsed.MigrationFooters, footer)
		}
	}

	return parsed
}

func parseHeader(subject string) (typ, scope, description string, breaking, ok bool) {
	prefix, description, found := strings.Cut(subject, ":")
	if !found {
		return "", "", "", false, false
	}
	description = strings.TrimSpace(description)
	if description == "" {
		return "", "", "", false, false
	}

	if strings.HasSuffix(prefix, "!") {
		breaking = true
		prefix = strings.TrimSuffix(prefix, "!")
	}
	if prefix == "" || strings.ContainsAny(prefix, " \t\r\n") {
		return "", "", "", false, false
	}

	if strings.HasSuffix(prefix, ")") {
		open := strings.IndexByte(prefix, '(')
		if open <= 0 || open == len(prefix)-2 || strings.ContainsAny(prefix[open+1:len(prefix)-1], "()") {
			return "", "", "", false, false
		}
		typ = prefix[:open]
		scope = prefix[open+1 : len(prefix)-1]
	} else {
		if strings.ContainsAny(prefix, "()") {
			return "", "", "", false, false
		}
		typ = prefix
	}

	if typ == "" || strings.ContainsAny(typ, "!:") {
		return "", "", "", false, false
	}
	return typ, scope, description, breaking, true
}

func parseFooters(message, subject string) []Footer {
	lines := strings.Split(strings.ReplaceAll(message, "\r\n", "\n"), "\n")
	footers := make([]Footer, 0)
	for i, line := range lines {
		if i == 0 && line == subject {
			continue
		}
		token, value, ok := splitFooter(line)
		if !ok {
			continue
		}
		for j := i + 1; j < len(lines); j++ {
			next := lines[j]
			if next == "" || strings.HasPrefix(next, " ") || strings.HasPrefix(next, "\t") {
				if next != "" {
					value += "\n" + strings.TrimSpace(next)
				}
				continue
			}
			break
		}
		footers = append(footers, Footer{Token: token, Value: value})
	}
	return footers
}

func splitFooter(line string) (token, value string, ok bool) {
	if token, value, ok = strings.Cut(line, ":"); !ok {
		return "", "", false
	}
	token = strings.TrimSpace(token)
	value = strings.TrimSpace(value)
	if strings.EqualFold(token, "BREAKING CHANGE") || strings.EqualFold(token, "BREAKING-CHANGE") {
		return token, value, true
	}
	if token == "" || strings.ContainsAny(token, " \t()!") {
		return "", "", false
	}
	return token, value, true
}
