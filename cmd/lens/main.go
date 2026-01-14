package main

import (
	"fmt"
	"os"

	"github.com/Hieu-cmd/lens/internal/adapter/cli"
	"github.com/Hieu-cmd/lens/internal/infrastructure"
)

func main() {
	if err := checkEnvironment(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	if err := cli.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func checkEnvironment() error {
	if os.Getenv("WAYLAND_DISPLAY") == "" {
		return fmt.Errorf("not running in Wayland session")
	}

	executor := infrastructure.NewSystemExecutor()
	for _, tool := range []string{"grim", "slurp"} {
		if _, err := executor.Execute("which", tool); err != nil {
			return fmt.Errorf("required tool '%s' not found", tool)
		}
	}

	return nil
}
