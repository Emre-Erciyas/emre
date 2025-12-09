package cmd

import (
	"bufio"
	"emre/internal/generator"
	"emre/internal/utils"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

var templateFlag string

var createCmd = &cobra.Command{
	Use:   "create [project-name]",
	Short: "Create a new project from a template",
	Long:  `Create a new project with the specified template and optional features.`,
	Args:  cobra.NoArgs,
	Run: func(cmd *cobra.Command, args []string) {
		
		
		// Create a single reader for all prompts
		reader := bufio.NewReader(os.Stdin)

	// Interactive prompts for project details
	projectName := promptString(reader, "Project name (display name, e.g., \"King's Crown\")")

	// Suggest a valid module name based on the project name
	suggestedModule := utils.SuggestModuleName(projectName)
	fmt.Printf("? Module name (for Go, suggested: %s): ", suggestedModule)
	moduleNameInput, err := reader.ReadString('\n')
	if err != nil {
		fmt.Printf("Error reading input: %v\n", err)
		os.Exit(1)
	}
	moduleNameInput = strings.TrimSpace(moduleNameInput)

	// Use suggested name if user just pressed enter
	moduleName := moduleNameInput
	if moduleName == "" {
		moduleName = suggestedModule
	}

	// Validate module name
	if err := utils.ValidateModuleName(moduleName); err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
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
			fmt.Printf("Error creating project: %v\n", err)
			os.Exit(1)
		}

		fmt.Println("✓ Project created!")
	},
}

func init() {
	createCmd.Flags().StringVarP(&templateFlag, "template", "t", "react", "Template to use (react, pocketbase, polar)")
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