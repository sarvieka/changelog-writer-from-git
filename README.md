# changelog-writer-from-git

A tool for generating changelogs from Git history.

## Project layout

- `internal/git`: Git history access
- `internal/parser`: commit parsing
- `internal/changelog`: changelog data and generation
- `internal/renderer`: changelog output formatting
- `tests`: integration and end-to-end tests
