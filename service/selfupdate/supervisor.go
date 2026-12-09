package selfupdate

import (
	"fmt"
	"os"
	"runtime"
	"strings"
)

func IsContainer() bool {
	if _, err := os.Stat("/.dockerenv"); err == nil {
		return true
	}
	if raw, err := os.ReadFile("/proc/1/cgroup"); err == nil {
		s := string(raw)
		return strings.Contains(s, "docker") || strings.Contains(s, "kubepods") || strings.Contains(s, "containerd")
	}
	return false
}

// DetectSupervisor 返回生效的进程管理器（配置/环境覆盖 > 自动探测）。
func DetectSupervisor() string {
	return EffectiveSupervisor()
}

// detectSupervisorAuto 仅自动探测（不含配置与 NEW_API_SUPERVISOR 覆盖）。
func detectSupervisorAuto() string {
	if IsContainer() {
		return "docker"
	}
	if os.Getenv("INVOCATION_ID") != "" {
		return "systemd"
	}
	if os.Getenv("SUPERVISOR_ENABLED") == "1" || os.Getenv("SUPERVISOR_SERVER_URL") != "" {
		return "supervisord"
	}
	if v := detectAncestorManager(); v != "" {
		return v
	}
	if cgroup, err := os.ReadFile("/proc/self/cgroup"); err == nil && strings.Contains(string(cgroup), "supervisord") {
		return "supervisord"
	}
	return "none"
}

func detectAncestorManager() string {
	if runtime.GOOS != "linux" {
		return ""
	}
	pid := os.Getppid()
	for range 12 {
		if pid <= 1 {
			return ""
		}
		if comm, err := os.ReadFile(fmt.Sprintf("/proc/%d/comm", pid)); err == nil {
			name := strings.ToLower(strings.TrimSpace(string(comm)))
			switch {
			case strings.Contains(name, "supervisor"):
				return "supervisord"
			case strings.HasPrefix(name, "pm2"), name == "god":
				return "pm2"
			}
		}
		next, ok := parentPID(pid)
		if !ok {
			return ""
		}
		pid = next
	}
	return ""
}

func parentPID(pid int) (int, bool) {
	raw, err := os.ReadFile(fmt.Sprintf("/proc/%d/stat", pid))
	if err != nil {
		return 0, false
	}
	s := string(raw)
	idx := strings.LastIndex(s, ")")
	if idx < 0 || idx+2 > len(s) {
		return 0, false
	}
	fields := strings.Fields(s[idx+2:])
	if len(fields) < 2 {
		return 0, false
	}
	var pp int
	if _, err := fmt.Sscanf(fields[1], "%d", &pp); err != nil {
		return 0, false
	}
	return pp, true
}
