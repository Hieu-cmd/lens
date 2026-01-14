package infrastructure

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strconv"
	"strings"

	"github.com/Hieu-cmd/lens/internal/domain"
)

// SlurpAdapter implements AreaSelector using slurp
type SlurpAdapter struct {
	executor domain.CommandExecutor
}

// NewSlurpAdapter creates a new SlurpAdapter
func NewSlurpAdapter(executor domain.CommandExecutor) *SlurpAdapter {
	return &SlurpAdapter{executor: executor}
}

// SelectArea prompts user to select a screen area
func (s *SlurpAdapter) SelectArea(ctx context.Context) (*domain.Geometry, error) {
	output, err := s.executor.Execute("slurp")
	trimmed := strings.TrimSpace(string(output))

	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) && exitErr.ExitCode() == 1 {
			return nil, domain.ErrSelectionCancelled
		}
		return nil, fmt.Errorf("slurp failed: %w", err)
	}

	if trimmed == "" {
		return nil, domain.ErrSelectionCancelled
	}

	return parseGeometry(trimmed)
}

// parseGeometry parses slurp output format: "X,Y WxH"
func parseGeometry(s string) (*domain.Geometry, error) {
	// Format: "X,Y WxH" e.g. "100,200 800x600"
	parts := strings.Split(s, " ")
	if len(parts) != 2 {
		return nil, domain.ErrInvalidGeometry
	}

	posParts := strings.Split(parts[0], ",")
	sizeParts := strings.Split(parts[1], "x")

	if len(posParts) != 2 || len(sizeParts) != 2 {
		return nil, domain.ErrInvalidGeometry
	}

	x, err := strconv.Atoi(posParts[0])
	if err != nil {
		return nil, domain.ErrInvalidGeometry
	}
	y, err := strconv.Atoi(posParts[1])
	if err != nil {
		return nil, domain.ErrInvalidGeometry
	}
	w, err := strconv.Atoi(sizeParts[0])
	if err != nil {
		return nil, domain.ErrInvalidGeometry
	}
	h, err := strconv.Atoi(sizeParts[1])
	if err != nil {
		return nil, domain.ErrInvalidGeometry
	}

	return &domain.Geometry{X: x, Y: y, Width: w, Height: h}, nil
}

// geometryToString converts geometry to grim format: "X,Y WxH"
func geometryToString(g domain.Geometry) string {
	return fmt.Sprintf("%d,%d %dx%d", g.X, g.Y, g.Width, g.Height)
}
