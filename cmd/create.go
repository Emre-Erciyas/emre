package cmd

import (
	"bufio"
	"emre/internal/generator"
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

	// Interactive prompts for features
	projectName := promptString(reader, "Project name")
	includeEmail := promptYesNoWithReader(reader, "Include email integration?")
	includeLLM := promptYesNoWithReader(reader, "Include LLM integration?")
	simpleAuth := promptYesNoWithReader(reader, "Use simple auth (instead of fancy UI)?")

	config := generator.ProjectConfig{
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