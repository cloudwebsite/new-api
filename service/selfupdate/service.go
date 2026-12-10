package selfupdate

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/QuantumNous/new-api/common"
)

const (
	PhaseIdle        = "idle"
	PhaseChecking    = "checking"
	PhaseBackingUp   = "backing_up"
	PhaseDownloading = "downloading"
	PhaseApplying    = "applying"
	PhaseRestarting  = "restarting"
	PhaseVerifying   = "verifying"
	PhaseRolledBack  = "rolled_back"
	PhaseFailed      = "failed"
)

var (
	ErrBusy     = errors.New("an update operation is already in progress")
	ErrDisabled = errors.New("online update is disabled on this node")
)

type Status struct {
	Phase           string    `json:"phase"`
	CurrentVersion  string    `json:"current_version"`
	TargetVersion   string    `json:"target_version"`
	ProgressPercent int32     `json:"progress_percent"`
	ErrorMessage    string    `json:"error_message"`
	SupervisorKind  string    `json:"supervisor_kind"`
	SourceMode      string    `json:"source_mode,omitempty"`
	Source          string    `json:"source,omitempty"`
	HasUpdate       bool      `json:"has_update"`
	Notes           string    `json:"notes"`
	LatestVersion   string    `json:"latest_version"`
	CheckedAt       time.Time `json:"checked_at"`
	BackupDir       string    `json:"backup_dir"`
	Busy            bool      `json:"busy"`
	PrevVersion     string    `json:"prev_version,omitempty"`
	UpdateReady     bool      `json:"update_ready"`
	UpdateHint      string    `json:"update_hint,omitempty"`
	RollbackReady   bool      `json:"rollback_ready"`
}

type CheckResult struct {
	CurrentVersion string `json:"current_version"`
	LatestVersion  string `json:"latest_version"`
	HasUpdate      bool   `json:"has_update"`
	Notes          string `json:"notes"`
}

type Service struct {
	mu       sync.Mutex
	busy     bool
	checking bool
	st       Status
	binPath  string
	disabled string
	repo     string
	apiBase  string
}

var defaultService = NewService()

func Default() *Service { return defaultService }

func NewService() *Service {
	bin, _ := os.Executable()
	if bin != "" {
		if abs, err := filepath.Abs(bin); err == nil {
			bin = abs
		}
	}
	// 发行仓库内置，不通过环境变量或管理界面暴露。
	return &Service{
		binPath: bin,
		repo:    defaultRepo,
		apiBase: defaultAPIBase,
		st: Status{
			Phase: PhaseIdle,
		},
	}
}

func (s *Service) Disable(reason string) { s.disabled = reason }

func (s *Service) DisabledErr() error {
	if s.disabled == "" {
		return nil
	}
	return fmt.Errorf("%w: %s", ErrDisabled, s.disabled)
}

func (s *Service) BinaryPath() string { return s.binPath }

func (s *Service) Check(ctx context.Context) (*CheckResult, error) {
	if err := s.DisabledErr(); err != nil {
		return nil, err
	}
	s.mu.Lock()
	if s.busy || s.checking || s.st.Phase == PhaseChecking || s.pendingTargetLocked() {
		s.mu.Unlock()
		return nil, ErrBusy
	}
	s.checking = true
	s.st.Phase = PhaseChecking
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		s.checking = false
		if s.st.Phase == PhaseChecking {
			s.st.Phase, s.st.ErrorMessage = PhaseIdle, ""
		}
	}()

	releases, err := fetchReleases(ctx, s.apiBase, s.repo)
	if err != nil {
		s.fail(err)
		return nil, err
	}
	latest := selectLatestRelease(releases, false)
	if latest == nil {
		err := errors.New("no suitable release found")
		s.fail(err)
		return nil, err
	}
	current := common.Version
	res := &CheckResult{
		CurrentVersion: current,
		LatestVersion:  latest.TagName,
		HasUpdate:      HasUpdate(latest.TagName, current),
		Notes:          latest.Body,
	}
	s.mu.Lock()
	s.st.HasUpdate = res.HasUpdate
	s.st.Notes = res.Notes
	s.st.LatestVersion = res.LatestVersion
	s.st.CheckedAt = time.Now()
	s.mu.Unlock()
	return res, nil
}

func (s *Service) Apply(_ context.Context) error {
	if err := s.DisabledErr(); err != nil {
		return err
	}
	if IsContainer() {
		return fmt.Errorf("online binary update is not supported in containers; redeploy the binary host instead")
	}
	if runtime.GOOS != "linux" || runtime.GOARCH != "amd64" {
		return fmt.Errorf("online update only supports linux/amd64 (current %s/%s)", runtime.GOOS, runtime.GOARCH)
	}
	s.mu.Lock()
	if s.busy || s.checking || s.st.Phase == PhaseChecking {
		s.mu.Unlock()
		return ErrBusy
	}
	s.busy = true
	s.st.Phase, s.st.TargetVersion, s.st.ErrorMessage, s.st.ProgressPercent = PhaseChecking, "", "", 0
	s.mu.Unlock()
	go s.run()
	return nil
}

func (s *Service) run() {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
	defer cancel()
	fail := func(err error) {
		s.fail(err)
		s.mu.Lock()
		s.busy = false
		s.mu.Unlock()
	}
	if s.binPath == "" {
		fail(errors.New("cannot locate current binary"))
		return
	}

	releases, err := fetchReleases(ctx, s.apiBase, s.repo)
	if err != nil {
		fail(fmt.Errorf("check releases: %w", err))
		return
	}
	latest := selectLatestRelease(releases, false)
	if latest == nil {
		fail(errors.New("no suitable release found"))
		return
	}
	if !HasUpdate(latest.TagName, common.Version) {
		fail(fmt.Errorf("refusing update: current %s is not older than %s", common.Version, latest.TagName))
		return
	}
	asset := findLinuxAmd64Asset(latest)
	if asset == nil || asset.BrowserDownloadURL == "" {
		fail(fmt.Errorf("release %s has no linux amd64 binary asset", latest.TagName))
		return
	}

	s.mu.Lock()
	s.st.TargetVersion = latest.TagName
	s.st.Notes = latest.Body
	s.st.LatestVersion = latest.TagName
	s.mu.Unlock()

	dir := filepath.Dir(s.binPath)
	s.setPhase(PhaseBackingUp)
	backup := BackupPath(s.binPath, common.Version)
	if err := os.MkdirAll(backup, 0o755); err != nil {
		fail(fmt.Errorf("create backup dir: %w", err))
		return
	}
	if err := copyFile(s.binPath, filepath.Join(backup, "new-api.old")); err != nil {
		fail(fmt.Errorf("backup binary: %w", err))
		return
	}

	s.mu.Lock()
	s.st.Phase, s.st.ProgressPercent, s.st.BackupDir = PhaseDownloading, 0, backup
	s.mu.Unlock()

	newPath := filepath.Join(dir, newName)
	_ = os.Remove(newPath)
	cfg := LoadSourceConfig()
	urls := downloadURLs(cfg, asset.BrowserDownloadURL)
	if len(urls) == 0 {
		fail(errors.New("no download URL candidates for the configured source mode"))
		return
	}
	var dlErr error
	for i, url := range urls {
		started := false
		s.mu.Lock()
		s.st.Source = shortenDownloadSource(url, asset.BrowserDownloadURL)
		s.mu.Unlock()
		if err := downloadToFile(ctx, url, newPath, asset.Size, func(received, total int64) {
			if total <= 0 {
				return
			}
			s.mu.Lock()
			if !started {
				started = true
				s.st.ProgressPercent = 0
			}
			s.st.ProgressPercent = int32(received * 100 / total)
			s.mu.Unlock()
		}); err != nil {
			_ = os.Remove(newPath)
			dlErr = fmt.Errorf("download failed from mirror %d: %w", i+1, err)
			continue
		}
		dlErr = nil
		s.mu.Lock()
		s.st.ProgressPercent = 100
		s.mu.Unlock()
		break
	}
	if dlErr != nil {
		fail(dlErr)
		return
	}

	s.mu.Lock()
	s.st.Phase, s.st.ProgressPercent = PhaseApplying, 100
	s.mu.Unlock()
	if err := ApplyFile(s.binPath, common.Version, latest.TagName, newPath); err != nil {
		_ = os.Remove(newPath)
		fail(err)
		return
	}
	if st, err := LoadState(s.binPath); err == nil && st != nil {
		st.BackupDir = backup
		_ = saveState(s.binPath, st)
	}

	s.mu.Lock()
	s.st.Phase, s.st.TargetVersion, s.st.ProgressPercent = PhaseRestarting, latest.TagName, 100
	s.mu.Unlock()
	TriggerProcessExit()
}

func (s *Service) Rollback(_ context.Context) error {
	if err := s.DisabledErr(); err != nil {
		return err
	}
	if IsContainer() {
		return fmt.Errorf("rollback is not supported in containers")
	}
	if s.binPath == "" {
		return errors.New("cannot locate current binary")
	}
	s.mu.Lock()
	if s.busy || s.checking || s.st.Phase == PhaseChecking {
		s.mu.Unlock()
		return ErrBusy
	}
	s.mu.Unlock()
	if err := Rollback(s.binPath, "Administrator requested rollback from the console"); err != nil {
		return err
	}
	s.setPhase(PhaseRestarting)
	TriggerProcessExit()
	return nil
}

func (s *Service) Snapshot() Status {
	s.mu.Lock()
	// 上次检查的 latest 若已落后于当前二进制，清掉陈旧缓存，避免界面显示更低的「最新版」。
	if s.st.LatestVersion != "" && CompareSemver(common.Version, s.st.LatestVersion) > 0 {
		s.st.LatestVersion = ""
		s.st.HasUpdate = false
	} else if s.st.LatestVersion != "" {
		s.st.HasUpdate = HasUpdate(s.st.LatestVersion, common.Version)
	}
	st := s.st
	busy := s.busy
	s.mu.Unlock()
	st.CurrentVersion = common.Version
	st.Busy = busy
	cfg := LoadSourceConfig()
	st.SupervisorKind = EffectiveSupervisor()
	st.SourceMode = cfg.Mode
	if st.Source == "" {
		switch cfg.Mode {
		case SourceModeGitHub:
			st.Source = "github"
		case SourceModeAccel:
			if len(cfg.Accels) > 0 {
				st.Source = cfg.Accels[0]
			} else {
				st.Source = "accel"
			}
		default:
			st.Source = "auto"
		}
	}
	st.UpdateReady = !IsContainer() && runtime.GOOS == "linux" && runtime.GOARCH == "amd64" && s.disabled == ""
	if !st.UpdateReady {
		switch {
		case IsContainer():
			st.UpdateHint = "Container deployments cannot replace the process binary in place. Use a Linux amd64 binary host with Supervisor."
		case runtime.GOOS != "linux" || runtime.GOARCH != "amd64":
			st.UpdateHint = fmt.Sprintf("Online update supports linux/amd64 only (current %s/%s).", runtime.GOOS, runtime.GOARCH)
		case s.disabled != "":
			st.UpdateHint = s.disabled
		}
	}
	if s.binPath != "" {
		if prev := filepath.Join(filepath.Dir(s.binPath), prevName); fileExists(prev) {
			st.RollbackReady = true
		}
		if state, err := LoadState(s.binPath); err == nil && state != nil {
			if !busy && st.TargetVersion == "" && state.ToVer != "" {
				st.TargetVersion = state.ToVer
			}
			st.PrevVersion = prevVersionForTarget(state.FromVer, state.ToVer, st.TargetVersion)
			if st.Phase == PhaseIdle {
				if state.Status == StatePending {
					st.Phase = PhaseVerifying
				} else if state.RolledBack {
					st.Phase = PhaseRolledBack
					if st.ErrorMessage == "" && state.Reason != "" {
						st.ErrorMessage = state.Reason
					}
				}
			}
			if state.BackupDir != "" && st.BackupDir == "" {
				st.BackupDir = state.BackupDir
			}
		}
	}
	return st
}

func (s *Service) pendingTargetLocked() bool {
	if s.st.Phase == PhaseFailed || s.st.Phase == PhaseRolledBack {
		return false
	}
	if s.st.TargetVersion != "" && s.st.TargetVersion != common.Version {
		return true
	}
	if s.binPath != "" {
		state, err := LoadState(s.binPath)
		return err == nil && state.Status == StatePending
	}
	return false
}

func (s *Service) setPhase(p string) {
	s.mu.Lock()
	s.st.Phase = p
	if p == PhaseIdle {
		s.st.ErrorMessage = ""
	}
	s.mu.Unlock()
}

func (s *Service) fail(err error) {
	s.mu.Lock()
	s.st.Phase, s.st.ErrorMessage = PhaseFailed, err.Error()
	s.mu.Unlock()
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()
	if _, err := io.Copy(out, in); err != nil {
		return err
	}
	return out.Chmod(0o755)
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func shortenDownloadSource(url, original string) string {
	if url == original {
		return "github"
	}
	if strings.HasPrefix(url, original) {
		return "github"
	}
	if idx := strings.Index(url, "https://github.com/"); idx > 0 {
		return strings.TrimRight(url[:idx], "/")
	}
	if idx := strings.Index(url, "http://github.com/"); idx > 0 {
		return strings.TrimRight(url[:idx], "/")
	}
	return url
}
