package compositor

import (
	"os"

	"github.com/Hieu-cmd/lens/internal/domain"
)

// Detect returns the appropriate compositor adapter
func Detect(exec domain.CommandExecutor) domain.CompositorAdapter {
	// Check for Hyprland
	if os.Getenv("HYPRLAND_INSTANCE_SIGNATURE") != "" {
		return NewHyprlandAdapter(exec)
	}

	// Fallback to nil (no compositor-specific features)
	return nil
}
