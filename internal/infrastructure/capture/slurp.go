package capture

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/Hieu-cmd/lens/internal/domain"
)

// SlurpAdapter provides interactive area selection
type SlurpAdapter struct {
	exec domain.CommandExecutor
}

// NewSlurpAdapter creates a new SlurpAdapter
func NewSlurpAdapter(exec domain.CommandExecutor) *SlurpAdapter {
	return &SlurpAdapter{exec: exec}
}

// SelectArea prompts user to select screen region
func (a *SlurpAdapter) SelectArea(ctx context.Context) (*domain.Geometry, error) {
	output, err := a.exec.Run(ctx, "slurp")
	if err != nil {
		// slurp exits 1 when user cancels
		outStr := strings.TrimSpace(string(output))
		if outStr == "" {
			return nil, domain.ErrSelectionCancelled
		}
		return nil, fmt.Errorf("slurp failed: %s", outStr)
	}

	return parseGeometry(strings.TrimSpace(string(output)))
}

// parseGeometry parses "X,Y WxH" format from slurp
func parseGeometry(s string) (*domain.Geometry, error) {
	// Format: "X,Y WxH"
	parts := strings.Split(s, " ")
	if len(parts) != 2 {
		return nil, fmt.Errorf("%w: expected 'X,Y WxH', got '%s'", domain.ErrInvalidGeometry, s)
	}

	// Parse position
	posParts := strings.Split(parts[0], ",")
	if len(posParts) != 2 {
		return nil, fmt.Errorf("%w: invalid position '%s'", domain.ErrInvalidGeometry, parts[0])
	}

	x, err := strconv.Atoi(posParts[0])
	if err != nil {
		return nil, fmt.Errorf("%w: invalid X '%s'", domain.ErrInvalidGeometry, posParts[0])
	}

	y, err := strconv.Atoi(posParts[1])
	if err != nil {
		return nil, fmt.Errorf("%w: invalid Y '%s'", domain.ErrInvalidGeometry, posParts[1])
	}

	// Parse dimensions
	dimParts := strings.Split(parts[1], "x")
	if len(dimParts) != 2 {
		return nil, fmt.Errorf("%w: invalid dimensions '%s'", domain.ErrInvalidGeometry, parts[1])
	}

	width, err := strconv.Atoi(dimParts[0])
	if err != nil {
		return nil, fmt.Errorf("%w: invalid width '%s'", domain.ErrInvalidGeometry, dimParts[0])
	}

	height, err := strconv.Atoi(dimParts[1])
	if err != nil {
		return nil, fmt.Errorf("%w: invalid height '%s'", domain.ErrInvalidGeometry, dimParts[1])
	}

	return &domain.Geometry{X: x, Y: y, Width: width, Height: height}, nil
}

var _ domain.AreaSelector = (*SlurpAdapter)(nil)
