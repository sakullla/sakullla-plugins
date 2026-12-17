//go:build !windows

package hostfixture

import (
	"errors"
	"os"
	"syscall"
)

func lockCargoBuildFile(file *os.File) error {
	for {
		err := syscall.Flock(int(file.Fd()), syscall.LOCK_EX)
		if errors.Is(err, syscall.EINTR) {
			continue
		}
		return err
	}
}

func unlockCargoBuildFile(file *os.File) error {
	return syscall.Flock(int(file.Fd()), syscall.LOCK_UN)
}
