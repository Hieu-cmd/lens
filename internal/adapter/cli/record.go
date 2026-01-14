package cli

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/spf13/cobra"

	"github.com/Hieu-cmd/lens/internal/config"
	"github.com/Hieu-cmd/lens/internal/domain"
	"github.com/Hieu-cmd/lens/internal/infrastructure"
	"github.com/Hieu-cmd/lens/internal/usecase"
)

var recordCmd = &cobra.Command{
	Use:     "record",
	Aliases: []string{"rec"},
	Short:   "Record screen video",
	RunE:    runRecord,
}

var recordStartCmd = &cobra.Command{
	Use:   "start",
	Short: "Start recording",
	RunE:  runRecordStart,
}

var recordStopCmd = &cobra.Command{
	Use:   "stop",
	Short: "Stop recording",
	RunE:  runRecordStop,
}

var recordStatusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show recording status",
	RunE:  runRecordStatus,
}

func init() {
	rootCmd.AddCommand(recordCmd)
	recordCmd.AddCommand(recordStartCmd)
	recordCmd.AddCommand(recordStopCmd)
	recordCmd.AddCommand(recordStatusCmd)

	// Flags for record (toggle) and start
	for _, cmd := range []*cobra.Command{recordCmd, recordStartCmd} {
		cmd.Flags().BoolP("area", "a", false, "Select area interactively")
		cmd.Flags().BoolP("audio", "A", false, "Include audio")
		cmd.Flags().StringP("format", "f", "", "Video format (mp4, mkv, webm)")
		cmd.Flags().StringP("codec", "c", "", "Video codec (h264, hevc, vp9)")
		cmd.Flags().Bool("no-notify", false, "Disable notification")
	}

	// Flags for stop
	recordStopCmd.Flags().BoolP("upload", "u", false, "Upload to storage")
	recordStopCmd.Flags().Bool("no-notify", false, "Disable notification")
}

func buildRecordingUseCase(cfg *config.Config, executor domain.CommandExecutor, noNotify bool) (*usecase.RecordingUseCase, error) {
	slurp := infrastructure.NewSlurpAdapter(executor)
	clipboard := infrastructure.NewWlClipboardAdapter(executor)
	recorder := infrastructure.NewWfRecorderAdapter(executor)

	var storage domain.StorageProvider
	var err error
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
			return nil, err
		}
	}

	var notification domain.NotificationService
	if cfg.Notification.Enabled && !noNotify {
		notification = infrastructure.NewNotifySendAdapter(executor)
	}

	return usecase.NewRecordingUseCase(recorder, slurp, clipboard, storage, notification), nil
}

// runRecord implements toggle behavior
func runRecord(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	noNotify, _ := cmd.Flags().GetBool("no-notify")
	executor := infrastructure.NewSystemExecutor()
	uc, err := buildRecordingUseCase(cfg, executor, noNotify)
	if err != nil {
		return err
	}

	// Check current status for toggle
	recording, _ := uc.Status()
	if recording != nil {
		return stopRecording(cmd, cfg, uc)
	}
	return startRecording(cmd, cfg, uc)
}

func runRecordStart(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	noNotify, _ := cmd.Flags().GetBool("no-notify")
	executor := infrastructure.NewSystemExecutor()
	uc, err := buildRecordingUseCase(cfg, executor, noNotify)
	if err != nil {
		return err
	}

	return startRecording(cmd, cfg, uc)
}

func startRecording(cmd *cobra.Command, cfg *config.Config, uc *usecase.RecordingUseCase) error {
	area, _ := cmd.Flags().GetBool("area")
	audio, _ := cmd.Flags().GetBool("audio")
	format, _ := cmd.Flags().GetString("format")
	codec, _ := cmd.Flags().GetString("codec")

	if format == "" {
		format = cfg.Recording.Format
	}
	if codec == "" {
		codec = cfg.Recording.Codec
	}

	input := usecase.StartRecordingInput{
		SelectArea: area,
		Audio:      audio || cfg.Recording.Audio,
		OutputDir:  cfg.Recording.Directory,
		Pattern:    cfg.Output.Pattern,
		Format:     format,
		Codec:      codec,
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Handle signals for graceful stop
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	result, err := uc.Start(ctx, input)
	if err != nil {
		return err
	}

	fmt.Printf("Recording started: %s\n", result.Path)
	fmt.Println("Press Ctrl+C to stop or run 'lens record stop'")

	// Wait for signal
	<-sigChan
	signal.Stop(sigChan)

	stopInput := usecase.StopRecordingInput{
		RecordingID: result.RecordingID,
	}
	stopResult, err := uc.Stop(ctx, stopInput)
	if err != nil {
		return err
	}

	fmt.Printf("\nRecording saved: %s\n", stopResult.Path)
	if stopResult.Duration > 0 {
		fmt.Printf("Duration: %s\n", stopResult.Duration.Round(1e9))
	}

	return nil
}

func runRecordStop(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	noNotify, _ := cmd.Flags().GetBool("no-notify")
	executor := infrastructure.NewSystemExecutor()
	uc, err := buildRecordingUseCase(cfg, executor, noNotify)
	if err != nil {
		return err
	}

	return stopRecording(cmd, cfg, uc)
}

func stopRecording(cmd *cobra.Command, cfg *config.Config, uc *usecase.RecordingUseCase) error {
	upload, _ := cmd.Flags().GetBool("upload")

	input := usecase.StopRecordingInput{
		Upload: upload,
		Bucket: cfg.Storage.Bucket,
	}

	result, err := uc.Stop(context.Background(), input)
	if err != nil {
		return err
	}

	if len(result.Warnings) > 0 {
		for _, w := range result.Warnings {
			fmt.Fprintf(os.Stderr, "Warning: %v\n", w)
		}
	}

	fmt.Printf("Recording saved: %s\n", result.Path)
	if result.Duration > 0 {
		fmt.Printf("Duration: %s\n", result.Duration.Round(1e9))
	}
	if result.URL != "" {
		fmt.Printf("Uploaded: %s\n", result.URL)
	}

	return nil
}

func runRecordStatus(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	executor := infrastructure.NewSystemExecutor()
	uc, err := buildRecordingUseCase(cfg, executor, true)
	if err != nil {
		return err
	}

	recording, err := uc.Status()
	if err != nil {
		return err
	}

	if recording == nil {
		fmt.Println("No active recording")
		return nil
	}

	fmt.Printf("Recording in progress:\n")
	fmt.Printf("  ID: %s\n", recording.ID)
	fmt.Printf("  Path: %s\n", recording.Path)
	fmt.Printf("  Started: %s\n", recording.StartTime.Format("15:04:05"))

	return nil
}
