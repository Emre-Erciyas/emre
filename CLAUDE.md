# Emre - Project Context

## Project Structure

This repository is a Go CLI that scaffolds projects from embedded templates.

```
emre/
├── cmd/                  # Cobra CLI commands
├── internal/generator/   # Project generation logic
├── internal/utils/       # Shared command and module-name helpers
├── internal/generator/templates/
│   └── ...               # Embedded output templates
├── main.go               # CLI entry point
├── go.mod
└── README.md
```

## Development

- Run `go build -o emre` to rebuild the CLI locally.
- Template files use the `.tmpl` suffix and are rendered into generated projects without that suffix.
- The currently supported scaffold template is `react`.
- Optional email and LLM files are conditionally included by `internal/generator/generator.go`.

## Verification Process

- Run `go test ./...` after any generator or template change.
- When changing files under `internal/generator/templates/`, actually generate a project and test the generated output.
- Generate into a temporary directory so repo state stays clean.
- In the generated output, run the relevant checks for the affected area:
  - backend/template changes: `cd server && go test ./...`
  - frontend/template changes: `cd ui && npm run typecheck`
  - broad UI changes: also run `cd ui && npm run build`
- Report any generated-project warnings separately from test failures.

## Notes

- Keep `CLAUDE.md` and `AGENTS.md` aligned when the repo workflow changes.
