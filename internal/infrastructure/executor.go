package infrastructure

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"sync"
	"syscall"
)

// Process represents a running process
type Process interface {
	Wait() error
	Signal(sig os.Signal) error
	Pid() int
}

// SystemExecutor executes system commands
type SystemExecutor struct{}

// NewSystemExecutor creates a new SystemExecutor
func NewSystemExecutor() *SystemExecutor {
	return &SystemExecutor{}
}

// Execute runs a command and returns combined output
func (e *SystemExecutor) Execute(name string, args ...string) ([]byte, error) {
	cmd := exec.Command(name, args...)
	return cmd.CombinedOutput()
}

// ExecuteWithStdin runs a command with stdin input
func (e *SystemExecutor) ExecuteWithStdin(name string, input []byte, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Stdin = bytes.NewReader(input)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

// StartProcess starts a process in background
func (e *SystemExecutor) StartProcess(name string, args ...string) (Process, error) {
	cmd := exec.Command(name, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true, Pdeathsig: syscall.SIGTERM}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	return &SystemProcess{cmd: cmd}, nil
}

// SystemProcess wraps exec.Cmd as a Process
type SystemProcess struct {
	cmd *exec.Cmd
	mu  sync.Mutex
}

// Wait waits for the process to complete
func (p *SystemProcess) Wait() error {
	return p.cmd.Wait()
}

// Signal sends a signal to the process
func (p *SystemProcess) Signal(sig os.Signal) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.cmd.Process == nil {
		return errors.New("process not started")
	}
	return p.cmd.Process.Signal(sig)
}

// Pid returns the process ID
func (p *SystemProcess) Pid() int {
	if p.cmd.Process == nil {
		return 0
	}
	return p.cmd.Process.Pid
}
