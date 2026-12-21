//go:build windows

package process

import (
	"os/exec"
	"syscall"
)

const createNoWindow uint32 = 0x08000000

func configure(cmd *exec.Cmd) {
	attrs := cmd.SysProcAttr
	if attrs == nil {
		attrs = &syscall.SysProcAttr{}
		cmd.SysProcAttr = attrs
	}

	attrs.HideWindow = true
	attrs.CreationFlags |= createNoWindow
}
