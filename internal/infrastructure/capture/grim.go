package capture

import (
	"context"
	"fmt"
	"os"

	"github.com/Hieu-cmd/lens/internal/domain"
)

// GrimAdapter captures screenshots using grim
type GrimAdapter struct {
	exec domain.CommandExecutor
}

// NewGrimAdapter creates a new GrimAdapter
func NewGrimAdapter(exec domain.CommandExecutor) *GrimAdapter {
	return &GrimAdapter{exec: exec}
}

// CaptureAll captures all outputs
func (a *GrimAdapter) CaptureAll(ctx context.Context, opts domain.CaptureOptions) (*domain.Screenshot, error) {
	args := a.buildArgs(opts, nil, "")
	return a.capture(ctx, args, opts)
}

// CaptureArea captures specific geometry
func (a *GrimAdapter) CaptureArea(ctx context.Context, geometry domain.Geometry, opts domain.CaptureOptions) (*domain.Screenshot, error) {
	args := a.buildArgs(opts, &geometry, "")
	return a.capture(ctx, args, opts)
}

// CaptureOutput captures specific monitor
func (a *GrimAdapter) CaptureOutput(ctx context.Context, output string, opts domain.CaptureOptions) (*domain.Screenshot, error) {
	args := a.buildArgs(opts, nil, output)
	return a.capture(ctx, args, opts)
}

func (a *GrimAdapter) buildArgs(opts domain.CaptureOptions, geometry *domain.Geometry, output string) []string {
	var args []string

	// Format
	if opts.Format == domain.FormatJPEG {
		args = append(args, "-t", "jpeg")
	} else {
		args = append(args, "-t", "png")
	}

	// Cursor
	if opts.ShowCursor {
		args = append(args, "-c")
	}

	// Geometry or output
	if geometry != nil {
		args = append(args, "-g", geometry.String())
	} else if output != "" {
		args = append(args, "-o", output)
	}

	// Output path
	args = append(args, opts.OutputPath)

	return args
}

func (a *GrimAdapter) capture(ctx context.Context, args []string, opts domain.CaptureOptions) (*domain.Screenshot, error) {
	output, err := a.exec.Run(ctx, "grim", args...)
	if err != nil {
		return nil, fmt.Errorf("%w: grim failed: %s", domain.ErrCapturesFailed, string(output))
	}

	// Read captured file
	data, err := os.ReadFile(opts.OutputPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read screenshot: %w", err)
	}

	return &domain.Screenshot{
		Data:   data,
		Path:   opts.OutputPath,
		Format: opts.Format,
	}, nil
}

var _ domain.CaptureProvider = (*GrimAdapter)(nil)
