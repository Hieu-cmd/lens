package domain

import "time"

// Screenshot represents a captured screenshot
type Screenshot struct {
	Data      []byte
	Path      string
	Format    string
	Timestamp time.Time
	Geometry  *Geometry
}

// Geometry represents screen area dimensions
type Geometry struct {
	Width, Height, X, Y int
}

// CaptureOptions configures screenshot capture
type CaptureOptions struct {
	OutputPath string
	Format     string
	Geometry   *Geometry
	Clipboard  bool
}

// UploadResult contains storage upload response
type UploadResult struct {
	URL       string
	Key       string
	Bucket    string
	ExpiresAt *time.Time
}
