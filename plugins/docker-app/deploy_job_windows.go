//go:build windows

package dockerapp

import "os/exec"

func detachProcess(*exec.Cmd) {}

func stopProcess(command *exec.Cmd) error {
	return command.Process.Kill()
}
