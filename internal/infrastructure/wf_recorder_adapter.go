package infrastructure

import (
	"context"
	"os"
	"syscall"
	"time"

	"github.com/google/uuid"

	"github.com/Hieu-cmd/lens/internal/domain"
)

// WfRecorderAdapter implements VideoRecorder using wf-recorder
type WfRecorderAdapter struct {
	executor domain.CommandExecutor
}

// NewWfRecorderAdapter creates a new WfRecorderAdapter
func NewWfRecorderAdapter(executor domain.CommandExecutor) *WfRecorderAdapter {
	return &WfRecorderAdapter{executor: executor}
}

// StartRecording starts a new recording session
func (w *WfRecorderAdapter) StartRecording(ctx context.Context, opts domain.RecordOptions) (*domain.Recording, error) {
	// Try to acquire lock - if nil, another recording is in progress
	lock, err := tryAcquireLock()
	if err != nil {
		return nil, err
	}
	if lock == nil {
		return nil, domain.ErrRecordingInProgress
	}
	defer lock.Close()

	// Check for stale recording
	state, _ := lock.ReadState()
	if state != nil && IsProcessRunning(state.PID) {
		return nil, domain.ErrRecordingInProgress
	}

	// Build wf-recorder args
	args := []string{"-f", opts.OutputPath}
	if opts.Codec != "" {
		args = append(args, "-c", opts.Codec)
	}
	if opts.Audio {
		args = append(args, "-a")
	}
	if opts.Geometry != nil {
		args = append(args, "-g", geometryToString(*opts.Geometry))
	}

	// Start wf-recorder process
	proc, err := w.executor.StartProcess("wf-recorder", args...)
	if err != nil {
		return nil, err
	}

	recordingID := uuid.New().String()
	now := time.Now()

	// Write state to lock file
	newState := RecordingState{
		ID:        recordingID,
		PID:       proc.Pid(),
		Path:      opts.OutputPath,
		StartTime: now.Format(time.RFC3339),
	}
	if err := lock.WriteState(newState); err != nil {
		_ = proc.Signal(syscall.SIGTERM)
		return nil, err
	}

	return &domain.Recording{
		ID:        recordingID,
		Path:      opts.OutputPath,
		Format:    opts.Format,
		StartTime: now,
		Audio:     opts.Audio,
	}, nil
}

// StopRecording stops a recording by ID
func (w *WfRecorderAdapter) StopRecording(recordingID string) error {
	lock, err := acquireLock()
	if err != nil {
		return err
	}
	defer lock.Close()

	state, err := lock.ReadState()
	if err != nil || state == nil {
		return domain.ErrRecordingNotFound
	}

	if state.ID != recordingID {
		return domain.ErrRecordingNotFound
	}

	// Send SIGINT to gracefully stop wf-recorder
	proc, err := os.FindProcess(state.PID)
	if err != nil {
		return domain.ErrRecordingNotFound
	}

	if err := proc.Signal(syscall.SIGINT); err != nil {
		return err
	}

	// Clean up lock file
	_ = RemoveLockFile()
	return nil
}

// IsRecording checks if a specific recording is active
func (w *WfRecorderAdapter) IsRecording(recordingID string) bool {
	lock, err := acquireLock()
	if err != nil {
		return false
	}
	defer lock.Close()

	state, err := lock.ReadState()
	if err != nil || state == nil {
		return false
	}

	return state.ID == recordingID && IsProcessRunning(state.PID)
}

// GetActiveRecording returns current active recording if any
func (w *WfRecorderAdapter) GetActiveRecording() (*domain.Recording, error) {
	lock, err := acquireLock()
	if err != nil {
		return nil, err
	}
	defer lock.Close()

	state, err := lock.ReadState()
	if err != nil {
		return nil, err
	}
	if state == nil {
		return nil, nil
	}

	if !IsProcessRunning(state.PID) {
		_ = RemoveLockFile()
		return nil, nil
	}

	return state.ToRecording()
}
