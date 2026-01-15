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
func (a *SwappyAdapter) Annotate(ctx context.Context, imagePath string) (string, error) {
	// swappy saves to the same file by default when using -f
	output, err := a.exec.Run(ctx, "swappy", "-f", imagePath, "-o", imagePath)
	if err != nil {
		return "", fmt.Errorf("swappy failed: %s", string(output))
	}
	return imagePath, nil
}

// IsAvailable checks if swappy exists
func (a *SwappyAdapter) IsAvailable() bool {
	return a.exec.IsAvailable("swappy")
}

var _ domain.Annotator = (*SwappyAdapter)(nil)
