# Emre - Project Scaffolding CLI

A Go CLI tool that scaffolds a full-stack app with a PocketBase backend and a React Router frontend.

## Installation

```bash
go build -o emre
```

## Usage

Create a new project:

```bash
./emre create
```

Create with the currently supported template:

```bash
./emre create --template react
```

## Interactive Prompts

When creating a project, you'll be prompted for:

- Project name
- Module name / output directory
- Include email integration? (y/N)
- Include LLM integration? (y/N)
- Use simple auth (instead of fancy UI)? (y/N)

## Templates

- `react`: current full-stack scaffold. Generates a PocketBase server and a React Router UI.
- `pocketbase`: reserved for a future standalone scaffold.
- `polar`: reserved for a future standalone scaffold.

Unsupported templates fail fast with a clear error instead of silently generating the default app.

## Generated App

The generated project includes:

- `server/`: PocketBase application, migrations, and optional email / LLM packages
- `ui/`: React Router application with auth flow, home page, and settings page
- `Makefile`: common development commands for both apps

Post-create steps try to:

- initialize a git repository
- run `go mod tidy` in `server/`
- run `npm install` in `ui/`
- create an initial commit

If any of those steps fail, the scaffold still leaves the generated project in place and reports warnings.

## Optional Integrations

Email and LLM integrations are generated only when selected during setup.

- Email-related tests require env vars such as `EMAIL`, `EMAIL_PASSWORD`, `IMAP_HOST`, `IMAP_PORT`, `SMTP_HOST`, and `SMTP_PORT`.
- LLM-related tests use the API key that matches the selected model provider (`GEMINI_API_KEY`, `OPENAI_API_KEY`, or `ANTHROPIC_API_KEY`). Optional overrides can be provided with `LLM_TEST_CUSTOM_MODEL`.
- The UI can target a non-default PocketBase server via `VITE_POCKETBASE_URL`.

## Project Structure

```text
emre/
├── cmd/              # CLI commands
├── internal/         # Generator logic and embedded templates
├── main.go           # Entry point
├── go.mod
└── README.md
```

## Development

To rebuild after template changes:

```bash
go build -o emre
```
