package domain

import "context"

// CommandExecutor runs system commands
type CommandExecutor interface {
	// Run executes command and returns output
	Run(ctx context.Context, name string, args ...string) ([]byte, error)
	// Start spawns command without waiting
	Start(ctx context.Context, name string, args ...string) (Process, error)
	// IsAvailable checks if command exists in PATH
	IsAvailable(name string) bool
}

// Process represents a running process
type Process interface {
	Wait() error
	Kill() error
	PID() int
}

// CaptureProvider captures screenshots
type CaptureProvider interface {
	// CaptureAll captures all outputs
	CaptureAll(ctx context.Context, opts CaptureOptions) (*Screenshot, error)
	// CaptureArea captures specific geometry
	CaptureArea(ctx context.Context, geometry Geometry, opts CaptureOptions) (*Screenshot, error)
	// CaptureOutput captures specific monitor
	CaptureOutput(ctx context.Context, output string, opts CaptureOptions) (*Screenshot, error)
}

// AreaSelector provides interactive area selection
type AreaSelector interface {
	// SelectArea prompts user to select screen region
	SelectArea(ctx context.Context) (*Geometry, error)
}

// CompositorAdapter provides compositor-specific functionality
type CompositorAdapter interface {
	// Name returns compositor name
	Name() string
	// IsAvailable checks if compositor is active
	IsAvailable() bool
	// ListMonitors returns all monitors
	ListMonitors(ctx context.Context) ([]Monitor, error)
	// GetActiveWindow returns focused window
	GetActiveWindow(ctx context.Context) (*Window, error)
	// GetCurrentMonitor returns monitor with active window
	GetCurrentMonitor(ctx context.Context) (*Monitor, error)
}

// ClipboardManager handles clipboard operations
type ClipboardManager interface {
	// CopyImage copies image data with MIME type
	CopyImage(ctx context.Context, data []byte, mimeType string) error
	// CopyText copies text to clipboard
	CopyText(ctx context.Context, text string) error
	// IsAvailable checks if clipboard tool exists
	IsAvailable() bool
}

// Annotator provides image annotation
type Annotator interface {
	// Annotate opens annotation tool, returns modified path
	Annotate(ctx context.Context, imagePath string) (string, error)
	// IsAvailable checks if annotation tool exists
	IsAvailable() bool
}

// StorageProvider handles cloud storage
type StorageProvider interface {
	// Upload uploads file to storage
	Upload(ctx context.Context, filePath, key string) (*UploadResult, error)
	// IsConfigured checks if storage is properly configured
	IsConfigured() bool
}
