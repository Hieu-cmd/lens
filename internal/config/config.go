package config

import (
	"os"
	"path/filepath"

	"github.com/spf13/viper"
)

// Config holds all application configuration
type Config struct {
	Output       OutputConfig       `mapstructure:"output"`
	Capture      CaptureConfig      `mapstructure:"capture"`
	Recording    RecordingConfig    `mapstructure:"recording"`
	Storage      StorageConfig      `mapstructure:"storage"`
	Notification NotificationConfig `mapstructure:"notification"`
}

// OutputConfig configures output paths and patterns
type OutputConfig struct {
	Directory string `mapstructure:"directory"`
	Pattern   string `mapstructure:"pattern"`
	Format    string `mapstructure:"format"`
}

// CaptureConfig configures screenshot capture
type CaptureConfig struct {
	Provider string `mapstructure:"provider"`
}

// RecordingConfig configures video recording
type RecordingConfig struct {
	Directory string `mapstructure:"directory"`
	Provider  string `mapstructure:"provider"`
	Format    string `mapstructure:"format"`
	Codec     string `mapstructure:"codec"`
	Audio     bool   `mapstructure:"audio"`
}

// StorageConfig configures S3-compatible storage
type StorageConfig struct {
	Enabled         bool   `mapstructure:"enabled"`
	Provider        string `mapstructure:"provider"`
	Endpoint        string `mapstructure:"endpoint"`
	Region          string `mapstructure:"region"`
	Bucket          string `mapstructure:"bucket"`
	AccessKeyID     string `mapstructure:"access_key_id"`
	SecretAccessKey string `mapstructure:"secret_access_key"`
	UsePathStyle    bool   `mapstructure:"use_path_style"`
	PublicURLBase   string `mapstructure:"public_url_base"`
}

// NotificationConfig configures desktop notifications
type NotificationConfig struct {
	Enabled     bool `mapstructure:"enabled"`
	ShowPreview bool `mapstructure:"show_preview"`
	Actions     bool `mapstructure:"actions"`
}

// Load loads configuration from file and environment
func Load() (*Config, error) {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")

	home, _ := os.UserHomeDir()
	viper.AddConfigPath(filepath.Join(home, ".config", "lens"))
	viper.AddConfigPath(".")

	// Defaults with XDG resolution
	viper.SetDefault("output.directory", DefaultOutputDir())
	viper.SetDefault("output.pattern", "%y-%mo/Lens_%y-%mo-%d_%h-%mi-%s")
	viper.SetDefault("output.format", "png")
	viper.SetDefault("capture.provider", "grim")
	viper.SetDefault("recording.directory", DefaultVideosDir())
	viper.SetDefault("recording.provider", "wf-recorder")
	viper.SetDefault("recording.format", "mp4")
	viper.SetDefault("recording.codec", "")
	viper.SetDefault("recording.audio", false)
	viper.SetDefault("storage.enabled", false)
	viper.SetDefault("storage.region", "auto")
	viper.SetDefault("notification.enabled", true)
	viper.SetDefault("notification.show_preview", true)
	viper.SetDefault("notification.actions", true)

	viper.SetEnvPrefix("LENS")
	viper.AutomaticEnv()

	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, err
		}
	}

	outputDir := viper.GetString("output.directory")
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return nil, err
	}

	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}
