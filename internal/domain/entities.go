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

// Recording represents a screen recording session
type Recording struct {
	ID        string
	Path      string
	Format    string
	StartTime time.Time
	EndTime   *time.Time
	Audio     bool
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

// RecordOptions configures screen recording
type RecordOptions struct {
	OutputPath string
	Format     string
	Codec      string
	Audio      bool
	Geometry   *Geometry
}

// UploadResult contains storage upload response
type UploadResult struct {
	URL       string
	Key       string
	Bucket    string
	ExpiresAt *time.Time
}
