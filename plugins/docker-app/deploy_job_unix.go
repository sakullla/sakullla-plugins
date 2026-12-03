//go:build unix

package dockerapp

import (
	"os/exec"
	"syscall"
)

func detachProcess(command *exec.Cmd) {
	// The Agent provides a Docker proxy CLI and forbids setpgid in its sandbox.
	if !agentExecutionFace() {
		command.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	}
}

func stopProcess(command *exec.Cmd) error {
	if command.SysProcAttr != nil && command.SysProcAttr.Setpgid {
		return syscall.Kill(-command.Process.Pid, syscall.SIGKILL)
	}
	return command.Process.Kill()
}
