package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "emre",
	Short: "Emre - A project scaffolding CLI tool",
	Long:  `Emre is a CLI tool that scaffolds projects with templates for React, Polar.sh, and PocketBase with optional features.`,
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.AddCommand(createCmd)
}

