package generator

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPrepareProjectDirectoryCreatesMissingDirectory(t *testing.T) {
	projectPath := filepath.Join(t.TempDir(), "new-project")

	created, err := prepareProjectDirectory(projectPath)
	if err != nil {
		t.Fatalf("prepareProjectDirectory returned error: %v", err)
	}

	if !created {
		t.Fatalf("expected directory to be reported as created")
	}

	info, err := os.Stat(projectPath)
	if err != nil {
		t.Fatalf("expected directory to exist: %v", err)
	}

	if !info.IsDir() {
		t.Fatalf("expected %q to be a directory", projectPath)
	}
}

func TestPrepareProjectDirectoryRejectsNonEmptyDirectory(t *testing.T) {
	projectPath := filepath.Join(t.TempDir(), "existing-project")
	if err := os.MkdirAll(projectPath, 0755); err != nil {
		t.Fatalf("mkdir existing project: %v", err)
	}

	if err := os.WriteFile(filepath.Join(projectPath, "README.md"), []byte("busy"), 0644); err != nil {
		t.Fatalf("seed existing directory: %v", err)
	}

	created, err := prepareProjectDirectory(projectPath)
	if err == nil {
		t.Fatalf("expected an error for a non-empty directory")
	}

	if created {
		t.Fatalf("expected created=false for an existing directory")
	}
}

func TestAgentHookTemplatesExistAndWireStopChecks(t *testing.T) {
	tests := []struct {
		path     string
		contains []string
	}{
		{
			path: "templates/.claude/settings.json.tmpl",
			contains: []string{
				`"Stop"`,
				`"command": "bash .claude/scripts/stop-check.sh"`,
				`"timeout": 120`,
				`"statusMessage": "Running build, test & typecheck..."`,
			},
		},
		{
			path: "templates/.codex/hooks.json.tmpl",
			contains: []string{
				`"Stop"`,
				`"command": "bash \"$(git rev-parse --show-toplevel)/.claude/scripts/stop-check.sh\""`,
				`"timeout": 120`,
				`"statusMessage": "Running build, test & typecheck..."`,
			},
		},
		{
			path: "templates/.claude/scripts/stop-check.sh.tmpl",
			contains: []string{
				"cd \"$(dirname \"$0\")/../..\"",
				"go build ./...",
				"go test ./...",
				"npm run typecheck",
				`printf '{"decision":"block","reason":"%s"}\n' "$REASON"`,
				"echo '{}'",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			contentBytes, err := templatesFS.ReadFile(tt.path)
			if err != nil {
				t.Fatalf("read hook template: %v", err)
			}

			content := string(contentBytes)
			for _, expected := range tt.contains {
				if !strings.Contains(content, expected) {
					t.Fatalf("expected %s to contain %q", tt.path, expected)
				}
			}
		})
	}
}
