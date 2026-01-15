package domain

import (
	"fmt"
	"time"
)

// CaptureTarget defines what to capture
type CaptureTarget string

const (
	TargetArea   CaptureTarget = "area"
	TargetWindow CaptureTarget = "window"
	TargetScreen CaptureTarget = "screen"
	TargetAll    CaptureTarget = "all"
)

// ImageFormat defines output format
type ImageFormat string

const (
	FormatPNG  ImageFormat = "png"
	FormatJPEG ImageFormat = "jpeg"
)

// Geometry represents screen area dimensions
type Geometry struct {
	X      int
	Y      int
	Width  int
	Height int
}

// String returns slurp-compatible geometry string
func (g Geometry) String() string {
	return fmt.Sprintf("%d,%d %dx%d", g.X, g.Y, g.Width, g.Height)
}

// Monitor represents a display output
type Monitor struct {
	Name   string
	X      int
	Y      int
	Width  int
	Height int
	Scale  float64
}

// Window represents a compositor window
type Window struct {
	Title   string
	Class   string
	Address string
	X       int
	Y       int
	Width   int
	Height  int
	Monitor string
}

// Screenshot represents a captured image
type Screenshot struct {
	Data      []byte
	Path      string
	Format    ImageFormat
	Timestamp time.Time
	Geometry  *Geometry
}

// CaptureOptions configures screenshot capture
type CaptureOptions struct {
	Format     ImageFormat
	ShowCursor bool
	OutputPath string
}

// UploadResult contains S3 upload response
type UploadResult struct {
	URL    string
	Key    string
	Bucket string
}

// CopyAction defines clipboard copy type
type CopyAction string

const (
	CopyBinary CopyAction = "binary"
	CopyPath   CopyAction = "path"
	CopyURL    CopyAction = "url"
)

// ScreenshotInput is use case input
type ScreenshotInput struct {
	Target      CaptureTarget
	Format      ImageFormat
	Annotate    bool
	Upload      bool
	NoSave      bool
	CopyActions []CopyAction // Ordered list of copy actions
	OpenFile    bool
	OpenFolder  bool
	ShowCursor  bool // Default false, --show-cursor enables
	Delete      bool
	OutputDir   string
	Pattern     string
}

// ScreenshotOutput is use case output
type ScreenshotOutput struct {
	Path     string
	URL      string
	Warnings []string
}
