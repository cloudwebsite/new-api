//go:build windows

package selfupdate

import (
	"fmt"
	"os"
	"time"
)

func TriggerProcessExit() {
	RequestRestart()
	time.AfterFunc(2*time.Second, func() { os.Exit(0) })
}

func RestartSelf(binaryPath string) error {
	return fmt.Errorf("RestartSelf is not supported on Windows")
}
