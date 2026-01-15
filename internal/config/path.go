package config

import (
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/adrg/xdg"
)

// ExpandPattern expands path pattern with timestamp tokens
// Tokens: %y=year, %mo=month, %d=day, %h=hour, %mi=minute, %s=second
func ExpandPattern(pattern string, t time.Time) string {
	replacements := map[string]string{
		"%y":  t.Format("2006"),
		"%mo": t.Format("01"),
		"%d":  t.Format("02"),
		"%h":  t.Format("15"),
		"%mi": t.Format("04"),
		"%s":  t.Format("05"),
	}

	result := pattern
	for token, value := range replacements {
		result = strings.ReplaceAll(result, token, value)
	}
	return result
}

// GeneratePath generates full file path from config
func GeneratePath(baseDir, pattern, format string, t time.Time) string {
	expanded := ExpandPattern(pattern, t)
	filename := expanded + "." + format
	return filepath.Join(baseDir, filename)
}

// EnsureDir creates directory for path if it doesn't exist
func EnsureDir(path string) error {
	dir := filepath.Dir(path)
	return os.MkdirAll(dir, 0755)
}

// GetConfigPath returns XDG config file path
func GetConfigPath() (string, error) {
	return xdg.ConfigFile("lens/config.toml")
}

// GetDefaultConfigContent returns default TOML config content
func GetDefaultConfigContent() string {
	return `# Lens CLI Configuration
# https://github.com/Hieu-cmd/lens

[storage]
# Active storage provider: "s3" or empty to disable
selected = ""

[capture]
# Directory to save files (default: $XDG_PICTURES_DIR or ~/Pictures)
directory = ""
# Filename pattern with tokens: %y=year, %mo=month, %d=day, %h=hour, %mi=minute, %s=second
pattern = "Lens/%y-%mo/Lens_%y-%mo-%d_%h-%mi-%s"
# Default image format: png or jpeg
format = "png"
# Show cursor in capture (Wayland limitation: may not work)
show_cursor = false

[clipboard]
# Clipboard command
command = "wl-copy"

[notification]
# Notification command
command = "notify-send"

[provider.s3]
# AWS S3 or S3-compatible storage
region = ""
bucket = ""
access_key_id = ""      # or use LENS_S3_ACCESS_KEY_ID env var
secret_access_key = ""  # or use LENS_S3_SECRET_ACCESS_KEY env var
# Optional: public URL base for direct links
# public_url_base = "https://my-bucket.s3.us-east-1.amazonaws.com"
`
}
