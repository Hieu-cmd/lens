package infrastructure

import "github.com/Hieu-cmd/lens/internal/domain"

// MIME type mapping for clipboard operations
var formatToMime = map[string]string{
	"png":  "image/png",
	"jpeg": "image/jpeg",
	"jpg":  "image/jpeg",
}

// GetMimeType returns MIME type for image format
func GetMimeType(format string) string {
	if mime, ok := formatToMime[format]; ok {
		return mime
	}
	return "application/octet-stream"
}

// WlClipboardAdapter implements ClipboardManager using wl-clipboard
type WlClipboardAdapter struct {
	executor domain.CommandExecutor
}

// NewWlClipboardAdapter creates a new WlClipboardAdapter
func NewWlClipboardAdapter(executor domain.CommandExecutor) *WlClipboardAdapter {
	return &WlClipboardAdapter{executor: executor}
}

// Copy copies binary data to clipboard with MIME type
func (c *WlClipboardAdapter) Copy(data []byte, mimeType string) error {
	args := []string{}
	if mimeType != "" {
		args = append(args, "--type", mimeType)
	}
	return c.executor.ExecuteWithStdin("wl-copy", data, args...)
}

// CopyText copies text to clipboard
func (c *WlClipboardAdapter) CopyText(text string) error {
	return c.executor.ExecuteWithStdin("wl-copy", []byte(text))
}

// Paste retrieves clipboard contents
func (c *WlClipboardAdapter) Paste() ([]byte, error) {
	return c.executor.Execute("wl-paste")
}
