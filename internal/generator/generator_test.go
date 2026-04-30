package generator

import (
	"encoding/json"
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

func TestSimpleAuthScaffoldUsesUnifiedLoginAndOmitsFancyAssets(t *testing.T) {
	projectPath := renderTemplateProject(t, ProjectConfig{
		ModuleName:      "test-app",
		ProjectName:     "Test App",
		SimpleFancyAuth: true,
	})

	assertFileExists(t, projectPath, "ui/app/components/ui/login.tsx")
	assertFileDoesNotExist(t, projectPath, "ui/app/components/ui/login_simple.tsx")
	assertFileDoesNotExist(t, projectPath, "ui/app/components/ui/animated-hero.tsx")
	assertFileDoesNotExist(t, projectPath, "ui/app/components/ui/shimmer_button.tsx")
	assertFileDoesNotExist(t, projectPath, "ui/app/components/ui/spotlight_card.tsx")

	authRoute := readGeneratedFile(t, projectPath, "ui/app/routes/auth.tsx")
	assertContains(t, authRoute, "import LoginPage from '@/components/ui/login';")
	assertDoesNotContain(t, authRoute, "login_simple")

	loginComponent := readGeneratedFile(t, projectPath, "ui/app/components/ui/login.tsx")
	assertContains(t, loginComponent, "Sign in to your account")
	assertDoesNotContain(t, loginComponent, "GlowCard")
	assertDoesNotContain(t, loginComponent, "ImageBackground")

	dependencies, devDependencies := readPackageDependencies(t, projectPath)
	assertDependencyMissing(t, dependencies, "framer-motion")
	assertDependencyMissing(t, devDependencies, "tw-animate-css")
	assertDependencyPresent(t, dependencies, "lucide-react")
}

func TestFancyAuthScaffoldKeepsFancyAssetsAndDependencies(t *testing.T) {
	projectPath := renderTemplateProject(t, ProjectConfig{
		ModuleName:  "test-app",
		ProjectName: "Test App",
	})

	assertFileExists(t, projectPath, "ui/app/components/ui/login.tsx")
	assertFileDoesNotExist(t, projectPath, "ui/app/components/ui/login_simple.tsx")
	assertFileExists(t, projectPath, "ui/app/components/ui/animated-hero.tsx")
	assertFileExists(t, projectPath, "ui/app/components/ui/shimmer_button.tsx")
	assertFileExists(t, projectPath, "ui/app/components/ui/spotlight_card.tsx")

	authRoute := readGeneratedFile(t, projectPath, "ui/app/routes/auth.tsx")
	assertContains(t, authRoute, "import LoginPage from '@/components/ui/login';")
	assertDoesNotContain(t, authRoute, "login_simple")

	loginComponent := readGeneratedFile(t, projectPath, "ui/app/components/ui/login.tsx")
	assertContains(t, loginComponent, "GlowCard")
	assertContains(t, loginComponent, "ImageBackground")
	assertDoesNotContain(t, loginComponent, "Sign in to your account")

	dependencies, devDependencies := readPackageDependencies(t, projectPath)
	assertDependencyPresent(t, dependencies, "framer-motion")
	assertDependencyPresent(t, devDependencies, "tw-animate-css")
}

func renderTemplateProject(t *testing.T, config ProjectConfig) string {
	t.Helper()

	projectPath := filepath.Join(t.TempDir(), "project")
	if err := os.MkdirAll(projectPath, 0755); err != nil {
		t.Fatalf("create project directory: %v", err)
	}

	if err := copyTemplateDir("templates", projectPath, config); err != nil {
		t.Fatalf("copy templates: %v", err)
	}

	return projectPath
}

func readGeneratedFile(t *testing.T, projectPath, path string) string {
	t.Helper()

	content, err := os.ReadFile(filepath.Join(projectPath, path))
	if err != nil {
		t.Fatalf("read generated file %s: %v", path, err)
	}

	return string(content)
}

func readPackageDependencies(t *testing.T, projectPath string) (map[string]string, map[string]string) {
	t.Helper()

	content := readGeneratedFile(t, projectPath, "ui/package.json")
	var packageJSON struct {
		Dependencies    map[string]string `json:"dependencies"`
		DevDependencies map[string]string `json:"devDependencies"`
	}
	if err := json.Unmarshal([]byte(content), &packageJSON); err != nil {
		t.Fatalf("parse generated package.json: %v\n%s", err, content)
	}

	return packageJSON.Dependencies, packageJSON.DevDependencies
}

func assertFileExists(t *testing.T, projectPath, path string) {
	t.Helper()

	if _, err := os.Stat(filepath.Join(projectPath, path)); err != nil {
		t.Fatalf("expected %s to exist: %v", path, err)
	}
}

func assertFileDoesNotExist(t *testing.T, projectPath, path string) {
	t.Helper()

	if _, err := os.Stat(filepath.Join(projectPath, path)); err == nil {
		t.Fatalf("expected %s to be omitted", path)
	} else if !os.IsNotExist(err) {
		t.Fatalf("inspect omitted file %s: %v", path, err)
	}
}

func assertContains(t *testing.T, content, expected string) {
	t.Helper()

	if !strings.Contains(content, expected) {
		t.Fatalf("expected content to contain %q", expected)
	}
}

func assertDoesNotContain(t *testing.T, content, unexpected string) {
	t.Helper()

	if strings.Contains(content, unexpected) {
		t.Fatalf("expected content not to contain %q", unexpected)
	}
}

func assertDependencyPresent(t *testing.T, dependencies map[string]string, name string) {
	t.Helper()

	if _, ok := dependencies[name]; !ok {
		t.Fatalf("expected dependency %q to be present", name)
	}
}

func assertDependencyMissing(t *testing.T, dependencies map[string]string, name string) {
	t.Helper()

	if _, ok := dependencies[name]; ok {
		t.Fatalf("expected dependency %q to be omitted", name)
	}
}
