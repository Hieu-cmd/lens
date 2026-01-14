package infrastructure

import (
	"os"
	"time"

	"github.com/Hieu-cmd/lens/internal/domain"
)

// GrimAdapter implements CaptureProvider using grim
type GrimAdapter struct {
	executor domain.CommandExecutor
}

// NewGrimAdapter creates a new GrimAdapter
func NewGrimAdapter(executor domain.CommandExecutor) *GrimAdapter {
	return &GrimAdapter{executor: executor}
}

// CaptureScreen captures the entire screen
func (g *GrimAdapter) CaptureScreen(opts domain.CaptureOptions) (*domain.Screenshot, error) {
	args := []string{}
	if opts.Format != "" && opts.Format != "png" {
		args = append(args, "-t", opts.Format)
	}
	args = append(args, opts.OutputPath)

	if _, err := g.executor.Execute("grim", args...); err != nil {
		return nil, err
	}

	data, err := os.ReadFile(opts.OutputPath)
	if err != nil {
		return nil, err
	}

	return &domain.Screenshot{
		Data:      data,
		Path:      opts.OutputPath,
		Format:    opts.Format,
		Timestamp: time.Now(),
	}, nil
}

// CaptureArea captures a specific screen area
func (g *GrimAdapter) CaptureArea(geometry domain.Geometry, opts domain.CaptureOptions) (*domain.Screenshot, error) {
	args := []string{"-g", geometryToString(geometry)}
	if opts.Format != "" && opts.Format != "png" {
		args = append(args, "-t", opts.Format)
	}
	args = append(args, opts.OutputPath)

	if _, err := g.executor.Execute("grim", args...); err != nil {
		return nil, err
	}

	data, err := os.ReadFile(opts.OutputPath)
	if err != nil {
		return nil, err
	}

	return &domain.Screenshot{
		Data:      data,
		Path:      opts.OutputPath,
		Format:    opts.Format,
		Timestamp: time.Now(),
		Geometry:  &geometry,
	}, nil
}
