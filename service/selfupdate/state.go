package selfupdate

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/QuantumNous/new-api/common"
)

const (
	StatePending = "pending"
	StateOK      = "ok"

	newName   = "new-api.new"
	prevName  = "new-api.prev"
	stateName = "update.state"
	backupDir = "backups"
)

var ErrNoRollback = errors.New("no previous binary available for rollback")

type State struct {
	Status     string `json:"status"`
	FromVer    string `json:"from_version"`
	ToVer      string `json:"to_version"`
	AppliedAt  string `json:"applied_at"`
	BackupDir  string `json:"backup_dir,omitempty"`
	RolledBack bool   `json:"rolled_back,omitempty"`
	Reason     string `json:"reason,omitempty"`
}

func statePath(binaryPath string) string {
	return filepath.Join(filepath.Dir(binaryPath), stateName)
}

func LoadState(binaryPath string) (*State, error) {
	raw, err := os.ReadFile(statePath(binaryPath))
	if err != nil {
		if os.IsNotExist(err) {
			return &State{Status: StateOK}, nil
		}
		return nil, err
	}
	var s State
	if err := common.Unmarshal(raw, &s); err != nil {
		return &State{Status: StateOK}, nil
	}
	return &s, nil
}

func saveState(binaryPath string, s *State) error {
	raw, err := common.Marshal(s)
	if err != nil {
		return err
	}
	return os.WriteFile(statePath(binaryPath), raw, 0o644)
}

// ApplyFile 原子替换：chmod → current→.prev → .new→current → pending。
func ApplyFile(binaryPath, fromVer, toVer, downloaded string) error {
	dir := filepath.Dir(binaryPath)
	if filepath.Dir(downloaded) != dir {
		return fmt.Errorf("downloaded file must share the binary directory")
	}
	if err := os.Chmod(downloaded, 0o755); err != nil {
		return fmt.Errorf("chmod new binary: %w", err)
	}
	prev := filepath.Join(dir, prevName)
	_ = os.Remove(prev)
	if err := os.Rename(binaryPath, prev); err != nil {
		return fmt.Errorf("keep rollback binary: %w", err)
	}
	if err := os.Rename(downloaded, binaryPath); err != nil {
		_ = os.Rename(prev, binaryPath)
		return fmt.Errorf("install new binary: %w", err)
	}
	return saveState(binaryPath, &State{
		Status:    StatePending,
		FromVer:   fromVer,
		ToVer:     toVer,
		AppliedAt: time.Now().UTC().Format(time.RFC3339),
	})
}

func Rollback(binaryPath, reason string) error {
	dir := filepath.Dir(binaryPath)
	prev := filepath.Join(dir, prevName)
	if _, err := os.Stat(prev); err != nil {
		return ErrNoRollback
	}
	_ = stashFailedBinary(binaryPath)
	if err := os.Rename(prev, binaryPath); err != nil {
		return fmt.Errorf("restore previous binary: %w", err)
	}
	s, _ := LoadState(binaryPath)
	if s == nil {
		s = &State{}
	}
	s.Status = StateOK
	s.RolledBack = true
	s.Reason = normalizeRollbackReason(reason)
	return saveState(binaryPath, s)
}

func stashFailedBinary(binaryPath string) error {
	if _, err := os.Stat(binaryPath); err != nil {
		return nil
	}
	keep := filepath.Join(filepath.Dir(binaryPath), "new-api.failed-"+time.Now().UTC().Format("20060102T150405"))
	_ = os.Rename(binaryPath, keep)
	return nil
}

func RollbackOnBootFailure(binaryPath, reason string) bool {
	s, err := LoadState(binaryPath)
	if err != nil || s.Status != StatePending {
		return false
	}
	return Rollback(binaryPath, reason) == nil
}

func MarkOK(binaryPath string, keep int) error {
	s, err := LoadState(binaryPath)
	if err != nil {
		return err
	}
	if s.Status != StatePending {
		return nil
	}
	s.Status = StateOK
	if err := saveState(binaryPath, s); err != nil {
		return err
	}
	pruneBackups(filepath.Join(filepath.Dir(binaryPath), backupDir), keep)
	return nil
}

func pruneBackups(dir string, keep int) {
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) <= keep {
		return
	}
	for _, e := range entries[:len(entries)-keep] {
		if e.IsDir() {
			_ = os.RemoveAll(filepath.Join(dir, e.Name()))
		}
	}
}

func BackupPath(binaryPath, version string) string {
	safe := strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '.' || r == '-' {
			return r
		}
		return '-'
	}, version)
	return filepath.Join(filepath.Dir(binaryPath), backupDir, "pre-"+safe+"-"+time.Now().UTC().Format("20060102T150405"))
}

func normalizeRollbackReason(reason string) string {
	reason = strings.TrimSpace(reason)
	if reason == "" {
		return "New version failed to start; rolled back to the previous binary"
	}
	if utf8.RuneCountInString(reason) > 300 {
		runes := []rune(reason)
		return string(runes[:300])
	}
	return reason
}
