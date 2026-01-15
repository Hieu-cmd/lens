package domain

import "errors"

var (
	// Environment errors
	ErrNotWaylandSession = errors.New("not running in Wayland session")
	ErrToolNotFound      = errors.New("required tool not found in PATH")

	// Capture errors
	ErrCapturesFailed     = errors.New("screenshot capture failed")
	ErrSelectionCancelled = errors.New("area selection cancelled by user")
	ErrInvalidGeometry    = errors.New("invalid geometry format")
	ErrInvalidTarget      = errors.New("invalid capture target")

	// Compositor errors
	ErrCompositorNotSupported = errors.New("compositor not supported, use -t area for manual selection")
	ErrNoActiveWindow         = errors.New("no active window found")
	ErrNoMonitorFound         = errors.New("no monitor found")

	// Storage errors
	ErrStorageNotConfigured = errors.New("storage not configured")
	ErrUploadFailed         = errors.New("upload to storage failed")

	// Clipboard errors
	ErrClipboardNotAvailable = errors.New("clipboard tool not available")
	ErrCopyFailed            = errors.New("clipboard copy failed")

	// File errors
	ErrNoPathToCopy = errors.New("no file path to copy (--no-save used)")
	ErrNoURLToCopy  = errors.New("no URL to copy (--upload not used)")

	// Config errors
	ErrConfigNotFound    = errors.New("config file not found")
	ErrInvalidConfig     = errors.New("invalid configuration")
	ErrDirectoryRequired = errors.New("capture.directory cannot be empty")
)
