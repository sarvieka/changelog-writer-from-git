package parser

import (
	"reflect"
	"testing"

	"github.com/sarvieka/changelog-writer-from-git/internal/git"
)

func TestParseCommitConventionalHeaders(t *testing.T) {
	tests := []struct {
		name         string
		subject      string
		wantType     string
		wantScope    string
		wantDesc     string
		wantBreaking bool
	}{
		{name: "type", subject: "feat: add search", wantType: "feat", wantDesc: "add search"},
		{name: "scope", subject: "fix(parser): handle empty input", wantType: "fix", wantScope: "parser", wantDesc: "handle empty input"},
		{name: "breaking type", subject: "feat!: replace config format", wantType: "feat", wantDesc: "replace config format", wantBreaking: true},
		{name: "breaking scope", subject: "refactor(api)!: rename endpoint", wantType: "refactor", wantScope: "api", wantDesc: "rename endpoint", wantBreaking: true},
		{name: "unknown type", subject: "experiment(storage): use new index", wantType: "experiment", wantScope: "storage", wantDesc: "use new index"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ParseCommit(git.Commit{Hash: "abc123", Subject: tt.subject}, "")
			if !got.Conventional || got.Hash != "abc123" || got.Type != tt.wantType || got.Scope != tt.wantScope || got.Description != tt.wantDesc || got.Breaking != tt.wantBreaking {
				t.Fatalf("ParseCommit() = %#v", got)
			}
		})
	}
}

func TestParseCommitSupportedTypes(t *testing.T) {
	for _, typ := range []string{"feat", "fix", "docs", "style", "refactor", "perf", "test", "build", "ci", "chore"} {
		t.Run(typ, func(t *testing.T) {
			got := ParseCommit(git.Commit{Subject: typ + ": change"}, "")
			if !got.Conventional || got.Type != typ || got.Description != "change" {
				t.Fatalf("ParseCommit() = %#v", got)
			}
		})
	}
}

func TestParseCommitBreakingFooters(t *testing.T) {
	tests := []struct {
		name   string
		footer string
	}{
		{name: "space", footer: "BREAKING CHANGE: API callers must migrate"},
		{name: "hyphen", footer: "BREAKING-CHANGE: stored data must be upgraded"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ParseCommit(git.Commit{Hash: "abc", Subject: "feat: update API"}, "feat: update API\n\n"+tt.footer)
			if !got.Breaking || got.BreakingDetails == "" {
				t.Fatalf("breaking footer not extracted: %#v", got)
			}
		})
	}
}

func TestParseCommitPreservesFootersAndRevertReferences(t *testing.T) {
	message := "revert: undo feature\n\nThis reverts commit deadBEEF.\n\nReverts: PR-42\nMigration-Note: Run the account migration\n  before deploying."
	got := ParseCommit(git.Commit{Hash: "abc", Subject: "revert: undo feature"}, message)

	if !got.Conventional || got.Type != "revert" || got.Description != "undo feature" {
		t.Fatalf("revert subject not parsed: %#v", got)
	}
	if !reflect.DeepEqual(got.RevertReferences, []string{"deadBEEF", "PR-42"}) {
		t.Fatalf("revert references = %#v", got.RevertReferences)
	}
	wantMigration := []Footer{{Token: "Migration-Note", Value: "Run the account migration\nbefore deploying."}}
	if !reflect.DeepEqual(got.MigrationFooters, wantMigration) {
		t.Fatalf("migration footers = %#v, want %#v", got.MigrationFooters, wantMigration)
	}
}

func TestParseCommitBangAndFooterDetails(t *testing.T) {
	message := "feat!: replace API\n\nBREAKING CHANGE: old clients must update\n  their request format"
	got := ParseCommit(git.Commit{Hash: "abc", Subject: "feat!: replace API"}, message)
	if !got.Breaking || got.BreakingDetails != "old clients must update\ntheir request format" {
		t.Fatalf("breaking change details = %#v", got)
	}
}

func TestParseCommitMalformedAndNonConventionalSubjects(t *testing.T) {
	for _, subject := range []string{"", "just a message", "feat:", "feat(scope: missing close", "feat(): empty scope", "feat!:"} {
		t.Run(subject, func(t *testing.T) {
			got := ParseCommit(git.Commit{Hash: "abc", Subject: subject}, "")
			if got.Conventional || got.Type != "" || got.Description != subject {
				t.Fatalf("expected unclassified commit preserving subject, got %#v", got)
			}
		})
	}
}

func TestParseCommitFooterOnlyMessageAndEmptyMessage(t *testing.T) {
	commit := git.Commit{Hash: "abc", Subject: "fix: retain subject spacing"}
	got := ParseCommit(commit, "\n\nBREAKING-CHANGE: update consumers\n\nMigration: run migrate-v2")
	if !got.Breaking || got.BreakingDetails != "update consumers" || len(got.MigrationFooters) != 1 {
		t.Fatalf("footer-only message was not parsed: %#v", got)
	}

	empty := ParseCommit(commit, "")
	if !empty.Conventional || empty.Description != "retain subject spacing" || empty.Breaking || len(empty.MigrationFooters) != 0 {
		t.Fatalf("unexpected empty-message parse: %#v", empty)
	}
}
