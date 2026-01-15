package cli

import (
	"fmt"
	"os"
	"path/filepath"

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
