package config

import (
	"os"
	"testing"
)

func TestConfigValidation(t *testing.T) {
	tests := []struct {
		name    string
		cfg     *Config
		wantErr bool
	}{
		{
			name: "valid config with defaults",
			cfg: &Config{
				Capture: CaptureConfig{
					Directory: "/tmp/test",
					Pattern:   "Lens/%y-%mo/test",
					Format:    "png",
				},
			},
			wantErr: false,
		},
		{
			name: "invalid format",
			cfg: &Config{
				Capture: CaptureConfig{
					Directory: "/tmp/test",
					Format:    "gif",
				},
			},
			wantErr: true,
		},
		{
			name: "s3 selected without bucket",
			cfg: &Config{
				Storage: StorageConfig{
					Selected: "s3",
				},
				Capture: CaptureConfig{
					Directory: "/tmp/test",
					Format:    "png",
				},
				Provider: ProviderConfig{
					S3: S3Config{
						Region: "us-east-1",
						Bucket: "",
					},
				},
			},
			wantErr: true,
		},
		{
			name: "s3 selected without region",
			cfg: &Config{
				Storage: StorageConfig{
					Selected: "s3",
				},
				Capture: CaptureConfig{
					Directory: "/tmp/test",
					Format:    "png",
				},
				Provider: ProviderConfig{
					S3: S3Config{
						Region: "",
						Bucket: "mybucket",
					},
				},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.cfg.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestEnvOverrides(t *testing.T) {
	// Set env vars
	os.Setenv("LENS_S3_BUCKET", "test-bucket")
	os.Setenv("LENS_S3_REGION", "eu-west-1")
	defer os.Unsetenv("LENS_S3_BUCKET")
	defer os.Unsetenv("LENS_S3_REGION")

	cfg := DefaultConfig()
	applyEnvOverrides(cfg)

	if cfg.Provider.S3.Bucket != "test-bucket" {
		t.Errorf("Expected bucket 'test-bucket', got '%s'", cfg.Provider.S3.Bucket)
	}
	if cfg.Provider.S3.Region != "eu-west-1" {
		t.Errorf("Expected region 'eu-west-1', got '%s'", cfg.Provider.S3.Region)
	}
}
