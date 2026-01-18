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
	ModuleName    string // Go module name (e.g., "my-app")
	ProjectName   string // Display name for UI (e.g., "My App")
	IncludeEmail  bool
	IncludeLLM    bool
	SimpleFancyAuth bool // false = fancy, true = simple
}

func GenerateProject(config ProjectConfig) error {
	// Validate module name
	if err := utils.ValidateModuleName(config.ModuleName); err != nil {
		return err
	}

	// Create project directory using module name
	projectPath := config.ModuleName
	if err := os.MkdirAll(projectPath, 0755); err != nil {
		return fmt.Errorf("failed to create project directory: %w", err)
	}

	// Track success to determine if cleanup is needed
	var success bool
	defer func() {
		if !success {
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
	if err := runPostCreationSteps(projectPath); err != nil {
		return err
	}

	// Mark as successful - no cleanup needed
	success = true
	return nil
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

func runPostCreationSteps(projectPath string) error {
	absPath, err := filepath.Abs(projectPath)
	if err != nil {
		return fmt.Errorf("failed to get absolute path: %w", err)
	}

	// Initialize git repository
	fmt.Println("Initializing git repository...")
	if err := utils.RunCommand(absPath, "git", "init"); err != nil {
		return fmt.Errorf("failed to initialize git: %w", err)
	}

	// Run go mod tidy in server directory
	serverPath := filepath.Join(absPath, "server")
	if _, err := os.Stat(serverPath); err == nil {
		fmt.Println("Running go mod tidy in server directory...")
		if err := utils.RunCommand(serverPath, "go", "mod", "tidy"); err != nil {
			return fmt.Errorf("failed to run go mod tidy: %w", err)
		}
	}

	// Run npm install in ui directory
	uiPath := filepath.Join(absPath, "ui")
	if _, err := os.Stat(uiPath); err == nil {
		fmt.Println("Running npm install in ui directory...")
		if err := utils.RunCommand(uiPath, "npm", "install"); err != nil {
			return fmt.Errorf("failed to run npm install: %w", err)
		}
	}

	// Add all files to git
	fmt.Println("Adding files to git...")
	if err := utils.RunCommand(absPath, "git", "add", "."); err != nil {
		return fmt.Errorf("failed to add files to git: %w", err)
	}

	// Create initial commit
	fmt.Println("Creating initial commit...")
	if err := utils.RunCommand(absPath, "git", "commit", "-m", "Initial commit"); err != nil {
		return fmt.Errorf("failed to create initial commit: %w", err)
	}

	return nil
}

