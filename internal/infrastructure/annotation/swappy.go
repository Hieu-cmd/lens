package annotation

import (
	"context"
	"fmt"

	"github.com/Hieu-cmd/lens/internal/domain"
)

// SwappyAdapter uses swappy for image annotation
type SwappyAdapter struct {
	exec domain.CommandExecutor
}

// NewSwappyAdapter creates a new SwappyAdapter
func NewSwappyAdapter(exec domain.CommandExecutor) *SwappyAdapter {
	return &SwappyAdapter{exec: exec}
}

// Annotate opens swappy for annotation
// swappy -f <file> -o <output>
// For simplicity, we output to the same file
// Note: swappy requires early_exit=true in ~/.config/swappy/config to auto-close after save
func (a *SwappyAdapter) Annotate(ctx context.Context, imagePath string) (string, error) {
	// Use Start() + Wait() instead of Run() to avoid capturing output from GUI app
	// This allows swappy to run normally and exit when user closes it (or auto-closes if early_exit=true)
	process, err := a.exec.Start(ctx, "swappy", "-f", imagePath, "-o", imagePath)
	if err != nil {
		return "", fmt.Errorf("swappy failed to start: %w", err)
	}
	if err := process.Wait(); err != nil {
		return "", fmt.Errorf("swappy failed: %w", err)
	}
	return imagePath, nil
}

// IsAvailable checks if swappy exists
func (a *SwappyAdapter) IsAvailable() bool {
	return a.exec.IsAvailable("swappy")
}

var _ domain.Annotator = (*SwappyAdapter)(nil)
