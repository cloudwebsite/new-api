//go:build unix

package selfupdate

import (
	"os"
	"syscall"
	"time"
)

func TriggerProcessExit() {
	RequestRestart()
	p, err := os.FindProcess(os.Getpid())
	if err != nil {
		os.Exit(0)
	}
	_ = p.Signal(syscall.SIGTERM)
	time.AfterFunc(15*time.Second, func() { os.Exit(0) })
}

func RestartSelf(binaryPath string) error {
	return syscall.Exec(binaryPath, append([]string{binaryPath}, os.Args[1:]...), os.Environ())
}
