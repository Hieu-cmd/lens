package infrastructure

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/Hieu-cmd/lens/internal/domain"
)

// NotifySendAdapter implements NotificationService using notify-send
type NotifySendAdapter struct {
	executor domain.CommandExecutor
}

// NewNotifySendAdapter creates a new NotifySendAdapter
func NewNotifySendAdapter(executor domain.CommandExecutor) *NotifySendAdapter {
	return &NotifySendAdapter{executor: executor}
}

// IsAvailable checks if notify-send is available
func (n *NotifySendAdapter) IsAvailable() bool {
	_, err := exec.LookPath("notify-send")
	return err == nil
}

// Notify sends a blocking notification (for testing)
func (n *NotifySendAdapter) Notify(ctx context.Context, input domain.NotificationInput) error {
	args := n.buildArgs(input, false)
	_, err := n.executor.Execute("notify-send", args...)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Warning: notification failed: %v\n", err)
	}
	return nil // Don't fail command
}

// NotifyAsync sends a non-blocking notification with action handling
func (n *NotifySendAdapter) NotifyAsync(input domain.NotificationInput) error {
	if !n.IsAvailable() {
		return nil
	}

	args := n.buildArgs(input, len(input.Actions) > 0)
	cmd := exec.Command("notify-send", args...)

	// Detach from parent process
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Setpgid: true,
		Pgid:    0,
	}

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil
	}

	if err := cmd.Start(); err != nil {
		fmt.Fprintf(os.Stderr, "Warning: notification failed: %v\n", err)
		return nil
	}

	// Background goroutine for action handling
	go func() {
		defer func() { _ = cmd.Wait() }()
		buf := make([]byte, 256)
		bytesRead, _ := stdout.Read(buf)
		if bytesRead > 0 {
			actionID := strings.TrimSpace(string(buf[:bytesRead]))
			n.handleAction(actionID, input)
		}
	}()

	return nil
}

func (n *NotifySendAdapter) handleAction(actionID string, input domain.NotificationInput) {
	switch actionID {
	case "open":
		if input.FilePath != "" {
			_ = exec.Command("xdg-open", input.FilePath).Start()
		}
	case "folder":
		folder := input.FolderPath
		if folder == "" && input.FilePath != "" {
			folder = filepath.Dir(input.FilePath)
		}
		if folder != "" {
			_ = exec.Command("xdg-open", folder).Start()
		}
	case "url":
		if input.URL != "" {
			_ = exec.Command("wl-copy", input.URL).Run()
		}
	}
}

func (n *NotifySendAdapter) buildArgs(input domain.NotificationInput, wait bool) []string {
	args := []string{"-a", "Lens"}

	if wait {
		args = append(args, "--wait")
	}

	if input.Urgency != "" {
		args = append(args, "-u", input.Urgency)
	}

	if input.ImagePath != "" {
		args = append(args, "-i", input.ImagePath)
	}

	for _, action := range input.Actions {
		args = append(args, "--action", fmt.Sprintf("%s=%s", action.ID, action.Label))
	}

	args = append(args, input.Title)
	if input.Body != "" {
		args = append(args, input.Body)
	}

	return args
}
