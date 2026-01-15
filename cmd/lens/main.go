package main

import (
	"fmt"
	"os"

	"github.com/Hieu-cmd/lens/internal/adapter/cli"
)

func main() {
	// Validate Wayland session
	if os.Getenv("WAYLAND_DISPLAY") == "" {
		fmt.Fprintln(os.Stderr, "error: WAYLAND_DISPLAY not set, Lens requires a Wayland session")
		os.Exit(1)
	}

	if err := cli.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
