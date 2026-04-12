package generator

import (
	"os"
	"path/filepath"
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
