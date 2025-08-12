package create

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/go-logr/logr"
	"github.com/spf13/cobra"
)

func NewStarterCommand(log logr.Logger) *cobra.Command {
	var projectName string

	cmd := &cobra.Command{
		Use:   "starter [project-type]",
		Short: "Create a new starter project",
		Long:  "Create a new starter project with the specified type and name.\n\nSupported project types: java, python, go, nodejs",
		Args:  cobra.ExactArgs(1),
		PreRunE: func(cmd *cobra.Command, args []string) error {
			if projectName == "" {
				return fmt.Errorf("project name is required. Use --name flag")
			}

			projectType := args[0]
			validTypes := []string{"java", "python", "go", "nodejs"}
			for _, validType := range validTypes {
				if projectType == validType {
					return nil
				}
			}
			return fmt.Errorf("unsupported project type: %s. Supported types: %v", projectType, validTypes)
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			projectType := args[0]
			return createStarterProject(log, projectType, projectName)
		},
	}

	cmd.Flags().StringVar(&projectName, "name", "", "Name of the project to create")
	cmd.MarkFlagRequired("name")

	return cmd
}

func createStarterProject(log logr.Logger, projectType, projectName string) error {
	log.Info("Creating starter project", "type", projectType, "name", projectName)

	// Get the path to the starter template zip file
	zipPath := getStarterZipPath(projectType)
	if zipPath == "" {
		return fmt.Errorf("starter template not found for type: %s", projectType)
	}

	// Check if the zip file exists
	if _, err := os.Stat(zipPath); os.IsNotExist(err) {
		return fmt.Errorf("starter template file not found: %s", zipPath)
	}

	// Create the project directory
	if err := os.MkdirAll(projectName, 0755); err != nil {
		return fmt.Errorf("failed to create project directory: %w", err)
	}

	// Extract the zip file
	if err := extractZip(zipPath, projectName); err != nil {
		return fmt.Errorf("failed to extract starter template: %w", err)
	}

	// Update project-specific files with the project name
	if err := customizeProject(projectName, projectType); err != nil {
		return fmt.Errorf("failed to customize project: %w", err)
	}

	log.Info("Successfully created starter project", "path", projectName)
	return nil
}

func getStarterZipPath(projectType string) string {
	// Get the current working directory (where the kantra binary is)
	execPath, err := os.Executable()
	if err != nil {
		return ""
	}

	// Look for starter templates in the same directory as the binary
	execDir := filepath.Dir(execPath)

	// Also check in a 'starters' subdirectory
	startersDir := filepath.Join(execDir, "starters")

	// Check multiple possible locations
	possiblePaths := []string{
		filepath.Join(execDir, fmt.Sprintf("starter-%s.zip", projectType)),
		filepath.Join(startersDir, fmt.Sprintf("starter-%s.zip", projectType)),
		filepath.Join("starters", fmt.Sprintf("starter-%s.zip", projectType)),
		filepath.Join("cmd", "create", "starters", fmt.Sprintf("starter-%s.zip", projectType)),
	}

	for _, path := range possiblePaths {
		if _, err := os.Stat(path); err == nil {
			return path
		}
	}

	return ""
}

func extractZip(zipPath, destDir string) error {
	reader, err := zip.OpenReader(zipPath)
	if err != nil {
		return err
	}
	defer reader.Close()

	for _, file := range reader.File {
		// Create the file path
		filePath := filepath.Join(destDir, file.Name)

		// Create directories if needed
		if file.FileInfo().IsDir() {
			if err := os.MkdirAll(filePath, file.Mode()); err != nil {
				return err
			}
			continue
		}

		// Create the file
		if err := os.MkdirAll(filepath.Dir(filePath), 0755); err != nil {
			return err
		}

		// Open the file in the zip
		sourceFile, err := file.Open()
		if err != nil {
			return err
		}
		defer sourceFile.Close()

		// Create the destination file
		destFile, err := os.OpenFile(filePath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, file.Mode())
		if err != nil {
			return err
		}
		defer destFile.Close()

		// Copy the file content
		if _, err := io.Copy(destFile, sourceFile); err != nil {
			return err
		}
	}

	return nil
}

func customizeProject(projectName, projectType string) error {
	// Read and update README.md
	readmePath := filepath.Join(projectName, "README.md")
	if _, err := os.Stat(readmePath); err == nil {
		content, err := os.ReadFile(readmePath)
		if err != nil {
			return err
		}

		// Replace placeholder with actual project name
		updatedContent := strings.ReplaceAll(string(content), "{{PROJECT_NAME}}", projectName)
		updatedContent = strings.ReplaceAll(updatedContent, "{{PROJECT_TYPE}}", projectType)

		if err := os.WriteFile(readmePath, []byte(updatedContent), 0644); err != nil {
			return err
		}
	}

	// Update ruleset.yaml
	rulesetPath := filepath.Join(projectName, "ruleset.yaml")
	if _, err := os.Stat(rulesetPath); err == nil {
		content, err := os.ReadFile(rulesetPath)
		if err != nil {
			return err
		}

		updatedContent := strings.ReplaceAll(string(content), "{{PROJECT_NAME}}", projectName)
		updatedContent = strings.ReplaceAll(updatedContent, "{{PROJECT_TYPE}}", projectType)

		if err := os.WriteFile(rulesetPath, []byte(updatedContent), 0644); err != nil {
			return err
		}
	}

	// Update rules.yaml
	rulesPath := filepath.Join(projectName, "rules.yaml")
	if _, err := os.Stat(rulesPath); err == nil {
		content, err := os.ReadFile(rulesPath)
		if err != nil {
			return err
		}

		updatedContent := strings.ReplaceAll(string(content), "{{PROJECT_NAME}}", projectName)
		updatedContent = strings.ReplaceAll(updatedContent, "{{PROJECT_TYPE}}", projectType)

		if err := os.WriteFile(rulesPath, []byte(updatedContent), 0644); err != nil {
			return err
		}
	}

	// Update rules-test.yaml
	rulesTestPath := filepath.Join(projectName, "rules-test.yaml")
	if _, err := os.Stat(rulesTestPath); err == nil {
		content, err := os.ReadFile(rulesTestPath)
		if err != nil {
			return err
		}

		updatedContent := strings.ReplaceAll(string(content), "{{PROJECT_NAME}}", projectName)
		updatedContent = strings.ReplaceAll(updatedContent, "{{PROJECT_TYPE}}", projectType)

		if err := os.WriteFile(rulesTestPath, []byte(updatedContent), 0644); err != nil {
			return err
		}
	}

	return nil
}
