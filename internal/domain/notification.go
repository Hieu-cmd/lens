package domain

import "context"

// NotificationAction represents an interactive notification button
type NotificationAction struct {
	ID    string
	Label string
}

// NotificationInput contains notification parameters
type NotificationInput struct {
	Title      string
	Body       string
	ImagePath  string
	FilePath   string
	FolderPath string
	URL        string
	Actions    []NotificationAction
	Urgency    string
}

// NotificationService sends desktop notifications
type NotificationService interface {
	Notify(ctx context.Context, input NotificationInput) error
	NotifyAsync(input NotificationInput) error
	IsAvailable() bool
}
