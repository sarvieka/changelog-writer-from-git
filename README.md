# Changelog Writer From Git

Changelog Writer From Git reads commit history from a Git repository and writes a changelog in Markdown or JSON. It groups Conventional Commit subjects into stable categories and retains breaking-change details, migration footers, and revert references.

<img width="1740" height="1654" alt="image" src="https://github.com/user-attachments/assets/d0d6b902-3126-4789-ba08-03e4795f1b51" />


## Features

- Reads a revision range from a local Git repository without changing its history.
- Parses Conventional Commit subjects, including scopes and breaking markers.
- Retrieves full commit messages so Stage 2 can extract footers.
- Groups commits into Features, Bug Fixes, Performance, Documentation, Refactoring, Tests, and Other Changes.
- Preserves unknown commit types and non-conventional subjects under Other Changes.
- Writes Markdown or structured JSON to a selected file.

## Tech stack

- Go 1.27.1 (the version declared in `go.mod`)
- Git command-line client
- Go standard library only; no third-party modules

Git must be installed and available as `git` on `PATH`.

## Installation

Clone the repository, then build the executable:

```sh
git clone https://github.com/sarvieka/changelog-writer-from-git.git
cd changelog-writer-from-git
go build -o changelog-writer .
```

Alternatively, run it directly with `go run .` from the project directory.

## CLI usage

```text
changelog-writer --from <revision> [--repo <path>] [--to <revision>] [--format markdown|json] [--output <path>]
```

| Flag | Required | Default | Description |
| --- | --- | --- | --- |
| `--repo` | No | Current directory | Local Git repository path |
| `--from` | Yes | — | Starting revision; excluded from the `from..to` range |
| `--to` | No | `HEAD` | Ending revision |
| `--format` | No | `markdown` | Output format: `markdown` or `json` |
| `--output` | No | `CHANGELOG.md` or `CHANGELOG.json` | Destination file, selected from the format |

Output paths are interpreted relative to the process's current directory. The CLI writes only the selected output file. Git commands run against the selected repository and do not alter its history or working tree.

### Examples

Generate a Markdown changelog from tag `v1.0.0` through `HEAD` for the current repository:

```sh
./changelog-writer --from v1.0.0
```

Generate JSON for another repository and revision range:

```sh
./changelog-writer --repo ../service --from v2.0.0 --to main --format json --output service-changelog.json
```

The equivalent development command is:

```sh
go run . --repo ../service --from v2.0.0 --to main --format markdown --output service-CHANGELOG.md
```

### Sample Markdown output

```markdown
# Changelog

## Features

- **feat(api)!:** add the new endpoint
  - **BREAKING CHANGE:** existing clients must update
  - **Migration:** run migrate-v2

## Bug Fixes

- **fix(parser):** handle empty input

## Other Changes

- **Reverts:** abc123def456
- Update contributor notes
```

### Sample JSON output

```json
{
  "Sections": [
    {
      "Name": "Features",
      "Commits": [
        {
          "Hash": "0123456789abcdef0123456789abcdef01234567",
          "Type": "feat",
          "Scope": "api",
          "Description": "add the new endpoint",
          "Conventional": true,
          "Breaking": true,
          "BreakingDetails": "existing clients must update",
          "RevertReferences": null,
          "MigrationFooters": [
            {
              "Token": "Migration",
              "Value": "run migrate-v2"
            }
          ]
        }
      ]
    }
  ]
}
```

## Project architecture

```text
main.go                 CLI entry point
internal/cli             Flags and pipeline orchestration
internal/git             Git log execution, record parsing and validation
internal/parser          Conventional Commit and footer parsing
internal/changelog       Category mapping and ordered changelog model
internal/renderer        Markdown and JSON rendering
```

The pipeline is `git log` extraction → record parsing and validation → full-message retrieval → Conventional Commit parsing → changelog grouping → rendering → output file. Package tests live beside their code in `*_test.go` files.

## Testing and checks

Run the test suite and static analysis:

```sh
go test ./...
go vet ./...
```

Format Go source files with:

```sh
gofmt -w main.go internal
```

## Web application

The web app is a React, Vite and TypeScript frontend with a Go HTTP API. The API accepts public GitHub repository URLs, clones each repository into a temporary directory, uses the same Go pipeline as the CLI and removes the checkout after the request. No GitHub credentials are required for public repositories.

### Backend setup

From the repository root, set the API's local configuration and start it:

```sh
export PORT=8080
export FRONTEND_ORIGIN=http://localhost:5174
go run ./backend
```

`backend/.env.example` lists the available settings, including `HOST=127.0.0.1`. `FRONTEND_ORIGIN` accepts a comma-separated list; the defaults include Vite ports 5173 and 5174 on `localhost` and `127.0.0.1`. Go does not load `.env` files automatically, so export the variables in your shell. The API listens on `http://localhost:8080` by default.

Endpoints:

- `GET /api/health` returns `{"status":"ok"}`.
- `POST /api/changelog` accepts `repository_url`, `from`, `to` and `format` in a JSON request body. It returns `{ "format": "markdown", "content": "..." }` or the corresponding JSON format response.

The API accepts only HTTPS GitHub owner/repository URLs, caps request bodies at 16 KiB and applies a two-minute processing timeout.

### Frontend setup

In another terminal:

```sh
cd frontend
cp .env.example .env.local
npm install
npm run dev
```

Vite serves the frontend at `http://localhost:5173`. Set `VITE_API_URL` in `frontend/.env.local` if the API uses a different address. For a production frontend build, run `npm run build`; this creates `frontend/dist/`.

### Web API request example

```sh
curl -X POST http://localhost:8080/api/changelog \
  -H 'Content-Type: application/json' \
  -d '{"repository_url":"https://github.com/owner/repository","from":"v1.0.0","to":"HEAD","format":"markdown"}'
```

## Before public deployment

The local application is not configured or deployed for public use. A public deployment should add request rate limiting and resource controls for large repository clones, then configure production origins, TLS, monitoring and operational cleanup policies.
