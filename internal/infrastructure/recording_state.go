package infrastructure

import (
	"encoding/json"
	"os"
	"path/filepath"
	"syscall"
	"time"

	"github.com/Hieu-cmd/lens/internal/domain"
)

// RecordingState represents persisted recording state
type RecordingState struct {
	ID        string `json:"id"`
	PID       int    `json:"pid"`
	Path      string `json:"path"`
	StartTime string `json:"start_time"`
}

func getLockFilePath() string {
	if dir := os.Getenv("XDG_RUNTIME_DIR"); dir != "" {
		return filepath.Join(dir, "lens.lock")
	}
	return "/tmp/lens.lock"
}

type lockFile struct {
	file *os.File
}

// acquireLock gets an exclusive lock (blocks until available)
func acquireLock() (*lockFile, error) {
	f, err := os.OpenFile(getLockFilePath(), os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, err
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX); err != nil {
		f.Close()
		return nil, err
	}
	return &lockFile{file: f}, nil
}

// tryAcquireLock attempts to get lock without blocking
func tryAcquireLock() (*lockFile, error) {
	f, err := os.OpenFile(getLockFilePath(), os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, err
	}
	err = syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
	if err != nil {
		f.Close()
		if err == syscall.EWOULDBLOCK {
			return nil, nil // Lock held by another process
		}
		return nil, err
	}
	return &lockFile{file: f}, nil
}

func (l *lockFile) Close() error {
	return l.file.Close()
}

// ReadState reads recording state from lock file
func (l *lockFile) ReadState() (*RecordingState, error) {
	if _, err := l.file.Seek(0, 0); err != nil {
		return nil, err
	}

	stat, err := l.file.Stat()
	if err != nil {
		return nil, err
	}
	if stat.Size() == 0 {
		return nil, nil
	}

	var state RecordingState
	if err := json.NewDecoder(l.file).Decode(&state); err != nil {
		return nil, err
	}
	return &state, nil
}

// WriteState writes recording state to lock file
func (l *lockFile) WriteState(state RecordingState) error {
	if err := l.file.Truncate(0); err != nil {
		return err
	}
	if _, err := l.file.Seek(0, 0); err != nil {
		return err
	}
	return json.NewEncoder(l.file).Encode(state)
}

// RemoveLockFile removes the lock file
func RemoveLockFile() error {
	return os.Remove(getLockFilePath())
}

// IsProcessRunning checks if process with given PID is running
func IsProcessRunning(pid int) bool {
	process, err := os.FindProcess(pid)
	if err != nil {
		return false
	}
	err = process.Signal(syscall.Signal(0))
	return err == nil
}

// ToRecording converts RecordingState to domain.Recording
func (s *RecordingState) ToRecording() (*domain.Recording, error) {
	startTime, err := time.Parse(time.RFC3339, s.StartTime)
	if err != nil {
		return nil, err
	}
	return &domain.Recording{
		ID:        s.ID,
		Path:      s.Path,
		StartTime: startTime,
	}, nil
}
