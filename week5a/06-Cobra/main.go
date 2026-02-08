package main

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

func main() {
	// --- GLOBAL STATE (Flags) ---
	var verbose bool
	var user string
	var forceDelete bool

	// --- 1. ROOT COMMAND ---
	var rootCmd = &cobra.Command{
		Use:   "lab",
		Short: "CSCI-541 Lab Manager",
		Long:  `A professional CLI tool demonstrating Cobra command structures and OS interaction.`,
		PersistentPreRun: func(cmd *cobra.Command, args []string) {
			if verbose {
				fmt.Println(">>> DEBUG: Command invoked by", user)
			}
		},
	}

	// Define Global Flags
	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "Enable debug logging")
	rootCmd.PersistentFlags().StringVarP(&user, "user", "u", os.Getenv("USER"), "Target user name")

	// --- 2. PROJECT COMMAND (Parent) ---
	var projectCmd = &cobra.Command{
		Use:   "project",
		Short: "Manage lab project directories",
	}

	// --- 3. CREATE COMMAND (Child of Project) ---
	var createCmd = &cobra.Command{
		Use:   "create [name]",
		Short: "Initialize a new project folder with a main.go",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			projectName := args[0]
			if strings.Contains(projectName, " ") {
				return errors.New("project name cannot contain spaces")
			}

			// Actual Work: File System
			err := os.Mkdir(projectName, 0755)
			if err != nil {
				return fmt.Errorf("could not create directory: %w", err)
			}

			filePath := fmt.Sprintf("%s/main.go", projectName)
			content := []byte("package main\n\nfunc main() {\n\tprintln(\"Hello from " + projectName + "!\")\n}\n")
			err = os.WriteFile(filePath, content, 0644)
			if err != nil {
				return fmt.Errorf("could not create file: %w", err)
			}

			fmt.Printf("🚀 Project '%s' created successfully.\n", projectName)
			return nil
		},
	}

	// --- 4. CLEANUP COMMAND ---
	var cleanupCmd = &cobra.Command{
		Use:   "cleanup [name]",
		Short: "Permanently delete a project folder",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			projectName := args[0]

			if !forceDelete {
				return fmt.Errorf("SAFETY TRIGGER: You must use --force to delete '%s'", projectName)
			}

			err := os.RemoveAll(projectName)
			if err != nil {
				return fmt.Errorf("failed to delete: %w", err)
			}

			fmt.Printf("🗑️  Project '%s' has been purged.\n", projectName)
			return nil
		},
	}
	// Local flag for cleanup only
	cleanupCmd.Flags().BoolVar(&forceDelete, "force", false, "Confirm destructive deletion")

	// --- 5. ASSEMBLE & EXECUTE ---
	projectCmd.AddCommand(createCmd)
	rootCmd.AddCommand(projectCmd, cleanupCmd)

	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}
