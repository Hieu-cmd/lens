package cli

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/Hieu-cmd/lens/internal/config"
	"github.com/spf13/cobra"
)

var configCmd = &cobra.Command{
	Use:   "config",
	Short: "Configuration management",
}

var configInitCmd = &cobra.Command{
	Use:   "init",
	Short: "Create config file with defaults",
	RunE: func(cmd *cobra.Command, args []string) error {
		force, _ := cmd.Flags().GetBool("force")

		configPath, err := config.GetConfigPath()
		if err != nil {
			return fmt.Errorf("failed to get config path: %w", err)
		}

		// Check if exists
		if _, err := os.Stat(configPath); err == nil && !force {
			return fmt.Errorf("config file already exists at %s (use --force to overwrite)", configPath)
		}

		// Ensure directory exists
		if err := os.MkdirAll(filepath.Dir(configPath), 0755); err != nil {
			return fmt.Errorf("failed to create config directory: %w", err)
		}

		// Write config
		content := config.GetDefaultConfigContent()
		if err := os.WriteFile(configPath, []byte(content), 0644); err != nil {
			return fmt.Errorf("failed to write config: %w", err)
		}

		fmt.Printf("Config created at %s\n", configPath)

		// Setup swappy config for early_exit
		if err := setupSwappyConfig(); err != nil {
			fmt.Fprintf(os.Stderr, "warning: failed to setup swappy config: %v\n", err)
		}

		return nil
	},
}

var configShowCmd = &cobra.Command{
	Use:   "show",
	Short: "Display current configuration",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load()
		if err != nil {
			return err
		}

		fmt.Printf("Capture Directory: %s\n", cfg.Capture.Directory)
		fmt.Printf("Pattern: %s\n", cfg.Capture.Pattern)
		fmt.Printf("Format: %s\n", cfg.Capture.Format)
		fmt.Printf("Show Cursor: %v\n", cfg.Capture.ShowCursor)
		fmt.Printf("Storage Selected: %s\n", cfg.Storage.Selected)
		if cfg.Storage.Selected == "s3" {
			fmt.Printf("S3 Bucket: %s\n", cfg.Provider.S3.Bucket)
			fmt.Printf("S3 Region: %s\n", cfg.Provider.S3.Region)
		}
		return nil
	},
}

func init() {
	rootCmd.AddCommand(configCmd)
	configCmd.AddCommand(configInitCmd)
	configCmd.AddCommand(configShowCmd)

	configInitCmd.Flags().BoolP("force", "f", false, "Overwrite existing config")
}

// setupSwappyConfig ensures swappy has early_exit=true config
func setupSwappyConfig() error {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("failed to get home directory: %w", err)
	}

	swappyConfigPath := filepath.Join(homeDir, ".config", "swappy", "config")
	swappyConfigDir := filepath.Dir(swappyConfigPath)

	// Check if swappy config exists
	if _, err := os.Stat(swappyConfigPath); os.IsNotExist(err) {
		// Create new config file
		if err := os.MkdirAll(swappyConfigDir, 0755); err != nil {
			return fmt.Errorf("failed to create swappy config directory: %w", err)
		}

		content := "[Default]\nearly_exit=true\n"
		if err := os.WriteFile(swappyConfigPath, []byte(content), 0644); err != nil {
			return fmt.Errorf("failed to write swappy config: %w", err)
		}
		fmt.Printf("Swappy config created at %s\n", swappyConfigPath)
	} else if err == nil {
		// File exists, update early_exit setting
		if err := updateSwappyEarlyExit(swappyConfigPath); err != nil {
			return err
		}
		fmt.Printf("Swappy config updated at %s\n", swappyConfigPath)
	} else {
		return fmt.Errorf("failed to check swappy config: %w", err)
	}

	return nil
}

// updateSwappyEarlyExit updates or adds early_exit=true in existing swappy config
func updateSwappyEarlyExit(configPath string) error {
	file, err := os.Open(configPath)
	if err != nil {
		return fmt.Errorf("failed to open swappy config: %w", err)
	}
	defer file.Close()

	var lines []string
	hasDefault := false
	hasEarlyExit := false
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := scanner.Text()
		trimmed := strings.TrimSpace(line)

		if trimmed == "[Default]" {
			hasDefault = true
		}

		// Check if early_exit line exists and update it
		if strings.HasPrefix(trimmed, "early_exit") {
			lines = append(lines, "early_exit=true")
			hasEarlyExit = true
			continue
		}

		lines = append(lines, line)
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("failed to read swappy config: %w", err)
	}

	// If no [Default] section, add it with early_exit
	if !hasDefault {
		lines = append([]string{"[Default]", "early_exit=true", ""}, lines...)
	} else if !hasEarlyExit {
		// [Default] exists but no early_exit, add it after [Default]
		var newLines []string
		for _, line := range lines {
			newLines = append(newLines, line)
			if strings.TrimSpace(line) == "[Default]" {
				newLines = append(newLines, "early_exit=true")
			}
		}
		lines = newLines
	}

	// Write back
	content := strings.Join(lines, "\n")
	if !strings.HasSuffix(content, "\n") {
		content += "\n"
	}

	if err := os.WriteFile(configPath, []byte(content), 0644); err != nil {
		return fmt.Errorf("failed to write swappy config: %w", err)
	}

	return nil
}
