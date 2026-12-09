package selfupdate

import (
	"fmt"
	"os"
	"strings"
	"sync"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
)

const (
	SourceModeAuto   = "auto"
	SourceModeGitHub = "github"
	SourceModeAccel  = "accel"

	sourceConfigOptionKey = "SelfUpdate.SourceConfig"
)

// SourceConfig 更新源与进程管理器配置（管理台可改；决定下载分流与重启分流）。
type SourceConfig struct {
	Mode       string   `json:"mode"`         // auto | github | accel
	Accels     []string `json:"accelerators"` // 加速前缀；空则用内置列表
	Supervisor string   `json:"supervisor"`   // auto | systemd | supervisord | pm2 | none
}

var (
	sourceMu     sync.RWMutex
	sourceCached *SourceConfig
)

func (c SourceConfig) Normalize() SourceConfig {
	out := c
	switch out.Mode {
	case SourceModeGitHub, SourceModeAccel:
	default:
		out.Mode = SourceModeAuto
	}
	cleaned := make([]string, 0, len(out.Accels))
	seen := make(map[string]struct{}, len(out.Accels))
	for _, raw := range out.Accels {
		accel := strings.TrimRight(strings.TrimSpace(raw), "/")
		if accel == "" {
			continue
		}
		if !strings.HasPrefix(accel, "https://") && !strings.HasPrefix(accel, "http://") {
			continue
		}
		if _, ok := seen[accel]; ok {
			continue
		}
		seen[accel] = struct{}{}
		cleaned = append(cleaned, accel)
	}
	if len(cleaned) == 0 {
		cleaned = append([]string(nil), defaultAccelerators...)
	}
	if custom := strings.TrimSpace(os.Getenv("NEW_API_UPDATE_ACCEL")); custom != "" {
		custom = strings.TrimRight(custom, "/")
		if _, ok := seen[custom]; !ok {
			cleaned = append([]string{custom}, cleaned...)
		}
	}
	out.Accels = cleaned
	switch out.Supervisor {
	case "systemd", "supervisord", "pm2", "none":
	default:
		out.Supervisor = "auto"
	}
	return out
}

func (c SourceConfig) Validate() error {
	n := c.Normalize()
	switch n.Mode {
	case SourceModeAuto, SourceModeGitHub, SourceModeAccel:
	default:
		return fmt.Errorf("unsupported source mode %q", c.Mode)
	}
	switch n.Supervisor {
	case "auto", "systemd", "supervisord", "pm2", "none":
	default:
		return fmt.Errorf("unsupported process manager %q", c.Supervisor)
	}
	if n.Mode == SourceModeAccel && len(n.Accels) == 0 {
		return fmt.Errorf("accelerated mirror mode requires at least one accelerator URL")
	}
	return nil
}

func LoadSourceConfig() SourceConfig {
	sourceMu.RLock()
	if sourceCached != nil {
		cfg := *sourceCached
		sourceMu.RUnlock()
		return cfg.Normalize()
	}
	sourceMu.RUnlock()

	cfg := SourceConfig{}
	var row model.Option
	if err := model.DB.Where(&model.Option{Key: sourceConfigOptionKey}).First(&row).Error; err == nil && strings.TrimSpace(row.Value) != "" {
		_ = common.UnmarshalJsonStr(row.Value, &cfg)
	}
	normalized := cfg.Normalize()
	sourceMu.Lock()
	sourceCached = &normalized
	sourceMu.Unlock()
	return normalized
}

func SaveSourceConfig(cfg SourceConfig) error {
	if err := cfg.Validate(); err != nil {
		return err
	}
	normalized := cfg.Normalize()
	encoded, err := common.Marshal(normalized)
	if err != nil {
		return err
	}
	if err := model.UpdateOption(sourceConfigOptionKey, string(encoded)); err != nil {
		return err
	}
	sourceMu.Lock()
	sourceCached = &normalized
	sourceMu.Unlock()
	return nil
}

// EffectiveSupervisor 配置/环境显式覆盖 > 自动探测。容器固定为 docker。
func EffectiveSupervisor() string {
	if IsContainer() {
		return "docker"
	}
	if v := strings.TrimSpace(os.Getenv("NEW_API_SUPERVISOR")); v != "" {
		return v
	}
	cfg := LoadSourceConfig()
	switch cfg.Supervisor {
	case "systemd", "supervisord", "pm2", "none":
		return cfg.Supervisor
	}
	return detectSupervisorAuto()
}

func downloadURLs(cfg SourceConfig, original string) []string {
	cfg = cfg.Normalize()
	switch cfg.Mode {
	case SourceModeGitHub:
		return []string{original}
	case SourceModeAccel:
		out := make([]string, 0, len(cfg.Accels))
		for _, accel := range cfg.Accels {
			out = append(out, proxyDownloadURL(accel, original))
		}
		return out
	default:
		out := make([]string, 0, 1+len(cfg.Accels))
		out = append(out, original)
		for _, accel := range cfg.Accels {
			out = append(out, proxyDownloadURL(accel, original))
		}
		return out
	}
}
