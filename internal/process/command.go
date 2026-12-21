package process

import (
	"context"
	"os/exec"
)

// Command creates a child process using the platform's safe launch settings.
func Command(name string, args ...string) *exec.Cmd {
	cmd := exec.Command(name, args...)
	configure(cmd)
	return cmd
}

// CommandContext creates a context-bound child process using the platform's
// safe launch settings.
func CommandContext(ctx context.Context, name string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, name, args...)
	configure(cmd)
	return cmd
}
