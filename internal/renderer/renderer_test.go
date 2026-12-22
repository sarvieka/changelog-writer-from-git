package renderer

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/sarvieka/changelog-writer-from-git/internal/changelog"
	"github.com/sarvieka/changelog-writer-from-git/internal/parser"
)

func TestRenderMarkdownEmptyChangelog(t *testing.T) {
	got, err := RenderMarkdown(changelog.Changelog{})
	if err != nil {
		t.Fatalf("RenderMarkdown() error = %v", err)
	}
	if got != "# Changelog\n" {
		t.Fatalf("RenderMarkdown() = %q, want empty document heading", got)
	}
}

func TestRenderMarkdownRendersSectionsAndMetadata(t *testing.T) {
	document := changelog.Changelog{Sections: []changelog.Section{
		{Name: "Features", Commits: []parser.ParsedCommit{{
			Hash:             "abc123",
			Type:             "feat",
			Scope:            "api",
			Description:      "replace endpoint",
			Conventional:     true,
			Breaking:         true,
			BreakingDetails:  "clients must update",
			RevertReferences: []string{"deadbeef"},
			MigrationFooters: []parser.Footer{{Token: "Migration-Note", Value: "run migrate-v2"}},
		}}},
		{Name: "Bug Fixes", Commits: []parser.ParsedCommit{{Type: "fix", Description: "correct retry"}}},
	}}

	got, err := RenderMarkdown(document)
	if err != nil {
		t.Fatalf("RenderMarkdown() error = %v", err)
	}
	for _, want := range []string{
		"## Features",
		"## Bug Fixes",
		"**feat(api)!:** replace endpoint",
		"**BREAKING CHANGE:** clients must update",
		"**Reverts:** deadbeef",
		"**Migration\\-Note:** run migrate\\-v2",
		"**fix:** correct retry",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("rendered Markdown does not contain %q:\n%s", want, got)
		}
	}
}

func TestRenderMarkdownEscapesSpecialCharactersAndOmitsEmptySections(t *testing.T) {
	document := changelog.Changelog{Sections: []changelog.Section{
		{Name: "Empty", Commits: nil},
		{Name: "Features*", Commits: []parser.ParsedCommit{{
			Type:            "feat",
			Scope:           "api[v2]",
			Description:     "add *fast* [search] (now)!",
			Breaking:        true,
			BreakingDetails: "change `config` path",
		}}},
	}}
	got, err := RenderMarkdown(document)
	if err != nil {
		t.Fatalf("RenderMarkdown() error = %v", err)
	}
	for _, want := range []string{
		"## Features\\*",
		"**feat(api\\[v2\\])!:** add \\*fast\\* \\[search\\] \\(now\\)\\!",
		"**BREAKING CHANGE:** change \\`config\\` path",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("rendered Markdown does not contain escaped %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "## Empty") {
		t.Fatalf("empty section should be omitted:\n%s", got)
	}
}

func TestRenderJSONPreservesCompleteStructure(t *testing.T) {
	document := changelog.Changelog{Sections: []changelog.Section{
		{Name: "Features", Commits: []parser.ParsedCommit{{
			Hash:             "abc123",
			Type:             "feat",
			Scope:            "api",
			Description:      "add \"search\"",
			Conventional:     true,
			Breaking:         true,
			BreakingDetails:  "update clients",
			RevertReferences: []string{"deadbeef", "PR-12"},
			MigrationFooters: []parser.Footer{{Token: "Migration", Value: "run migrate-v2"}},
		}}},
		{Name: "Other Changes", Commits: []parser.ParsedCommit{{Hash: "x", Description: "manual"}}},
	}}

	got, err := RenderJSON(document)
	if err != nil {
		t.Fatalf("RenderJSON() error = %v", err)
	}
	if !strings.Contains(got, "\n  \"Sections\"") || !strings.HasSuffix(got, "\n") {
		t.Fatalf("JSON is not consistently indented or newline-terminated:\n%s", got)
	}
	var decoded changelog.Changelog
	if err := json.Unmarshal([]byte(got), &decoded); err != nil {
		t.Fatalf("RenderJSON() returned invalid JSON: %v", err)
	}
	if !reflect.DeepEqual(decoded, document) {
		t.Fatalf("JSON round trip lost data:\n got %#v\nwant %#v", decoded, document)
	}
}

func TestRenderJSONEmptyAndDeterministic(t *testing.T) {
	empty, err := RenderJSON(changelog.Changelog{})
	if err != nil {
		t.Fatalf("RenderJSON(empty) error = %v", err)
	}
	if empty != "{\n  \"Sections\": null\n}\n" {
		t.Fatalf("RenderJSON(empty) = %q", empty)
	}

	document := changelog.Changelog{Sections: []changelog.Section{{
		Name: "Tests", Commits: []parser.ParsedCommit{{Type: "test", Description: "add test"}},
	}}}
	first, err := RenderJSON(document)
	if err != nil {
		t.Fatalf("RenderJSON() error = %v", err)
	}
	second, err := RenderJSON(document)
	if err != nil {
		t.Fatalf("RenderJSON() error = %v", err)
	}
	if first != second {
		t.Fatalf("RenderJSON() was not deterministic:\n%s\n%s", first, second)
	}
}

func TestRenderersDoNotModifyInput(t *testing.T) {
	document := changelog.Changelog{Sections: []changelog.Section{{
		Name: "Features",
		Commits: []parser.ParsedCommit{{
			Type: "feat", Description: "add feature", RevertReferences: []string{"abc"},
			MigrationFooters: []parser.Footer{{Token: "Migration", Value: "run it"}},
		}},
	}}}
	before := changelog.Changelog{Sections: []changelog.Section{{
		Name:    document.Sections[0].Name,
		Commits: append([]parser.ParsedCommit(nil), document.Sections[0].Commits...),
	}}}
	before.Sections[0].Commits[0].RevertReferences = append([]string(nil), document.Sections[0].Commits[0].RevertReferences...)
	before.Sections[0].Commits[0].MigrationFooters = append([]parser.Footer(nil), document.Sections[0].Commits[0].MigrationFooters...)

	if _, err := RenderMarkdown(document); err != nil {
		t.Fatalf("RenderMarkdown() error = %v", err)
	}
	if _, err := RenderJSON(document); err != nil {
		t.Fatalf("RenderJSON() error = %v", err)
	}
	if !reflect.DeepEqual(document, before) {
		t.Fatalf("renderers modified input:\n got %#v\nwant %#v", document, before)
	}
}
