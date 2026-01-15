package clipboard

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"

	"github.com/Hieu-cmd/lens/internal/domain"
)

// WlCopyAdapter uses wl-copy for clipboard operations
type WlCopyAdapter struct {
	command string
}

// NewWlCopyAdapter creates a new WlCopyAdapter
func NewWlCopyAdapter(command string) *WlCopyAdapter {
	if command == "" {
		command = "wl-copy"
	}
	return &WlCopyAdapter{command: command}
}

// CopyImage copies image data with MIME type
func (a *WlCopyAdapter) CopyImage(ctx context.Context, data []byte, mimeType string) error {
	cmd := exec.CommandContext(ctx, a.command, "-t", mimeType)
	cmd.Stdin = bytes.NewReader(data)
	// Don't use CombinedOutput() - wl-copy forks a child process that inherits the pipes, causing the parent to block forever waiting for pipe close.
	// By not capturing stdout/stderr, Go won't create pipes and won't block.
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("%w: wl-copy failed", domain.ErrCopyFailed)
	}
	return nil
}

// CopyText copies text to clipboard
func (a *WlCopyAdapter) CopyText(ctx context.Context, text string) error {
	cmd := exec.CommandContext(ctx, a.command)
	cmd.Stdin = bytes.NewReader([]byte(text))
	// Don't use CombinedOutput() - same reason as CopyImage
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("%w: wl-copy failed", domain.ErrCopyFailed)
	}
	return nil
}

// IsAvailable checks if clipboard tool exists
func (a *WlCopyAdapter) IsAvailable() bool {
	_, err := exec.LookPath(a.command)
	return err == nil
}

var _ domain.ClipboardManager = (*WlCopyAdapter)(nil)
