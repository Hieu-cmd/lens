package cli

import (
	"context"
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/Hieu-cmd/lens/internal/config"
	"github.com/Hieu-cmd/lens/internal/domain"
	"github.com/Hieu-cmd/lens/internal/infrastructure/annotation"
	"github.com/Hieu-cmd/lens/internal/infrastructure/capture"
	"github.com/Hieu-cmd/lens/internal/infrastructure/clipboard"
	"github.com/Hieu-cmd/lens/internal/infrastructure/compositor"
	"github.com/Hieu-cmd/lens/internal/infrastructure/executor"
	"github.com/Hieu-cmd/lens/internal/infrastructure/storage"
	"github.com/Hieu-cmd/lens/internal/usecase"
)

var screenshotCmd = &cobra.Command{
	Use:     "screenshot",
	Aliases: []string{"ss", "snap"},
	Short:   "Capture a screenshot",
	Long: `Capture a screenshot with various options.

Default behavior: captures all outputs and copies binary to clipboard.

Examples:
  lens screenshot                    # Capture all, copy binary
  lens screenshot -t area            # Select area
  lens screenshot -t window          # Capture active window
  lens screenshot -t screen          # Capture current monitor
  lens screenshot -e                 # Annotate with swappy
  lens screenshot -u --copy-url      # Upload and copy URL
  lens screenshot --copy-binary --copy-path --copy-url -u  # Sequential copy
`,
	RunE: runScreenshot,
}

func init() {
	flags := screenshotCmd.Flags()

	// Target selection
	flags.StringP("target", "t", "all", "Capture target: area|window|screen|all")

	// Actions
	flags.BoolP("annotate", "e", false, "Open swappy for annotation")
	flags.BoolP("upload", "u", false, "Upload to storage")
	flags.Bool("no-save", false, "Skip saving to file")

	// Copy flags (order matters)
	flags.Bool("copy-binary", false, "Copy image binary to clipboard")
	flags.Bool("copy-path", false, "Copy file path to clipboard")
	flags.Bool("copy-url", false, "Copy URL to clipboard (requires -u)")

	// Open actions
	flags.Bool("open-file", false, "Open file with xdg-open")
	flags.Bool("open-folder", false, "Open folder with xdg-open")

	// Format
	flags.StringP("format", "f", "", "Image format: png|jpeg (default: from config)")

	// Cursor
	flags.Bool("show-cursor", false, "Show cursor in capture")

	// Delete
	flags.Bool("delete", false, "Delete file after operations")

	rootCmd.AddCommand(screenshotCmd)
}

func runScreenshot(cmd *cobra.Command, args []string) error {
	ctx := context.Background()

	// Load config
	var cfg *config.Config
	var err error
	if configPath != "" {
		cfg, err = config.LoadFromPath(configPath)
	} else {
		cfg, err = config.Load()
	}
	if err != nil {
		return fmt.Errorf("config error: %w", err)
	}

	// Parse flags
	input, err := parseScreenshotInput(cmd, cfg)
	if err != nil {
		return err
	}

	// Build dependencies
	exec := executor.New()

	captureProvider := capture.NewGrimAdapter(exec)
	areaSelector := capture.NewSlurpAdapter(exec)
	compositorAdapter := compositor.Detect(exec)
	clipboardManager := clipboard.NewWlCopyAdapter(cfg.Clipboard.Command)
	annotator := annotation.NewSwappyAdapter(exec)

	// Storage (optional)
	var storageProvider domain.StorageProvider
	if cfg.Storage.Selected == "s3" {
		storageProvider, err = storage.NewS3Adapter(cfg.Provider.S3)
		if err != nil {
			// Warn but don't fail
			fmt.Fprintf(os.Stderr, "warning: storage not configured: %v\n", err)
		}
	}

	// Create use case
	uc := usecase.NewScreenshotUseCase(
		captureProvider,
		areaSelector,
		compositorAdapter,
		clipboardManager,
		annotator,
		storageProvider,
		cfg,
	)

	// Execute
	output, err := uc.Execute(ctx, input)
	if err != nil {
		return err
	}

	// Print warnings
	for _, warning := range output.Warnings {
		fmt.Fprintf(os.Stderr, "warning: %s\n", warning)
	}

	// Print result
	if output.Path != "" {
		fmt.Printf("Saved: %s\n", output.Path)
	}
	if output.URL != "" {
		fmt.Printf("URL: %s\n", output.URL)
	}

	return nil
}

// parseScreenshotInput parses command flags into ScreenshotInput
func parseScreenshotInput(cmd *cobra.Command, cfg *config.Config) (*domain.ScreenshotInput, error) {
	flags := cmd.Flags()

	// Target
	targetStr, _ := flags.GetString("target")
	target := parseTarget(targetStr)
	if target == "" {
		return nil, fmt.Errorf("invalid target: %s (must be area|window|screen|all)", targetStr)
	}

	// Format
	formatStr, _ := flags.GetString("format")
	if formatStr == "" {
		formatStr = cfg.Capture.Format
	}
	format := domain.FormatPNG
	if formatStr == "jpeg" || formatStr == "jpg" {
		format = domain.FormatJPEG
	}

	// Copy actions - preserve order using Visit
	copyActions := parseCopyActions(cmd)

	// If no copy actions specified, default to copy-binary
	if len(copyActions) == 0 {
		copyActions = []domain.CopyAction{domain.CopyBinary}
	}

	// Validate --copy-url requires --upload
	upload, _ := flags.GetBool("upload")
	for _, action := range copyActions {
		if action == domain.CopyURL && !upload {
			return nil, fmt.Errorf("--copy-url requires --upload flag")
		}
	}

	annotate, _ := flags.GetBool("annotate")
	noSave, _ := flags.GetBool("no-save")
	openFile, _ := flags.GetBool("open-file")
	openFolder, _ := flags.GetBool("open-folder")
	showCursor, _ := flags.GetBool("show-cursor")
	delete, _ := flags.GetBool("delete")

	// Validate --no-save + --copy-path
	for _, action := range copyActions {
		if action == domain.CopyPath && noSave {
			return nil, fmt.Errorf("--copy-path incompatible with --no-save")
		}
	}

	return &domain.ScreenshotInput{
		Target:      target,
		Format:      format,
		Annotate:    annotate,
		Upload:      upload,
		NoSave:      noSave,
		CopyActions: copyActions,
		OpenFile:    openFile,
		OpenFolder:  openFolder,
		ShowCursor:  showCursor,
		Delete:      delete,
	}, nil
}

// parseTarget converts string to CaptureTarget
func parseTarget(s string) domain.CaptureTarget {
	switch s {
	case "area":
		return domain.TargetArea
	case "window":
		return domain.TargetWindow
	case "screen":
		return domain.TargetScreen
	case "all":
		return domain.TargetAll
	default:
		return ""
	}
}

// parseCopyActions extracts copy flags in order they appear
func parseCopyActions(cmd *cobra.Command) []domain.CopyAction {
	var actions []domain.CopyAction

	// Visit iterates flags in the order they were set
	cmd.Flags().Visit(func(f *pflag.Flag) {
		switch f.Name {
		case "copy-binary":
			if f.Value.String() == "true" {
				actions = append(actions, domain.CopyBinary)
			}
		case "copy-path":
			if f.Value.String() == "true" {
				actions = append(actions, domain.CopyPath)
			}
		case "copy-url":
			if f.Value.String() == "true" {
				actions = append(actions, domain.CopyURL)
			}
		}
	})

	return actions
}
