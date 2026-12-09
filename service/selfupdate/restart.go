package selfupdate

import "sync/atomic"

var restartRequested atomic.Bool

func RequestRestart() {
	restartRequested.Store(true)
}

func RestartRequested() bool {
	return restartRequested.Load()
}
