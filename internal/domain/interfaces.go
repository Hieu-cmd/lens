package domain

import (
	"context"
	"os"
	"time"
)

// CommandExecutor executes system commands
type CommandExecutor interface {
	Execute(name string, args ...string) ([]byte, error)
	ExecuteWithStdin(name string, input []byte, args ...string) error
	StartProcess(name string, args ...string) (Process, error)
}

// Process represents a running process
type Process interface {
	Wait() error
	Signal(sig os.Signal) error
	Pid() int
}

// CaptureProvider captures screenshots
type CaptureProvider interface {
	CaptureScreen(opts CaptureOptions) (*Screenshot, error)
	CaptureArea(geometry Geometry, opts CaptureOptions) (*Screenshot, error)
}

// AreaSelector allows interactive area selection
type AreaSelector interface {
	SelectArea(ctx context.Context) (*Geometry, error)
}

// VideoRecorder manages screen recording
type VideoRecorder interface {
	StartRecording(ctx context.Context, opts RecordOptions) (*Recording, error)
	StopRecording(recordingID string) error
	IsRecording(recordingID string) bool
	GetActiveRecording() (*Recording, error)
}

// ClipboardManager handles clipboard operations
type ClipboardManager interface {
	Copy(data []byte, mimeType string) error
	CopyText(text string) error
	Paste() ([]byte, error)
}

// StorageProvider handles remote storage
type StorageProvider interface {
	Upload(ctx context.Context, bucket, key string, data []byte) (*UploadResult, error)
	GeneratePresignedURL(ctx context.Context, bucket, key string, expiry time.Duration) (string, error)
	Delete(ctx context.Context, bucket, key string) error
}

// Annotator provides image annotation capabilities
type Annotator interface {
	Annotate(ctx context.Context, imageData []byte, outputPath string) error
}
