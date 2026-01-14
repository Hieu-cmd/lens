package cli

import (
	"context"
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/Hieu-cmd/lens/internal/config"
	"github.com/Hieu-cmd/lens/internal/domain"
	"github.com/Hieu-cmd/lens/internal/infrastructure"
	"github.com/Hieu-cmd/lens/internal/usecase"
)

var screenshotCmd = &cobra.Command{
	Use:     "screenshot",
	Aliases: []string{"ss", "snap"},
	Short:   "Capture a screenshot",
	RunE:    runScreenshot,
}

func init() {
	rootCmd.AddCommand(screenshotCmd)

	screenshotCmd.Flags().BoolP("area", "a", false, "Select area interactively")
	screenshotCmd.Flags().BoolP("annotate", "e", false, "Open annotation tool")
	screenshotCmd.Flags().BoolP("clipboard", "C", false, "Copy to clipboard")
	screenshotCmd.Flags().BoolP("upload", "u", false, "Upload to storage")
	screenshotCmd.Flags().StringP("format", "f", "png", "Image format (png, jpeg)")
	screenshotCmd.Flags().Bool("notify", true, "Show desktop notification")
	screenshotCmd.Flags().Bool("no-notify", false, "Disable notification")
}

func runScreenshot(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	// Build dependencies
	executor := infrastructure.NewSystemExecutor()
	grim := infrastructure.NewGrimAdapter(executor)
	slurp := infrastructure.NewSlurpAdapter(executor)
	clipboard := infrastructure.NewWlClipboardAdapter(executor)
	satty := infrastructure.NewSattyAdapter(executor)

	var storage domain.StorageProvider
	if cfg.Storage.Enabled {
		storage, err = infrastructure.NewS3Adapter(infrastructure.S3Config{
			Endpoint:        cfg.Storage.Endpoint,
			Region:          cfg.Storage.Region,
			AccessKeyID:     cfg.Storage.AccessKeyID,
			SecretAccessKey: cfg.Storage.SecretAccessKey,
			UsePathStyle:    cfg.Storage.UsePathStyle,
			PublicURLBase:   cfg.Storage.PublicURLBase,
		})
		if err != nil {
			return err
		}
	}

	var notification domain.NotificationService
	noNotify, _ := cmd.Flags().GetBool("no-notify")
	if cfg.Notification.Enabled && !noNotify {
		notification = infrastructure.NewNotifySendAdapter(executor)
	}

	uc := usecase.NewScreenshotUseCase(grim, slurp, clipboard, satty, storage, notification)

	// Parse flags
	area, _ := cmd.Flags().GetBool("area")
	annotate, _ := cmd.Flags().GetBool("annotate")
	clipboardFlag, _ := cmd.Flags().GetBool("clipboard")
	upload, _ := cmd.Flags().GetBool("upload")
	format, _ := cmd.Flags().GetString("format")

	input := usecase.ScreenshotInput{
		SelectArea: area,
		Annotate:   annotate,
		Clipboard:  clipboardFlag,
		Upload:     upload,
		OutputDir:  cfg.Output.Directory,
		Pattern:    cfg.Output.Pattern,
		Format:     format,
		Bucket:     cfg.Storage.Bucket,
	}

	result, err := uc.Execute(context.Background(), input)
	if err != nil {
		return err
	}

	if len(result.Warnings) > 0 {
		for _, w := range result.Warnings {
			fmt.Fprintf(os.Stderr, "Warning: %v\n", w)
		}
	}

	fmt.Printf("Screenshot saved: %s\n", result.Path)
	if result.Clipboard {
		fmt.Println("Copied to clipboard")
	}
	if result.URL != "" {
		fmt.Printf("Uploaded: %s\n", result.URL)
	}

	return nil
}
