package domain

import "errors"

var (
	ErrToolNotFound       = errors.New("required tool not found in PATH")
	ErrNotWaylandSession  = errors.New("not running in Wayland session")
	ErrSelectionCancelled = errors.New("area selection cancelled by user")
	ErrUploadFailed       = errors.New("upload to storage failed")
	ErrInvalidGeometry    = errors.New("invalid geometry format")
)
