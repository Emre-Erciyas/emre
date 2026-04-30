package cmd

import (
	"bufio"
	"fmt"
	"strings"

	"github.com/Emre-Erciyas/emre/internal/generator"
	"github.com/Emre-Erciyas/emre/internal/utils"
	"github.com/spf13/cobra"
)

var templateFlag string

var createCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a new project from a template",
	Long:  `Create a new project through an interactive setup flow.`,
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := validateTemplateFlag(templateFlag); err != nil {
			return err
		}

		// Create a single reader for all prompts
		reader := bufio.NewReader(cmd.InOrStdin())

		// Interactive prompts for project details
		projectName := promptString(reader, "Project name (display name, e.g., \"PDF Converter\")")
		if projectName == "" {
			return fmt.Errorf("project name cannot be empty")
		}

		// Suggest a valid module name based on the project name
		suggestedModule := utils.SuggestModuleName(projectName)
		fmt.Printf("? Module name (for Go, suggested: %s): ", suggestedModule)
		moduleNameInput, err := reader.ReadString('\n')
		if err != nil {
			return fmt.Errorf("error reading module name: %w", err)
		}
		moduleNameInput = strings.TrimSpace(moduleNameInput)

		// Use suggested name if user just pressed enter
		moduleName := moduleNameInput
		if moduleName == "" {
			moduleName = suggestedModule
		}

		// Validate module name
		if err := utils.ValidateModuleName(moduleName); err != nil {
			return err
		}

		includeEmail := promptYesNoWithReader(reader, "Include email integration?")
		includeLLM := promptYesNoWithReader(reader, "Include LLM integration?")
		simpleAuth := promptYesNoWithReader(reader, "Use simple auth (instead of fancy UI)?")

		config := generator.ProjectConfig{
			ModuleName:      moduleName,
			ProjectName:     projectName,
			IncludeEmail:    includeEmail,
			IncludeLLM:      includeLLM,
			SimpleFancyAuth: simpleAuth,
		}

		if err := generator.GenerateProject(config); err != nil {
			return fmt.Errorf("error creating project: %w", err)
		}

		fmt.Println("✓ Project created!")
		return nil
	},
}

func init() {
	createCmd.Flags().StringVarP(&templateFlag, "template", "t", "react", "Template to use (only react is currently implemented; pocketbase and polar are reserved for future use)")
}

func validateTemplateFlag(templateName string) error {
	switch templateName {
	case "", "react":
		return nil
	case "pocketbase", "polar":
		return fmt.Errorf("template %q is not implemented yet; only \"react\" is currently available", templateName)
	default:
		return fmt.Errorf("unsupported template %q; available values are react, pocketbase, polar", templateName)
	}
}

func promptYesNoWithReader(reader *bufio.Reader, question string) bool {
	fmt.Printf("? %s (y/N): ", question)

	response, err := reader.ReadString('\n')
	if err != nil {
		return false
	}

	response = strings.TrimSpace(strings.ToLower(response))
	return response == "y" || response == "yes"
}

func promptString(reader *bufio.Reader, question string) string {
	fmt.Printf("? %s: ", question)
	response, err := reader.ReadString('\n')
	if err != nil {
		return ""
	}

	response = strings.TrimSpace(response)
	return response
}
