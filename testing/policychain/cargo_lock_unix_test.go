//go:build !windows

package policychain

import (
	"errors"
	"os"
	"syscall"
)

func lockChainCargoBuildFile(file *os.File) error {
	for {
		err := syscall.Flock(int(file.Fd()), syscall.LOCK_EX)
		if errors.Is(err, syscall.EINTR) {
			continue
		}
		return err
	}
}

func unlockChainCargoBuildFile(file *os.File) error {
	return syscall.Flock(int(file.Fd()), syscall.LOCK_UN)
}
