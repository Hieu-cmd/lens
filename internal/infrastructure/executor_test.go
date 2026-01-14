package infrastructure

import (
	"testing"
)

func TestSystemExecutor_Execute(t *testing.T) {
	executor := NewSystemExecutor()

	output, err := executor.Execute("echo", "hello")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := "hello\n"
	if string(output) != expected {
		t.Errorf("expected %q, got %q", expected, string(output))
	}
}

func TestSystemExecutor_Execute_NotFound(t *testing.T) {
	executor := NewSystemExecutor()

	_, err := executor.Execute("nonexistent-command-12345")
	if err == nil {
		t.Error("expected error for nonexistent command")
	}
}
