package domain

import "errors"

var (
	ErrToolNotFound        = errors.New("required tool not found in PATH")
	ErrNotWaylandSession   = errors.New("not running in Wayland session")
	ErrSelectionCancelled  = errors.New("area selection cancelled by user")
	ErrRecordingNotFound   = errors.New("recording session not found")
	ErrRecordingInProgress = errors.New("recording already in progress")
	ErrUploadFailed        = errors.New("upload to storage failed")
	ErrInvalidGeometry     = errors.New("invalid geometry format")
)
