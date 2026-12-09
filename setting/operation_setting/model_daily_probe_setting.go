package operation_setting

import (
	"fmt"
	"strconv"

	"github.com/QuantumNous/new-api/setting/config"
)

const (
	ModelDailyProbeEnabledOptionKey          = "model_daily_probe_setting.enabled"
	ModelDailyProbeHourOptionKey             = "model_daily_probe_setting.hour"
	ModelDailyProbeFailureThresholdOptionKey = "model_daily_probe_setting.failure_threshold"
	ModelDailyProbeConcurrencyOptionKey      = "model_daily_probe_setting.concurrency"

	DefaultModelDailyProbeHour             = 4
	DefaultModelDailyProbeFailureThreshold = 3
	DefaultModelDailyProbeConcurrency      = 2
	MaxModelDailyProbeFailureThreshold     = 30
)

// ModelDailyProbeSetting controls the daily chat-model probe task.
type ModelDailyProbeSetting struct {
	Enabled          bool `json:"enabled"`
	Hour             int  `json:"hour"`
	FailureThreshold int  `json:"failure_threshold"`
	Concurrency      int  `json:"concurrency"`
}

var modelDailyProbeSetting = ModelDailyProbeSetting{
	Enabled:          false,
	Hour:             DefaultModelDailyProbeHour,
	FailureThreshold: DefaultModelDailyProbeFailureThreshold,
	Concurrency:      DefaultModelDailyProbeConcurrency,
}

func init() {
	config.GlobalConfig.Register("model_daily_probe_setting", &modelDailyProbeSetting)
}

func GetModelDailyProbeSetting() *ModelDailyProbeSetting {
	s := &modelDailyProbeSetting
	if s.Hour < 0 || s.Hour > 23 {
		s.Hour = DefaultModelDailyProbeHour
	}
	if s.FailureThreshold < 1 {
		s.FailureThreshold = DefaultModelDailyProbeFailureThreshold
	}
	if s.FailureThreshold > MaxModelDailyProbeFailureThreshold {
		s.FailureThreshold = MaxModelDailyProbeFailureThreshold
	}
	s.Concurrency = NormalizeChannelTestConcurrency(s.Concurrency)
	if s.Concurrency < 1 {
		s.Concurrency = DefaultModelDailyProbeConcurrency
	}
	return s
}

func ValidateModelDailyProbeHour(value string) error {
	hour, err := strconv.Atoi(value)
	if err != nil || hour < 0 || hour > 23 {
		return fmt.Errorf("probe hour must be between 0 and 23")
	}
	return nil
}

func ValidateModelDailyProbeFailureThreshold(value string) error {
	n, err := strconv.Atoi(value)
	if err != nil || n < 1 || n > MaxModelDailyProbeFailureThreshold {
		return fmt.Errorf("failure threshold must be between 1 and %d", MaxModelDailyProbeFailureThreshold)
	}
	return nil
}
