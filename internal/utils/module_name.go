package utils

import (
	"fmt"
	"regexp"
	"strings"
)

// ValidateModuleName checks if the module name follows Go module naming conventions
func ValidateModuleName(name string) error {
	if name == "" {
		return fmt.Errorf("module name cannot be empty")
	}

	// Go module names should be lowercase, and can contain letters, numbers, hyphens, and underscores
	// They cannot start with a hyphen or underscore
	validPattern := regexp.MustCompile(`^[a-z0-9][a-z0-9\-_]*$`)
	if !validPattern.MatchString(name) {
		return fmt.Errorf("invalid module name: must be lowercase, start with a letter or number, and contain only letters, numbers, hyphens, and underscores")
	}

	// Check for invalid characters that would cause issues
	if strings.Contains(name, " ") {
		return fmt.Errorf("module name cannot contain spaces")
	}
	if strings.Contains(name, "'") || strings.Contains(name, "\"") {
		return fmt.Errorf("module name cannot contain quotes")
	}

	return nil
}

// SuggestModuleName converts a project name into a valid module name
func SuggestModuleName(projectName string) string {
	// Convert to lowercase
	suggested := strings.ToLower(projectName)

	// Replace spaces with underscores
	suggested = strings.ReplaceAll(suggested, " ", "_")

	// Remove invalid characters (keep only letters, numbers, hyphens, underscores)
	reg := regexp.MustCompile(`[^a-z0-9\-_]`)
	suggested = reg.ReplaceAllString(suggested, "")

	// Remove leading/trailing hyphens or underscores
	suggested = strings.Trim(suggested, "-_")

	// If empty after cleaning, provide a default
	if suggested == "" {
		suggested = "my_app"
	}

	return suggested
}
