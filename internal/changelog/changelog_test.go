package changelog

import (
	"reflect"
	"testing"

	"github.com/sarvieka/changelog-writer-from-git/internal/parser"
)

func TestBuildChangelogClassifiesAllTypes(t *testing.T) {
	tests := []struct {
		typeName string
		section  string
	}{
		{"feat", "Features"},
		{"fix", "Bug Fixes"},
		{"perf", "Performance"},
		{"docs", "Documentation"},
		{"refactor", "Refactoring"},
		{"test", "Tests"},
		{"build", "Other Changes"},
		{"ci", "Other Changes"},
		{"chore", "Other Changes"},
		{"style", "Other Changes"},
	}
	for _, tt := range tests {
		t.Run(tt.typeName, func(t *testing.T) {
			got := BuildChangelog([]parser.ParsedCommit{{Type: tt.typeName}})
			if len(got.Sections) != 1 || got.Sections[0].Name != tt.section {
				t.Fatalf("BuildChangelog() = %#v, want section %q", got, tt.section)
			}
		})
	}
}

func TestBuildChangelogGroupsAndOrdersSections(t *testing.T) {
	commits := []parser.ParsedCommit{
		{Hash: "1", Type: "fix", Description: "fix one"},
		{Hash: "2", Type: "feat", Description: "feature one"},
		{Hash: "3", Type: "fix", Description: "fix two"},
		{Hash: "4", Type: "docs", Description: "docs one"},
		{Hash: "5", Type: "perf", Description: "perf one"},
		{Hash: "6", Type: "refactor", Description: "refactor one"},
		{Hash: "7", Type: "test", Description: "test one"},
		{Hash: "8", Type: "chore", Description: "chore one"},
	}

	got := BuildChangelog(commits)
	wantNames := []string{"Features", "Bug Fixes", "Performance", "Documentation", "Refactoring", "Tests", "Other Changes"}
	if len(got.Sections) != len(wantNames) {
		t.Fatalf("got %d sections, want %d", len(got.Sections), len(wantNames))
	}
	for i, name := range wantNames {
		if got.Sections[i].Name != name {
			t.Errorf("section %d = %q, want %q", i, got.Sections[i].Name, name)
		}
	}
	fixes := got.Sections[1].Commits
	if len(fixes) != 2 || fixes[0].Hash != "1" || fixes[1].Hash != "3" {
		t.Fatalf("commits within Bug Fixes did not preserve input order: %#v", fixes)
	}
}

func TestBuildChangelogPreservesMetadataAndUnknownCommits(t *testing.T) {
	breaking := parser.ParsedCommit{
		Hash:             "a1",
		Type:             "feat",
		Scope:            "api",
		Description:      "replace endpoint",
		Conventional:     true,
		Breaking:         true,
		BreakingDetails:  "clients must upgrade",
		RevertReferences: []string{"deadbeef"},
		MigrationFooters: []parser.Footer{{Token: "Migration", Value: "run migrate-v2"}},
	}
	unknown := parser.ParsedCommit{Hash: "b2", Type: "experiment", Description: "try storage"}
	unclassified := parser.ParsedCommit{Hash: "c3", Description: "manual commit subject"}

	got := BuildChangelog([]parser.ParsedCommit{breaking, unknown, unclassified})
	if len(got.Sections) != 2 || got.Sections[0].Name != "Features" || got.Sections[1].Name != "Other Changes" {
		t.Fatalf("unexpected sections: %#v", got.Sections)
	}
	if !reflect.DeepEqual(got.Sections[0].Commits[0], breaking) {
		t.Fatalf("breaking metadata was not preserved: %#v", got.Sections[0].Commits[0])
	}
	if len(got.Sections[1].Commits) != 2 || got.Sections[1].Commits[0].Type != "experiment" || got.Sections[1].Commits[1].Description != "manual commit subject" {
		t.Fatalf("unknown/unclassified commits were not retained: %#v", got.Sections[1].Commits)
	}
}

func TestBuildChangelogEmptyInputAndEmptySections(t *testing.T) {
	got := BuildChangelog(nil)
	if len(got.Sections) != 0 {
		t.Fatalf("empty input produced sections: %#v", got.Sections)
	}

	got = BuildChangelog([]parser.ParsedCommit{{Type: "feat", Description: "one"}})
	if len(got.Sections) != 1 || got.Sections[0].Name != "Features" {
		t.Fatalf("empty sections were not excluded: %#v", got.Sections)
	}
}

func TestBuildChangelogDeterministic(t *testing.T) {
	commits := []parser.ParsedCommit{
		{Hash: "f1", Type: "fix", Description: "first"},
		{Hash: "f2", Type: "feat", Description: "second"},
		{Hash: "f3", Type: "fix", Description: "third"},
	}
	first := BuildChangelog(commits)
	second := BuildChangelog(commits)
	if !reflect.DeepEqual(first, second) {
		t.Fatalf("BuildChangelog() not deterministic:\nfirst: %#v\nsecond: %#v", first, second)
	}
}
