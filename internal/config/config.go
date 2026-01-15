package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/adrg/xdg"
	"github.com/pelletier/go-toml/v2"
)

// Config represents the TOML configuration
type Config struct {
	Storage      StorageConfig      `toml:"storage"`
	Capture      CaptureConfig      `toml:"capture"`
	Clipboard    ClipboardConfig    `toml:"clipboard"`
	Notification NotificationConfig `toml:"notification"`
	Provider     ProviderConfig     `toml:"provider"`
}

// StorageConfig selects active storage provider
type StorageConfig struct {
	Selected string `toml:"selected"` // "s3" or empty
}

// CaptureConfig defines screenshot capture settings
type CaptureConfig struct {
	Directory  string `toml:"directory"`   // Base directory for saves
	Pattern    string `toml:"pattern"`     // Filename pattern with tokens
	Format     string `toml:"format"`      // png or jpeg
	ShowCursor bool   `toml:"show_cursor"` // Show cursor in capture
}

// ClipboardConfig defines clipboard command
type ClipboardConfig struct {
	Command string `toml:"command"` // e.g., "wl-copy"
}

// NotificationConfig defines notification command
type NotificationConfig struct {
	Command string `toml:"command"` // e.g., "notify-send"
}

// ProviderConfig contains storage provider configs
type ProviderConfig struct {
	S3 S3Config `toml:"s3"`
}

// S3Config for AWS S3 storage
type S3Config struct {
	Region          string `toml:"region"`
	Bucket          string `toml:"bucket"`
	AccessKeyID     string `toml:"access_key_id"`
	SecretAccessKey string `toml:"secret_access_key"`
	PublicURLBase   string `toml:"public_url_base"` // Optional
}

// DefaultConfig returns config with sensible defaults
func DefaultConfig() *Config {
	return &Config{
		Storage: StorageConfig{
			Selected: "",
		},
		Capture: CaptureConfig{
			Directory:  "", // Must be set from env or init
			Pattern:    "Lens/%y-%mo/Lens_%y-%mo-%d_%h-%mi-%s",
			Format:     "png",
			ShowCursor: false,
		},
		Clipboard: ClipboardConfig{
			Command: "wl-copy",
		},
		Notification: NotificationConfig{
			Command: "notify-send",
		},
		Provider: ProviderConfig{
			S3: S3Config{},
		},
	}
}

// Load loads config from XDG config path
func Load() (*Config, error) {
	cfg := DefaultConfig()

	// Try to find config file
	configPath, err := xdg.SearchConfigFile("lens/config.toml")
	if err != nil {
		// No config file, use defaults + env
		applyEnvOverrides(cfg)
		if err := cfg.Validate(); err != nil {
			return nil, err
		}
		return cfg, nil
	}

	// Parse TOML
	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read config: %w", err)
	}

	if err := toml.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}

	// Apply environment overrides
	applyEnvOverrides(cfg)

	// Validate
	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	return cfg, nil
}

// LoadFromPath loads config from specific path
func LoadFromPath(path string) (*Config, error) {
	cfg := DefaultConfig()

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config: %w", err)
	}

	if err := toml.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}

	applyEnvOverrides(cfg)

	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	return cfg, nil
}

// applyEnvOverrides applies LENS_* environment variables
func applyEnvOverrides(cfg *Config) {
	// Capture settings
	if dir := os.Getenv("LENS_CAPTURE_DIRECTORY"); dir != "" {
		cfg.Capture.Directory = dir
	}

	// S3 credentials (most common env overrides)
	if key := os.Getenv("LENS_S3_ACCESS_KEY_ID"); key != "" {
		cfg.Provider.S3.AccessKeyID = key
	}
	if secret := os.Getenv("LENS_S3_SECRET_ACCESS_KEY"); secret != "" {
		cfg.Provider.S3.SecretAccessKey = secret
	}
	if region := os.Getenv("LENS_S3_REGION"); region != "" {
		cfg.Provider.S3.Region = region
	}
	if bucket := os.Getenv("LENS_S3_BUCKET"); bucket != "" {
		cfg.Provider.S3.Bucket = bucket
	}
}

// Validate validates the config
func (c *Config) Validate() error {
	// If directory not set, try to resolve from XDG
	if c.Capture.Directory == "" {
		picturesDir := os.Getenv("XDG_PICTURES_DIR")
		if picturesDir == "" {
			home, err := os.UserHomeDir()
			if err != nil {
				return fmt.Errorf("cannot determine home directory: %w", err)
			}
			picturesDir = filepath.Join(home, "Pictures")
		}
		c.Capture.Directory = picturesDir
	}

	// Validate format
	format := c.Capture.Format
	if format != "png" && format != "jpeg" {
		return fmt.Errorf("invalid format %q, must be png or jpeg", format)
	}

	// Validate storage if selected
	if c.Storage.Selected == "s3" {
		if c.Provider.S3.Bucket == "" {
			return fmt.Errorf("s3.bucket is required when storage.selected = s3")
		}
		if c.Provider.S3.Region == "" {
			return fmt.Errorf("s3.region is required when storage.selected = s3")
		}
	}

	return nil
}
