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

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	rootCmd.AddCommand(versionCmd)
}
