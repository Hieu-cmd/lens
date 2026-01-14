package usecase

import (
	"context"
	"fmt"
	"path/filepath"
	"time"

	"github.com/Hieu-cmd/lens/internal/config"
	"github.com/Hieu-cmd/lens/internal/domain"
	"github.com/Hieu-cmd/lens/internal/infrastructure"
)

// ScreenshotUseCase orchestrates screenshot capture workflow
type ScreenshotUseCase struct {
	capture      domain.CaptureProvider
	selector     domain.AreaSelector
	clipboard    domain.ClipboardManager
	annotator    domain.Annotator
	storage      domain.StorageProvider
	notification domain.NotificationService
}

// NewScreenshotUseCase creates a new ScreenshotUseCase
func NewScreenshotUseCase(
	capture domain.CaptureProvider,
	selector domain.AreaSelector,
	clipboard domain.ClipboardManager,
	annotator domain.Annotator,
	storage domain.StorageProvider,
	notification domain.NotificationService,
) *ScreenshotUseCase {
	return &ScreenshotUseCase{
		capture:      capture,
		selector:     selector,
		clipboard:    clipboard,
		annotator:    annotator,
		storage:      storage,
		notification: notification,
	}
}

// ScreenshotInput defines input parameters for screenshot capture
type ScreenshotInput struct {
	SelectArea bool
	Annotate   bool
	Clipboard  bool
	Upload     bool
	OutputDir  string
	Pattern    string
	Format     string
	Bucket     string
}

// ScreenshotOutput contains the result of screenshot capture
type ScreenshotOutput struct {
	Path      string
	URL       string
	Clipboard bool
	Warnings  []error
}

// Execute runs the screenshot capture workflow
func (u *ScreenshotUseCase) Execute(ctx context.Context, input ScreenshotInput) (*ScreenshotOutput, error) {
	var geometry *domain.Geometry
	var err error

	// 1. Area selection (optional)
	if input.SelectArea {
		geometry, err = u.selector.SelectArea(ctx)
		if err != nil {
			return nil, err
		}
	}

	// 2. Generate output path using pattern
	outputPath, err := config.GenerateOutputPath(
		input.OutputDir, input.Pattern, input.Format, time.Now())
	if err != nil {
		return nil, err
	}

	opts := domain.CaptureOptions{OutputPath: outputPath, Format: input.Format}

	// 3. Capture
	var screenshot *domain.Screenshot
	if geometry != nil {
		screenshot, err = u.capture.CaptureArea(*geometry, opts)
	} else {
		screenshot, err = u.capture.CaptureScreen(opts)
	}
	if err != nil {
		return nil, err
	}

	// 4. Annotation (optional)
	if input.Annotate && u.annotator != nil {
		if err := u.annotator.Annotate(ctx, screenshot.Data, outputPath); err != nil {
			return nil, err
		}
	}

	result := &ScreenshotOutput{Path: outputPath}

	// 5. Clipboard with explicit MIME type
	if input.Clipboard && u.clipboard != nil {
		mimeType := infrastructure.GetMimeType(input.Format)
		if err := u.clipboard.Copy(screenshot.Data, mimeType); err != nil {
			return nil, err
		}
		result.Clipboard = true
	}

	// 6. Upload (optional)
	if input.Upload && u.storage != nil {
		key := "screenshots/" + filepath.Base(outputPath)
		uploadResult, err := u.storage.Upload(ctx, input.Bucket, key, screenshot.Data)
		if err != nil {
			result.Warnings = append(result.Warnings, fmt.Errorf("upload failed: %w", err))
		} else {
			if uploadResult.URL != "" {
				result.URL = uploadResult.URL
			} else {
				result.URL, _ = u.storage.GeneratePresignedURL(ctx, input.Bucket, key, 24*time.Hour)
			}
		}
	}

	// 7. Notification (async)
	if u.notification != nil && u.notification.IsAvailable() {
		notifInput := domain.NotificationInput{
			Title:      "Screenshot Captured",
			Body:       result.Path,
			ImagePath:  result.Path,
			FilePath:   result.Path,
			FolderPath: filepath.Dir(result.Path),
			Actions: []domain.NotificationAction{
				{ID: "open", Label: "Open"},
				{ID: "folder", Label: "Open Folder"},
			},
		}
		if result.URL != "" {
			notifInput.URL = result.URL
			notifInput.Actions = append(notifInput.Actions,
				domain.NotificationAction{ID: "url", Label: "Copy URL"})
		}
		_ = u.notification.NotifyAsync(notifInput)
	}

	return result, nil
}
