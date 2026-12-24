package validation

import (
	"fmt"
	"net/url"
	"strings"
)

// Request is the validated input for a changelog generation request.
type Request struct {
	RepositoryURL string `json:"repository_url"`
	From          string `json:"from"`
	To            string `json:"to"`
	Format        string `json:"format"`
}

// Validate normalizes supported defaults and rejects unsafe or incomplete input.
func Validate(input Request) (Request, error) {
	canonicalURL, err := canonicalGitHubURL(input.RepositoryURL)
	if err != nil {
		return Request{}, err
	}

	input.RepositoryURL = canonicalURL
	input.From = strings.TrimSpace(input.From)
	if input.From == "" {
		return Request{}, fmt.Errorf("from revision is required")
	}
	input.To = strings.TrimSpace(input.To)
	if input.To == "" {
		input.To = "HEAD"
	}
	if len(input.From) > 256 || len(input.To) > 256 {
		return Request{}, fmt.Errorf("revision names must be 256 characters or fewer")
	}
	for _, revision := range []string{input.From, input.To} {
		if strings.HasPrefix(revision, "-") || strings.ContainsAny(revision, "\x00\r\n \t") {
			return Request{}, fmt.Errorf("revision %q contains unsupported characters", revision)
		}
	}

	input.Format = strings.ToLower(strings.TrimSpace(input.Format))
	if input.Format == "" {
		input.Format = "markdown"
	}
	if input.Format != "markdown" && input.Format != "json" {
		return Request{}, fmt.Errorf("unsupported format %q; use markdown or json", input.Format)
	}
	return input, nil
}

func canonicalGitHubURL(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	u, err := url.Parse(raw)
	if err != nil || !strings.EqualFold(u.Scheme, "https") || !strings.EqualFold(u.Hostname(), "github.com") || u.Port() != "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return "", fmt.Errorf("repository_url must be an HTTPS GitHub repository URL")
	}
	parts := strings.Split(strings.Trim(u.Path, "/"), "/")
	if len(parts) != 2 || !validPathPart(parts[0]) {
		return "", fmt.Errorf("repository_url must identify a GitHub owner and repository")
	}
	repo := strings.TrimSuffix(parts[1], ".git")
	if !validPathPart(repo) {
		return "", fmt.Errorf("repository_url must identify a GitHub owner and repository")
	}
	return "https://github.com/" + parts[0] + "/" + repo + ".git", nil
}

func validPathPart(value string) bool {
	if value == "" || value == "." || value == ".." {
		return false
	}
	for _, char := range value {
		if !(char >= 'a' && char <= 'z' || char >= 'A' && char <= 'Z' || char >= '0' && char <= '9' || char == '-' || char == '_' || char == '.') {
			return false
		}
	}
	return true
}
