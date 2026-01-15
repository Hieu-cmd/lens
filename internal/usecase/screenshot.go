package usecase

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/Hieu-cmd/lens/internal/config"
	"github.com/Hieu-cmd/lens/internal/domain"
)

// ScreenshotUseCase orchestrates screenshot workflow
type ScreenshotUseCase struct {
	capture    domain.CaptureProvider
	selector   domain.AreaSelector
	compositor domain.CompositorAdapter
	clipboard  domain.ClipboardManager
	annotator  domain.Annotator
	storage    domain.StorageProvider
	config     *config.Config
}

// NewScreenshotUseCase creates a new ScreenshotUseCase
func NewScreenshotUseCase(
	capture domain.CaptureProvider,
	selector domain.AreaSelector,
	compositor domain.CompositorAdapter,
	clipboard domain.ClipboardManager,
	annotator domain.Annotator,
	storage domain.StorageProvider,
	cfg *config.Config,
) *ScreenshotUseCase {
	return &ScreenshotUseCase{
		capture:    capture,
		selector:   selector,
		compositor: compositor,
		clipboard:  clipboard,
		annotator:  annotator,
		storage:    storage,
		config:     cfg,
	}
}

// Execute runs the screenshot workflow
func (u *ScreenshotUseCase) Execute(ctx context.Context, input *domain.ScreenshotInput) (*domain.ScreenshotOutput, error) {
	output := &domain.ScreenshotOutput{}
	now := time.Now()

	// 1. Resolve geometry based on target
	geometry, outputName, err := u.resolveTarget(ctx, input.Target)
	if err != nil {
		return nil, err
	}

	// 2. Generate output path (unless --no-save)
	var outputPath string
	format := input.Format
	if format == "" {
		format = domain.ImageFormat(u.config.Capture.Format)
	}

	if !input.NoSave {
		baseDir := input.OutputDir
		if baseDir == "" {
			baseDir = u.config.Capture.Directory
		}
		pattern := input.Pattern
		if pattern == "" {
			pattern = u.config.Capture.Pattern
		}

		outputPath = config.GeneratePath(baseDir, pattern, string(format), now)
		if err := config.EnsureDir(outputPath); err != nil {
			return nil, fmt.Errorf("failed to create output directory: %w", err)
		}
	} else {
		// For --no-save, use temp file
		outputPath = fmt.Sprintf("/tmp/lens_%d.%s", now.UnixNano(), format)
	}

	// 3. Build capture options
	captureOpts := domain.CaptureOptions{
		Format:     format,
		ShowCursor: input.ShowCursor, // Default false, --show-cursor enables
		OutputPath: outputPath,
	}

	// 4. Capture screenshot
	screenshot, err := u.captureScreenshot(ctx, geometry, outputName, captureOpts)
	if err != nil {
		return nil, err
	}

	// 5. Annotate (optional)
	if input.Annotate {
		if u.annotator != nil && u.annotator.IsAvailable() {
			_, err := u.annotator.Annotate(ctx, screenshot.Path)
			if err != nil {
				output.Warnings = append(output.Warnings, fmt.Sprintf("annotation failed: %v", err))
			} else {
				// Re-read file after annotation
				screenshot.Data, _ = os.ReadFile(screenshot.Path)
			}
		} else {
			output.Warnings = append(output.Warnings, "swappy not available, skipping annotation")
		}
	}

	// 6. Upload (optional)
	var uploadURL string
	if input.Upload {
		if u.storage != nil && u.storage.IsConfigured() {
			key := config.ExpandPattern(u.config.Capture.Pattern, now) + "." + string(format)
			result, err := u.storage.Upload(ctx, screenshot.Path, key)
			if err != nil {
				output.Warnings = append(output.Warnings, fmt.Sprintf("upload failed: %v", err))
			} else {
				uploadURL = result.URL
			}
		} else {
			output.Warnings = append(output.Warnings, "storage not configured, skipping upload")
		}
	}

	// 7. Execute copy actions in order
	for _, action := range input.CopyActions {
		err := u.executeCopyAction(ctx, action, screenshot, uploadURL, input.NoSave)
		if err != nil {
			output.Warnings = append(output.Warnings, err.Error())
		}
	}

	// 8. Open file/folder (optional)
	if input.OpenFile && !input.NoSave {
		exec.Command("xdg-open", screenshot.Path).Start()
	}
	if input.OpenFolder && !input.NoSave {
		exec.Command("xdg-open", filepath.Dir(screenshot.Path)).Start()
	}

	// 9. Delete file if requested
	if input.Delete && !input.NoSave {
		os.Remove(screenshot.Path)
	}

	// 10. Set output
	if !input.NoSave && !input.Delete {
		output.Path = screenshot.Path
	}
	output.URL = uploadURL

	return output, nil
}

// resolveTarget resolves geometry/output based on capture target
func (u *ScreenshotUseCase) resolveTarget(ctx context.Context, target domain.CaptureTarget) (*domain.Geometry, string, error) {
	switch target {
	case domain.TargetAll:
		return nil, "", nil

	case domain.TargetArea:
		geometry, err := u.selector.SelectArea(ctx)
		if err != nil {
			return nil, "", err
		}
		return geometry, "", nil

	case domain.TargetWindow:
		if u.compositor == nil || !u.compositor.IsAvailable() {
			return nil, "", domain.ErrCompositorNotSupported
		}
		window, err := u.compositor.GetActiveWindow(ctx)
		if err != nil {
			return nil, "", err
		}
		geometry := &domain.Geometry{
			X:      window.X,
			Y:      window.Y,
			Width:  window.Width,
			Height: window.Height,
		}
		return geometry, "", nil

	case domain.TargetScreen:
		if u.compositor == nil || !u.compositor.IsAvailable() {
			return nil, "", domain.ErrCompositorNotSupported
		}
		monitor, err := u.compositor.GetCurrentMonitor(ctx)
		if err != nil {
			return nil, "", err
		}
		// Use output name for grim -o
		return nil, monitor.Name, nil

	default:
		return nil, "", domain.ErrInvalidTarget
	}
}

// captureScreenshot captures based on geometry or output
func (u *ScreenshotUseCase) captureScreenshot(
	ctx context.Context,
	geometry *domain.Geometry,
	outputName string,
	opts domain.CaptureOptions,
) (*domain.Screenshot, error) {
	if geometry != nil {
		return u.capture.CaptureArea(ctx, *geometry, opts)
	}
	if outputName != "" {
		return u.capture.CaptureOutput(ctx, outputName, opts)
	}
	return u.capture.CaptureAll(ctx, opts)
}

// executeCopyAction performs a single clipboard copy action
func (u *ScreenshotUseCase) executeCopyAction(
	ctx context.Context,
	action domain.CopyAction,
	screenshot *domain.Screenshot,
	uploadURL string,
	noSave bool,
) error {
	if u.clipboard == nil || !u.clipboard.IsAvailable() {
		return fmt.Errorf("clipboard not available, skipping %s", action)
	}

	switch action {
	case domain.CopyBinary:
		mimeType := "image/png"
		if screenshot.Format == domain.FormatJPEG {
			mimeType = "image/jpeg"
		}
		if err := u.clipboard.CopyImage(ctx, screenshot.Data, mimeType); err != nil {
			return fmt.Errorf("copy-binary failed: %w", err)
		}

	case domain.CopyPath:
		if noSave {
			return domain.ErrNoPathToCopy
		}
		if err := u.clipboard.CopyText(ctx, screenshot.Path); err != nil {
			return fmt.Errorf("copy-path failed: %w", err)
		}

	case domain.CopyURL:
		if uploadURL == "" {
			return domain.ErrNoURLToCopy
		}
		if err := u.clipboard.CopyText(ctx, uploadURL); err != nil {
			return fmt.Errorf("copy-url failed: %w", err)
		}
	}

	return nil
}
