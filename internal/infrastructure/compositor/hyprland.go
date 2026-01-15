package compositor

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/Hieu-cmd/lens/internal/domain"
)

// HyprlandAdapter provides Hyprland-specific functionality
type HyprlandAdapter struct {
	exec domain.CommandExecutor
}

// NewHyprlandAdapter creates a new HyprlandAdapter
func NewHyprlandAdapter(exec domain.CommandExecutor) *HyprlandAdapter {
	return &HyprlandAdapter{exec: exec}
}

func (a *HyprlandAdapter) Name() string { return "hyprland" }

func (a *HyprlandAdapter) IsAvailable() bool {
	return a.exec.IsAvailable("hyprctl")
}

// hyprMonitor represents hyprctl monitor JSON
type hyprMonitor struct {
	Name   string  `json:"name"`
	X      int     `json:"x"`
	Y      int     `json:"y"`
	Width  int     `json:"width"`
	Height int     `json:"height"`
	Scale  float64 `json:"scale"`
}

// ListMonitors returns all monitors
func (a *HyprlandAdapter) ListMonitors(ctx context.Context) ([]domain.Monitor, error) {
	output, err := a.exec.Run(ctx, "hyprctl", "monitors", "-j")
	if err != nil {
		return nil, fmt.Errorf("hyprctl monitors failed: %w", err)
	}

	var monitors []hyprMonitor
	if err := json.Unmarshal(output, &monitors); err != nil {
		return nil, fmt.Errorf("failed to parse monitors: %w", err)
	}

	result := make([]domain.Monitor, len(monitors))
	for i, m := range monitors {
		result[i] = domain.Monitor{
			Name:   m.Name,
			X:      m.X,
			Y:      m.Y,
			Width:  m.Width,
			Height: m.Height,
			Scale:  m.Scale,
		}
	}
	return result, nil
}

// hyprClient represents hyprctl activewindow JSON
type hyprClient struct {
	Title   string `json:"title"`
	Class   string `json:"class"`
	Address string `json:"address"`
	At      []int  `json:"at"`
	Size    []int  `json:"size"`
	Monitor int    `json:"monitor"`
}

// GetActiveWindow returns focused window
func (a *HyprlandAdapter) GetActiveWindow(ctx context.Context) (*domain.Window, error) {
	output, err := a.exec.Run(ctx, "hyprctl", "activewindow", "-j")
	if err != nil {
		return nil, fmt.Errorf("hyprctl activewindow failed: %w", err)
	}

	var client hyprClient
	if err := json.Unmarshal(output, &client); err != nil {
		return nil, fmt.Errorf("failed to parse window: %w", err)
	}

	if client.Address == "" {
		return nil, domain.ErrNoActiveWindow
	}

	return &domain.Window{
		Title:   client.Title,
		Class:   client.Class,
		Address: client.Address,
		X:       client.At[0],
		Y:       client.At[1],
		Width:   client.Size[0],
		Height:  client.Size[1],
	}, nil
}

// GetCurrentMonitor returns monitor with active window
func (a *HyprlandAdapter) GetCurrentMonitor(ctx context.Context) (*domain.Monitor, error) {
	output, err := a.exec.Run(ctx, "hyprctl", "activeworkspace", "-j")
	if err != nil {
		return nil, fmt.Errorf("hyprctl activeworkspace failed: %w", err)
	}

	var workspace struct {
		Monitor string `json:"monitor"`
	}
	if err := json.Unmarshal(output, &workspace); err != nil {
		return nil, fmt.Errorf("failed to parse workspace: %w", err)
	}

	monitors, err := a.ListMonitors(ctx)
	if err != nil {
		return nil, err
	}

	for _, m := range monitors {
		if m.Name == workspace.Monitor {
			return &m, nil
		}
	}

	return nil, domain.ErrNoMonitorFound
}

var _ domain.CompositorAdapter = (*HyprlandAdapter)(nil)
