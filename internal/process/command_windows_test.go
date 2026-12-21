//go:build windows

package process

import (
	"context"
	"os/exec"
	"testing"
)

func TestCommandsSuppressWindowsConsoleWindows(t *testing.T) {
	commands := []*exec.Cmd{
		Command("cmd", "/c", "exit", "0"),
		CommandContext(context.Background(), "cmd", "/c", "exit", "0"),
	}

	for _, cmd := range commands {
		if cmd.SysProcAttr == nil {
			t.Fatal("expected Windows process attributes to be configured")
		}
		if !cmd.SysProcAttr.HideWindow {
			t.Error("expected HideWindow to be enabled")
		}
		if cmd.SysProcAttr.CreationFlags&createNoWindow == 0 {
			t.Error("expected CREATE_NO_WINDOW to be enabled")
		}
	}
}
