# Emre - Project Scaffolding CLI

A Go CLI tool that scaffolds projects with templates for React, Polar.sh, and PocketBase with optional features.

## Installation

```bash
go build -o emre
```

## Usage

Create a new project:

```bash
./emre create myapp
```

Create with specific template:

```bash
./emre create myapp --template react
./emre create myapp --template pocketbase
./emre create myapp --template polar
```

### Interactive Prompts

When creating a project, you'll be prompted for:
- Include email integration? (y/N)
- Include LLM integration? (y/N)
- Use simple auth (instead of fancy UI)? (y/N)

## Templates

- **React**: Base React app with optional auth and Polar.sh integration
- **PocketBase**: Go backend with PocketBase
- **Polar**: Node.js server with Polar.sh webhook integration

## Project Structure

```
emre/
├── cmd/              # CLI commands
├── templates/        # Embedded templates
├── internal/         # Generator logic
└── main.go          # Entry point
```

## Template Variables

All templates support the following variables:
- `{{.ProjectName}}` - Your project name

## Development

To rebuild after template changes:

```bash
go build -o emre
```

