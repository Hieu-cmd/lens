package cli

import (
	"github.com/spf13/cobra"
)

var (
	Version = "dev"
	Commit  = "none"
)

var rootCmd = &cobra.Command{
	Use:   "lens",
	Short: "Wayland screenshot CLI",
	Long:  "Lens is a CLI tool for capturing screenshots on Wayland compositors",
}

var configPath string

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	// Global flags
	rootCmd.PersistentFlags().StringVarP(&configPath, "config", "c", "", "Config file path")

	// Add commands
	rootCmd.AddCommand(versionCmd)
}
