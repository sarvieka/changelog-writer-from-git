package renderer

import (
	"encoding/json"

	"github.com/sarvieka/changelog-writer-from-git/internal/changelog"
)

// RenderJSON serializes the complete changelog as indented JSON with a trailing newline.
func RenderJSON(document changelog.Changelog) (string, error) {
	data, err := json.MarshalIndent(document, "", "  ")
	if err != nil {
		return "", err
	}
	return string(data) + "\n", nil
}
