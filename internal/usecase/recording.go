package usecase

import (
	"context"
	"fmt"
	"path/filepath"
	"time"

	"github.com/Hieu-cmd/lens/internal/config"
	"github.com/Hieu-cmd/lens/internal/domain"
)

// RecordingUseCase orchestrates video recording workflow
type RecordingUseCase struct {
	recorder     domain.VideoRecorder
	selector     domain.AreaSelector
	clipboard    domain.ClipboardManager
	storage      domain.StorageProvider
	notification domain.NotificationService
}

// NewRecordingUseCase creates a new RecordingUseCase
func NewRecordingUseCase(
	recorder domain.VideoRecorder,
	selector domain.AreaSelector,
	clipboard domain.ClipboardManager,
	storage domain.StorageProvider,
	notification domain.NotificationService,
) *RecordingUseCase {
	return &RecordingUseCase{
		recorder:     recorder,
		selector:     selector,
		clipboard:    clipboard,
		storage:      storage,
		notification: notification,
	}
}

// StartRecordingInput defines input for starting a recording
type StartRecordingInput struct {
	SelectArea bool
	Audio      bool
	OutputDir  string
	Pattern    string
	Format     string
	Codec      string
}

// StartRecordingOutput contains the result of starting a recording
type StartRecordingOutput struct {
	RecordingID string
	Path        string
}

// StopRecordingInput defines input for stopping a recording
type StopRecordingInput struct {
	RecordingID string
	Upload      bool
	Bucket      string
}

// StopRecordingOutput contains the result of stopping a recording
type StopRecordingOutput struct {
	Path     string
	URL      string
	Duration time.Duration
	Warnings []error
}

// Start begins a new recording session
func (u *RecordingUseCase) Start(ctx context.Context, input StartRecordingInput) (*StartRecordingOutput, error) {
	var geometry *domain.Geometry
	var err error

	// 1. Check if already recording
	existing, err := u.recorder.GetActiveRecording()
	if err == nil && existing != nil {
		return nil, domain.ErrRecordingInProgress
	}

	// 2. Area selection (optional)
	if input.SelectArea {
		geometry, err = u.selector.SelectArea(ctx)
		if err != nil {
			return nil, err
		}
	}

	// 3. Generate output path
	outputPath, err := config.GenerateOutputPath(
		input.OutputDir, input.Pattern, input.Format, time.Now())
	if err != nil {
		return nil, err
	}

	// 4. Start recording
	opts := domain.RecordOptions{
		OutputPath: outputPath,
		Format:     input.Format,
		Codec:      input.Codec,
		Audio:      input.Audio,
		Geometry:   geometry,
	}

	recording, err := u.recorder.StartRecording(ctx, opts)
	if err != nil {
		return nil, err
	}

	return &StartRecordingOutput{
		RecordingID: recording.ID,
		Path:        recording.Path,
	}, nil
}

// Stop ends an active recording session
func (u *RecordingUseCase) Stop(ctx context.Context, input StopRecordingInput) (*StopRecordingOutput, error) {
	// 1. Get active recording
	recording, err := u.recorder.GetActiveRecording()
	if err != nil {
		return nil, err
	}
	if recording == nil {
		return nil, domain.ErrRecordingNotFound
	}

	// 2. Stop recording
	if err := u.recorder.StopRecording(recording.ID); err != nil {
		return nil, err
	}

	result := &StopRecordingOutput{
		Path: recording.Path,
	}

	// Calculate duration if end time available
	if recording.EndTime != nil {
		result.Duration = recording.EndTime.Sub(recording.StartTime)
	}

	// 3. Upload (optional)
	if input.Upload && u.storage != nil {
		// Read the recorded file
		// Note: For large files, we'd want streaming upload
		key := "recordings/" + filepath.Base(recording.Path)
		// For now, skip actual upload - would need file read
		result.Warnings = append(result.Warnings,
			fmt.Errorf("upload not implemented for recordings"))
		_ = key // silence unused
	}

	// 4. Notification (async)
	if u.notification != nil && u.notification.IsAvailable() {
		body := recording.Path
		if result.Duration > 0 {
			body = fmt.Sprintf("%s (%s)", recording.Path, result.Duration.Round(time.Second))
		}

		notifInput := domain.NotificationInput{
			Title:      "Recording Saved",
			Body:       body,
			FilePath:   recording.Path,
			FolderPath: filepath.Dir(recording.Path),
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

// Toggle starts or stops recording based on current state
func (u *RecordingUseCase) Toggle(ctx context.Context, startInput StartRecordingInput, stopInput StopRecordingInput) (interface{}, error) {
	recording, _ := u.recorder.GetActiveRecording()
	if recording != nil {
		return u.Stop(ctx, stopInput)
	}
	return u.Start(ctx, startInput)
}

// Status returns the current recording status
func (u *RecordingUseCase) Status() (*domain.Recording, error) {
	return u.recorder.GetActiveRecording()
}
