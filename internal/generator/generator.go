package generator

import (
	"embed"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"text/template"

	"emre/internal/utils"
)

//go:embed templates/**/* templates/*
var templatesFS embed.FS

type ProjectConfig struct {
	ModuleName      string // Go module name (e.g., "my-app")
	ProjectName     string // Display name for UI (e.g., "My App")
	IncludeEmail    bool
	IncludeLLM      bool
	SimpleFancyAuth bool // false = fancy, true = simple
}

func GenerateProject(config ProjectConfig) error {
	// Validate module name
	if err := utils.ValidateModuleName(config.ModuleName); err != nil {
		return err
	}

	// Create project directory using module name
	projectPath := config.ModuleName
	createdProjectDir, err := prepareProjectDirectory(projectPath)
	if err != nil {
		return err
	}

	// Track success to determine if cleanup is needed
	var success bool
	defer func() {
		if !success && createdProjectDir {
			// Clean up the project directory if an error occurred
			fmt.Printf("Cleaning up project directory due to error...\n")
			if err := os.RemoveAll(projectPath); err != nil {
				fmt.Printf("Warning: failed to clean up project directory: %v\n", err)
			}
		}
	}()

	if err := copyTemplateDir("templates", projectPath, config); err != nil {
		return err
	}

	// Run post-creation steps
	warnings, err := runPostCreationSteps(projectPath)
	if err != nil {
		return err
	}
	printWarnings(warnings)

	// Mark as successful - no cleanup needed
	success = true
	return nil
}

func prepareProjectDirectory(projectPath string) (bool, error) {
	info, err := os.Stat(projectPath)
	if err != nil {
		if os.IsNotExist(err) {
			if err := os.MkdirAll(projectPath, 0755); err != nil {
				return false, fmt.Errorf("failed to create project directory: %w", err)
			}
			return true, nil
		}

		return false, fmt.Errorf("failed to inspect project directory: %w", err)
	}

	if !info.IsDir() {
		return false, fmt.Errorf("project path %q already exists and is not a directory", projectPath)
	}

	entries, err := os.ReadDir(projectPath)
	if err != nil {
		return false, fmt.Errorf("failed to inspect project directory contents: %w", err)
	}

	if len(entries) > 0 {
		return false, fmt.Errorf("project directory %q already exists and is not empty", projectPath)
	}

	return false, nil
}

func copyTemplateDir(templateDir, destPath string, config ProjectConfig) error {
	entries, err := templatesFS.ReadDir(templateDir)
	if err != nil {
		return fmt.Errorf("failed to read template directory %s: %w", templateDir, err)
	}

	for _, entry := range entries {
		srcPath := filepath.Join(templateDir, entry.Name())

		// Skip directories based on config
		if entry.IsDir() {
			// Skip email package if not included
			if strings.Contains(srcPath, "pkg/email") && !config.IncludeEmail {
				continue
			}
			// Skip llm package if not included
			if strings.Contains(srcPath, "pkg/llm") && !config.IncludeLLM {
				continue
			}
			// Skip extract_xml utils if LLM is not included
			if strings.Contains(srcPath, "internal/utils") && !config.IncludeLLM {
				continue
			}
			// Skip fancy UI components if simple auth is selected
			if config.SimpleFancyAuth && strings.Contains(srcPath, "components/ui") {
				// Check if this is one of the fancy components
				if strings.Contains(srcPath, "animated-hero") ||
					strings.Contains(srcPath, "shimmer_button") ||
					strings.Contains(srcPath, "spotlight_card") {
					continue
				}
			}

			// Recursively copy subdirectories
			destSubPath := filepath.Join(destPath, entry.Name())
			if err := os.MkdirAll(destSubPath, 0755); err != nil {
				return err
			}
			if err := copyTemplateDir(srcPath, destSubPath, config); err != nil {
				return err
			}
		} else {
			// Skip files based on config
			if strings.Contains(srcPath, "pkg/email") && !config.IncludeEmail {
				continue
			}
			if strings.Contains(srcPath, "pkg/llm") && !config.IncludeLLM {
				continue
			}
			if strings.Contains(srcPath, "internal/utils/extract_xml") && !config.IncludeLLM {
				continue
			}
			if strings.Contains(srcPath, "constants/models.ts") && !config.IncludeLLM {
				continue
			}
			// Skip fancy UI components if simple auth is selected
			if config.SimpleFancyAuth {
				if strings.Contains(srcPath, "animated-hero.tsx") ||
					strings.Contains(srcPath, "components/ui/login.tsx") ||
					strings.Contains(srcPath, "shimmer_button.tsx") ||
					strings.Contains(srcPath, "spotlight_card.tsx") {
					continue
				}
			}

			// Process template file
			if err := processTemplateFile(srcPath, destPath, config); err != nil {
				return err
			}
		}
	}

	return nil
}

func processTemplateFile(srcPath, destPath string, config ProjectConfig) error {
	// Read template file
	content, err := templatesFS.ReadFile(srcPath)
	if err != nil {
		return fmt.Errorf("failed to read template file %s: %w", srcPath, err)
	}

	// Parse and execute template
	tmpl, err := template.New("file").Parse(string(content))
	if err != nil {
		return fmt.Errorf("failed to parse template %s: %w", srcPath, err)
	}

	// Determine output filename (remove .tmpl extension if present)
	filename := filepath.Base(srcPath)
	filename = strings.TrimSuffix(filename, ".tmpl")
	outputPath := filepath.Join(destPath, filename)

	// Create output file
	outFile, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("failed to create output file %s: %w", outputPath, err)
	}
	defer outFile.Close()

	// Execute template with config data
	if err := tmpl.Execute(outFile, config); err != nil {
		return fmt.Errorf("failed to execute template %s: %w", srcPath, err)
	}

	return nil
}

func runPostCreationSteps(projectPath string) ([]string, error) {
	absPath, err := filepath.Abs(projectPath)
	if err != nil {
		return nil, fmt.Errorf("failed to get absolute path: %w", err)
	}

	var warnings []string

	// Initialize git repository
	fmt.Println("Initializing git repository...")
	gitInitialized := true
	if err := utils.RunCommand(absPath, "git", "init"); err != nil {
		gitInitialized = false
		warnings = append(warnings, fmt.Sprintf("git init failed: %v", err))
	}

	// Run go mod tidy in server directory
	serverPath := filepath.Join(absPath, "server")
	if _, err := os.Stat(serverPath); err == nil {
		fmt.Println("Running go mod tidy in server directory...")
		if err := utils.RunCommand(serverPath, "go", "mod", "tidy"); err != nil {
			warnings = append(warnings, fmt.Sprintf("go mod tidy failed: %v", err))
		}
	}

	// Run npm install in ui directory
	uiPath := filepath.Join(absPath, "ui")
	if _, err := os.Stat(uiPath); err == nil {
		fmt.Println("Running npm install in ui directory...")
		if err := utils.RunCommand(uiPath, "npm", "install"); err != nil {
			warnings = append(warnings, fmt.Sprintf("npm install failed: %v", err))
		}
	}

	if gitInitialized {
		// Add all files to git
		fmt.Println("Adding files to git...")
		if err := utils.RunCommand(absPath, "git", "add", "."); err != nil {
			warnings = append(warnings, fmt.Sprintf("git add failed: %v", err))
		} else {
			// Create initial commit
			fmt.Println("Creating initial commit...")
			if err := utils.RunCommand(absPath, "git", "commit", "-m", "Initial commit"); err != nil {
				warnings = append(warnings, fmt.Sprintf("git commit failed: %v", err))
			}
		}
	}

	return warnings, nil
}

func printWarnings(warnings []string) {
	if len(warnings) == 0 {
		return
	}

	fmt.Println("Project created with warnings:")
	for _, warning := range warnings {
		fmt.Printf("  - %s\n", warning)
	}
}
