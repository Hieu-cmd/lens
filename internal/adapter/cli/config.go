package cli

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"

	"github.com/Hieu-cmd/lens/internal/config"
)

var configCmd = &cobra.Command{
	Use:   "config",
	Short: "Manage Lens configuration",
}

var configInitCmd = &cobra.Command{
	Use:   "init",
	Short: "Create config file with example configuration",
	RunE:  runConfigInit,
}

var configShowCmd = &cobra.Command{
	Use:   "show",
	Short: "Display current configuration",
	RunE:  runConfigShow,
}

func init() {
	rootCmd.AddCommand(configCmd)
	configCmd.AddCommand(configInitCmd)
	configCmd.AddCommand(configShowCmd)

	configInitCmd.Flags().StringP("path", "p", "", "Config file path (default: ~/.config/lens/config.yaml)")
	configInitCmd.Flags().BoolP("force", "f", false, "Overwrite existing config file")
}

func runConfigInit(cmd *cobra.Command, args []string) error {
	path, _ := cmd.Flags().GetString("path")
	force, _ := cmd.Flags().GetBool("force")

	if path == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return fmt.Errorf("cannot determine home directory: %w", err)
		}
		path = filepath.Join(home, ".config", "lens", "config.yaml")
	}

	// Check if file exists
	if _, err := os.Stat(path); err == nil && !force {
		return fmt.Errorf("config file already exists: %s (use --force to overwrite)", path)
	}

	// Ensure directory exists (0700 - owner only)
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	// Write config (0600 - owner read/write only for security)
	if err := os.WriteFile(path, []byte(defaultConfigYAML), 0600); err != nil {
		return fmt.Errorf("failed to write config: %w", err)
	}

	fmt.Printf("Config file created: %s\n", path)
	fmt.Println("Note: Use environment variables for credentials (LENS_STORAGE_PROVIDER_*)")
	return nil
}

func runConfigShow(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	data, err := yaml.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	fmt.Print(string(data))
	return nil
}

const defaultConfigYAML = `# Lens CLI Configuration
# https://github.com/Hieu-cmd/lens

# Output settings for captured screenshots/recordings
output:
  # Directory to save files (default: ~/Pictures/Lens)
  directory: ~/Pictures/Lens

  # Filename pattern with tokens:
  # %y=year, %mo=month, %d=day, %h=hour, %mi=minute, %s=second
  pattern: "%y-%mo/Lens_%y-%mo-%d_%h-%mi-%s"

  # Default image format: png, jpeg
  format: png

# Capture settings
capture:
  # Screenshot capture tool: grim
  provider: grim

  # Auto-upload screenshots to storage (requires storage.enabled: true)
  auto_upload: false

# Cloud storage (S3-compatible)
storage:
  # Enable storage integration
  enabled: false

  # Active provider: s3 | r2
  selected: s3

  # Key pattern for uploaded files (same tokens as output.pattern)
  key_pattern: "Lens/%y-%mo/Lens_%y-%mo-%d_%h-%mi-%s"

  # Provider-specific configuration
  provider:
    # AWS S3
    s3:
      region: us-east-1
      bucket: ""
      access_key_id: ""      # or use LENS_STORAGE_PROVIDER_S3_ACCESS_KEY_ID
      secret_access_key: ""  # or use LENS_STORAGE_PROVIDER_S3_SECRET_ACCESS_KEY
      # Optional: custom public URL base (auto-generated if empty)
      # public_url_base: https://my-bucket.s3.us-east-1.amazonaws.com

    # Cloudflare R2
    r2:
      account_id: ""
      bucket: ""
      access_key_id: ""      # or use LENS_STORAGE_PROVIDER_R2_ACCESS_KEY_ID
      secret_access_key: ""  # or use LENS_STORAGE_PROVIDER_R2_SECRET_ACCESS_KEY
      # R2 public bucket URL
      # public_url_base: https://pub-xxx.r2.dev

# Desktop notifications
notification:
  # Enable notifications after capture
  enabled: true

  # Show image preview in notification
  show_preview: true

  # Show action buttons (Open, Open Folder, Copy URL)
  actions: true
`
