package model

import (
	"errors"
	"time"

	"github.com/QuantumNous/new-api/common"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// ModelProbeState stores consecutive daily-probe failures for one channel model.
type ModelProbeState struct {
	ID               int64  `json:"id" gorm:"primaryKey"`
	ChannelID        int    `json:"channel_id" gorm:"uniqueIndex:uk_model_probe_channel_model;index;not null"`
	ModelName        string `json:"model_name" gorm:"type:varchar(255);uniqueIndex:uk_model_probe_channel_model;not null"`
	ConsecutiveFails int    `json:"consecutive_fails" gorm:"not null;default:0"`
	LastSuccess      bool   `json:"last_success" gorm:"not null;default:0"`
	LastCheckedAt    int64  `json:"last_checked_at" gorm:"bigint;not null;default:0;index"`
	IgnoredWritten   bool   `json:"ignored_written" gorm:"not null;default:0"`
	// Delisted means the daily probe removed this model from the channel models
	// list after a failure. Delisted models keep being probed until ignored.
	Delisted  bool  `json:"delisted" gorm:"not null;default:0;index"`
	UpdatedAt int64 `json:"updated_at" gorm:"bigint;not null;default:0;index"`
}

func (ModelProbeState) TableName() string {
	return "model_probe_states"
}

func GetModelProbeState(channelID int, modelName string) (*ModelProbeState, error) {
	var state ModelProbeState
	err := DB.Where("channel_id = ? AND model_name = ?", channelID, modelName).First(&state).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &state, nil
}

// ListDelistedModelProbeStates returns probe rows still marked delisted so the
// daily probe can keep checking models removed from channel.Models.
func ListDelistedModelProbeStates() ([]ModelProbeState, error) {
	var states []ModelProbeState
	err := DB.Where("delisted = ?", true).Find(&states).Error
	return states, err
}

func UpsertModelProbeState(state *ModelProbeState) error {
	if state == nil || state.ChannelID <= 0 || state.ModelName == "" {
		return common.NewMessage("Invalid model probe state")
	}
	now := time.Now().Unix()
	state.UpdatedAt = now
	if state.LastCheckedAt <= 0 {
		state.LastCheckedAt = now
	}
	return DB.Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "channel_id"}, {Name: "model_name"}},
		DoUpdates: clause.AssignmentColumns([]string{
			"consecutive_fails",
			"last_success",
			"last_checked_at",
			"ignored_written",
			"delisted",
			"updated_at",
		}),
	}).Create(state).Error
}

// DeleteModelProbeStatesOlderThan removes rows that have not been updated recently.
// Delisted rows are kept so failed models remain discoverable for later probes.
func DeleteModelProbeStatesOlderThan(cutoffUnix int64) (int64, error) {
	result := DB.Where("updated_at > 0 AND updated_at < ? AND delisted = ?", cutoffUnix, false).Delete(&ModelProbeState{})
	return result.RowsAffected, result.Error
}

// ResetModelProbeStateIfNotIgnored clears consecutive failures when an admin
// removes the model from the ignore list.
func ResetModelProbeStateIfNotIgnored(channelID int, modelName string) error {
	return DB.Model(&ModelProbeState{}).
		Where("channel_id = ? AND model_name = ?", channelID, modelName).
		Updates(map[string]any{
			"consecutive_fails": 0,
			"ignored_written":   false,
			"updated_at":        time.Now().Unix(),
		}).Error
}
