package infrastructure

import (
	"context"

	"github.com/Hieu-cmd/lens/internal/domain"
)

// SattyAdapter implements Annotator using satty
type SattyAdapter struct {
	executor domain.CommandExecutor
}

// NewSattyAdapter creates a new SattyAdapter
func NewSattyAdapter(executor domain.CommandExecutor) *SattyAdapter {
	return &SattyAdapter{executor: executor}
}

// Annotate opens satty for image annotation
// Satty reads from stdin and writes to --output path
func (s *SattyAdapter) Annotate(ctx context.Context, data []byte, outputPath string) error {
	args := []string{"--output", outputPath}
	return s.executor.ExecuteWithStdin("satty", data, args...)
}
