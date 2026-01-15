package executor

import (
	"context"
	"os/exec"

	"github.com/Hieu-cmd/lens/internal/domain"
)

// SystemExecutor wraps exec.Command for system calls
type SystemExecutor struct{}

// New creates a new SystemExecutor
func New() *SystemExecutor {
	return &SystemExecutor{}
}

// Run executes command and returns output
func (e *SystemExecutor) Run(ctx context.Context, name string, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	return cmd.CombinedOutput()
}

// Start spawns command without waiting
func (e *SystemExecutor) Start(ctx context.Context, name string, args ...string) (domain.Process, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	return &systemProcess{cmd: cmd}, nil
}

// IsAvailable checks if command exists in PATH
func (e *SystemExecutor) IsAvailable(name string) bool {
	_, err := exec.LookPath(name)
	return err == nil
}

// systemProcess wraps exec.Cmd process
type systemProcess struct {
	cmd *exec.Cmd
}

func (p *systemProcess) Wait() error { return p.cmd.Wait() }
func (p *systemProcess) Kill() error { return p.cmd.Process.Kill() }
func (p *systemProcess) PID() int    { return p.cmd.Process.Pid }

var _ domain.CommandExecutor = (*SystemExecutor)(nil)
