package validation

import "testing"

func TestValidateNormalizesValidRequest(t *testing.T) {
	got, err := Validate(Request{
		RepositoryURL: " https://github.com/example/project.git ",
		From:          " v1.0.0 ",
		Format:        "JSON",
	})
	if err != nil {
		t.Fatalf("Validate() error = %v", err)
	}
	if got.RepositoryURL != "https://github.com/example/project.git" || got.From != "v1.0.0" || got.To != "HEAD" || got.Format != "json" {
		t.Fatalf("unexpected normalized request: %#v", got)
	}
}

func TestValidateRejectsUnsupportedInput(t *testing.T) {
	tests := []struct {
		name string
		edit func(*Request)
	}{
		{name: "missing URL", edit: func(r *Request) { r.RepositoryURL = "" }},
		{name: "non GitHub URL", edit: func(r *Request) { r.RepositoryURL = "https://gitlab.com/example/project" }},
		{name: "Git protocol", edit: func(r *Request) { r.RepositoryURL = "git@github.com:example/project.git" }},
		{name: "GitHub subpath", edit: func(r *Request) { r.RepositoryURL = "https://github.com/example/project/tree/main" }},
		{name: "URL credentials", edit: func(r *Request) { r.RepositoryURL = "https://user@github.com/example/project" }},
		{name: "URL query", edit: func(r *Request) { r.RepositoryURL = "https://github.com/example/project?token=secret" }},
		{name: "missing from", edit: func(r *Request) { r.From = " " }},
		{name: "revision option", edit: func(r *Request) { r.From = "--upload-pack=evil" }},
		{name: "revision newline", edit: func(r *Request) { r.To = "HEAD\n--help" }},
		{name: "unsupported format", edit: func(r *Request) { r.Format = "yaml" }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			request := Request{RepositoryURL: "https://github.com/example/project", From: "base", Format: "markdown"}
			tt.edit(&request)
			if _, err := Validate(request); err == nil {
				t.Fatal("Validate() error = nil, want validation error")
			}
		})
	}
}
