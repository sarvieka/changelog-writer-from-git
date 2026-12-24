package renderer

import (
	"strings"

	"github.com/sarvieka/changelog-writer-from-git/internal/changelog"
)

// RenderMarkdown renders a changelog as a Markdown document.
func RenderMarkdown(document changelog.Changelog) (string, error) {
	var output strings.Builder
	output.WriteString("# Changelog\n")

	for _, section := range document.Sections {
		if len(section.Commits) == 0 {
			continue
		}
		output.WriteString("\n## ")
		output.WriteString(escapeMarkdown(section.Name))
		output.WriteString("\n\n")

		for _, commit := range section.Commits {
			output.WriteString("- ")
			if commit.Type != "" {
				output.WriteString("**")
				output.WriteString(escapeMarkdown(commit.Type))
				if commit.Scope != "" {
					output.WriteByte('(')
					output.WriteString(escapeMarkdown(commit.Scope))
					output.WriteByte(')')
				}
				if commit.Breaking {
					output.WriteByte('!')
				}
				output.WriteString(":** ")
			}
			output.WriteString(escapeMarkdown(commit.Description))
			if commit.Hash != "" {
				shortHash := commit.Hash
				if len(shortHash) > 7 {
					shortHash = shortHash[:7]
				}
				output.WriteString(" `")
				output.WriteString(shortHash)
				output.WriteByte('`')
			}
			output.WriteByte('\n')

			if commit.Breaking && commit.BreakingDetails != "" {
				writeMarkdownDetail(&output, "BREAKING CHANGE", commit.BreakingDetails)
			}
			for _, reference := range commit.RevertReferences {
				writeMarkdownDetail(&output, "Reverts", reference)
			}
			for _, footer := range commit.MigrationFooters {
				writeMarkdownDetail(&output, footer.Token, footer.Value)
			}
		}
	}

	return output.String(), nil
}

func writeMarkdownDetail(output *strings.Builder, label, value string) {
	output.WriteString("  - **")
	output.WriteString(escapeMarkdown(label))
	output.WriteString(":** ")
	output.WriteString(strings.ReplaceAll(escapeMarkdown(value), "\n", "\n    "))
	output.WriteByte('\n')
}

func escapeMarkdown(value string) string {
	const punctuation = "\\`*_{}[]()#+-.!>|~"
	var escaped strings.Builder
	for _, char := range value {
		if strings.ContainsRune(punctuation, char) {
			escaped.WriteByte('\\')
		}
		escaped.WriteRune(char)
	}
	return escaped.String()
}
