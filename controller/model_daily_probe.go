package controller

import (
	"context"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/service"
	"github.com/QuantumNous/new-api/setting/operation_setting"

	"github.com/gin-gonic/gin"
	"github.com/samber/lo"
)

const modelDailyProbeTag = "model_daily"

var (
	modelDailyProbeChatEndpoints = []constant.EndpointType{
		constant.EndpointTypeOpenAI,
		constant.EndpointTypeAnthropic,
		constant.EndpointTypeGemini,
		constant.EndpointTypeOpenAIResponse,
	}
	modelDailyProbeChannelLocks sync.Map // channelID -> *sync.Mutex
)

type modelDailyProbeTaskPayload struct {
	Manual bool `json:"manual,omitempty"`
}

type modelDailyProbeSummary struct {
	Probed           bool   `json:"probed"`
	SkippedReason    string `json:"skipped_reason,omitempty"`
	RunDate          string `json:"run_date,omitempty"`
	Checked          int    `json:"checked"`
	Succeeded        int    `json:"succeeded"`
	Failed           int    `json:"failed"`
	Skipped          int    `json:"skipped"`
	IgnoredWritten   int    `json:"ignored_written"`
	Delisted         int    `json:"delisted"`
	Restored         int    `json:"restored"`
	TargetCount      int    `json:"target_count"`
	ChannelCount     int    `json:"channel_count"`
	FailureThreshold int    `json:"failure_threshold"`
}

type modelDailyProbeTarget struct {
	Channel      *model.Channel
	ModelName    string
	EndpointType string
}

// TriggerModelDailyProbe enqueues a manual daily probe run.
func TriggerModelDailyProbe(c *gin.Context) {
	task, created, err := service.EnqueueSystemTask(model.SystemTaskTypeModelDailyProbe, modelDailyProbeTaskPayload{
		Manual: true,
	})
	if err != nil {
		common.ApiError(c, err)
		return
	}
	if !created {
		msg := common.NewMessage("A model daily probe task is already running or queued. Cannot start this manual task")
		common.ApiErrorStatus(c, http.StatusConflict, msg, gin.H{"data": gin.H{
			"task_id": task.TaskID,
			"status":  task.Status,
			"type":    task.Type,
		}})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "",
		"data": gin.H{
			"task_id": task.TaskID,
			"status":  task.Status,
		},
	})
}

func runModelDailyProbeTask(ctx context.Context, manual bool, report func(processed, total int)) (modelDailyProbeSummary, error) {
	setting := operation_setting.GetModelDailyProbeSetting()
	now := time.Now()
	runDate := now.Format("2006-01-02")
	summary := modelDailyProbeSummary{
		RunDate:          runDate,
		FailureThreshold: setting.FailureThreshold,
	}

	if !manual {
		if now.Hour() != setting.Hour {
			summary.SkippedReason = "waiting_for_hour"
			return summary, nil
		}
		if modelDailyProbeAlreadyRanToday(runDate) {
			summary.SkippedReason = "already_ran_today"
			return summary, nil
		}
	}

	testUserID, err := resolveChannelTestUserID(nil)
	if err != nil {
		return summary, err
	}
	channels, err := model.GetAllChannels(0, 0, true, false)
	if err != nil {
		return summary, err
	}

	targets := collectModelDailyProbeTargets(channels)
	summary.Probed = true
	summary.TargetCount = len(targets)
	summary.ChannelCount = countDistinctProbeChannels(targets)
	if report != nil {
		report(0, len(targets))
	}
	if len(targets) == 0 {
		return summary, nil
	}

	type probeOutcome struct {
		succeeded      bool
		skipped        bool
		ignoredWritten bool
		delisted       bool
		restored       bool
	}

	concurrency := setting.Concurrency
	if concurrency < 1 {
		concurrency = operation_setting.DefaultModelDailyProbeConcurrency
	}
	jobs := make(chan modelDailyProbeTarget)
	results := make(chan probeOutcome, len(targets))
	var workers sync.WaitGroup
	for range concurrency {
		workers.Go(func() {
			for target := range jobs {
				if ctx != nil && ctx.Err() != nil {
					results <- probeOutcome{skipped: true}
					continue
				}
				outcome := probeOneModelDailyTarget(ctx, target, testUserID, setting.FailureThreshold)
				results <- outcome
			}
		})
	}

	go func() {
		for _, target := range targets {
			if ctx != nil && ctx.Err() != nil {
				break
			}
			jobs <- target
		}
		close(jobs)
		workers.Wait()
		close(results)
	}()

	processed := 0
	modelsChanged := false
	for outcome := range results {
		processed++
		if outcome.skipped {
			summary.Skipped++
		} else {
			summary.Checked++
			if outcome.succeeded {
				summary.Succeeded++
			} else {
				summary.Failed++
			}
			if outcome.ignoredWritten {
				summary.IgnoredWritten++
			}
			if outcome.delisted {
				summary.Delisted++
				modelsChanged = true
			}
			if outcome.restored {
				summary.Restored++
				modelsChanged = true
			}
		}
		if report != nil {
			report(processed, len(targets))
		}
	}
	if modelsChanged {
		refreshChannelRuntimeCache()
	}

	cutoff := time.Now().AddDate(0, 0, -30).Unix()
	if _, err := model.DeleteModelProbeStatesOlderThan(cutoff); err != nil {
		common.SysLog(common.LogText("failed to cleanup model probe states: %v", err))
	}
	return summary, nil
}

func modelDailyProbeAlreadyRanToday(runDate string) bool {
	latest, err := model.GetLatestSystemTask(model.SystemTaskTypeModelDailyProbe)
	if err != nil || latest == nil {
		return false
	}
	if latest.Status != model.SystemTaskStatusSucceeded && latest.Status != model.SystemTaskStatusFailed {
		return false
	}
	var previous modelDailyProbeSummary
	if err := common.UnmarshalJsonStr(latest.Result, &previous); err != nil {
		return false
	}
	return previous.Probed && previous.RunDate == runDate
}

func collectModelDailyProbeTargets(channels []*model.Channel) []modelDailyProbeTarget {
	delistedByChannel := map[int][]string{}
	if states, err := model.ListDelistedModelProbeStates(); err != nil {
		common.SysLog(common.LogText("failed to list delisted model probe states: %v", err))
	} else {
		for _, state := range states {
			delistedByChannel[state.ChannelID] = append(delistedByChannel[state.ChannelID], state.ModelName)
		}
	}
	return collectModelDailyProbeTargetsWithDelisted(channels, delistedByChannel)
}

func collectModelDailyProbeTargetsWithDelisted(channels []*model.Channel, delistedByChannel map[int][]string) []modelDailyProbeTarget {
	targets := make([]modelDailyProbeTarget, 0)
	for _, channel := range channels {
		if channel == nil {
			continue
		}
		if channel.Status == common.ChannelStatusManuallyDisabled {
			continue
		}
		if isUnsupportedModelDailyProbeChannel(channel) {
			continue
		}
		ignored := channel.GetOtherSettings().UpstreamModelUpdateIgnoredModels
		modelNames := mergeModelNames(channel.GetModels(), delistedByChannel[channel.Id])
		for _, modelName := range modelNames {
			if isUpstreamModelIgnored(modelName, ignored) {
				continue
			}
			endpointType, ok := resolveChatProbeEndpoint(channel, modelName)
			if !ok {
				continue
			}
			targets = append(targets, modelDailyProbeTarget{
				Channel:      channel,
				ModelName:    modelName,
				EndpointType: endpointType,
			})
		}
	}
	return targets
}

func countDistinctProbeChannels(targets []modelDailyProbeTarget) int {
	seen := make(map[int]struct{}, len(targets))
	for _, target := range targets {
		seen[target.Channel.Id] = struct{}{}
	}
	return len(seen)
}

func isUnsupportedModelDailyProbeChannel(channel *model.Channel) bool {
	unsupported := []int{
		constant.ChannelTypeMidjourney,
		constant.ChannelTypeMidjourneyPlus,
		constant.ChannelTypeSunoAPI,
		constant.ChannelTypeKling,
		constant.ChannelTypeJimeng,
		constant.ChannelTypeDoubaoVideo,
		constant.ChannelTypeVidu,
		constant.ChannelTypeSora,
		constant.ChannelTypeTaskPlugin,
	}
	plugin, bound := service.PluginOfChannel(channel)
	providerChannel := bound && plugin.Meta.HasProviderPart()
	return lo.Contains(unsupported, channel.Type) && !providerChannel
}

func resolveChatProbeEndpoint(channel *model.Channel, modelName string) (string, bool) {
	if looksLikeNonChatModel(modelName) {
		return "", false
	}
	endpoints := endpointTypesForProbe(channel, modelName)
	for _, preferred := range modelDailyProbeChatEndpoints {
		if lo.Contains(endpoints, preferred) {
			return string(preferred), true
		}
	}
	if len(endpoints) > 0 {
		return "", false
	}
	if channel.Type == constant.ChannelTypeCodex || common.IsOpenAIResponseOnlyModel(modelName) {
		return string(constant.EndpointTypeOpenAIResponse), true
	}
	return string(constant.EndpointTypeOpenAI), true
}

func endpointTypesForProbe(channel *model.Channel, modelName string) []constant.EndpointType {
	if channel == nil {
		return nil
	}
	if settings := channel.GetOtherSettings(); settings.AdvancedCustom != nil {
		if endpoints := settings.AdvancedCustom.SupportedEndpointTypesForModel(modelName); len(endpoints) > 0 {
			return endpoints
		}
	}
	if endpoints := model.GetModelSupportEndpointTypes(modelName); len(endpoints) > 0 {
		return endpoints
	}
	return common.GetEndpointTypesByChannelType(channel.Type, modelName)
}

// looksLikeNonChatModel 判断模型是否明显不是文本对话型（图/音/视频/向量等），
// 每日探测只覆盖聊天端点，这类名字直接跳过，避免用 chat ping 误测。
func looksLikeNonChatModel(modelName string) bool {
	lower := strings.ToLower(strings.TrimSpace(modelName))
	if lower == "" {
		return true
	}
	if common.IsImageGenerationModel(modelName) {
		return true
	}
	// 向量 / 重排 / 审核
	if strings.Contains(lower, "embedding") ||
		strings.HasPrefix(lower, "m3e") ||
		strings.Contains(lower, "bge-") ||
		strings.Contains(lower, "rerank") ||
		strings.Contains(lower, "moderation") {
		return true
	}
	// 语音：TTS / ASR / realtime audio
	if strings.Contains(lower, "whisper") ||
		strings.Contains(lower, "tts") ||
		strings.Contains(lower, "speech") ||
		strings.Contains(lower, "audio") ||
		strings.Contains(lower, "realtime") ||
		strings.Contains(lower, "asr") {
		return true
	}
	// 视频 / 多媒体生成
	if strings.Contains(lower, "video") ||
		strings.HasPrefix(lower, "sora") ||
		strings.Contains(lower, "sora-") ||
		strings.HasPrefix(lower, "veo") ||
		strings.Contains(lower, "kling") ||
		strings.Contains(lower, "runway") ||
		strings.Contains(lower, "luma") ||
		strings.Contains(lower, "hailuo") ||
		strings.Contains(lower, "vidu") ||
		strings.Contains(lower, "jimeng") ||
		strings.Contains(lower, "-i2v") ||
		strings.Contains(lower, "t2v") ||
		(strings.Contains(lower, "wan2.") && strings.Contains(lower, "i2v")) {
		return true
	}
	return false
}

func isUpstreamModelIgnored(modelName string, ignoredModels []string) bool {
	modelName = strings.TrimSpace(modelName)
	if modelName == "" {
		return false
	}
	for _, ignored := range normalizeModelNames(ignoredModels) {
		if regexBody, ok := strings.CutPrefix(ignored, "regex:"); ok {
			matched, err := regexp.MatchString(strings.TrimSpace(regexBody), modelName)
			if err == nil && matched {
				return true
			}
			continue
		}
		if ignored == modelName {
			return true
		}
	}
	return false
}

func probeOneModelDailyTarget(ctx context.Context, target modelDailyProbeTarget, testUserID int, threshold int) (outcome struct {
	succeeded      bool
	skipped        bool
	ignoredWritten bool
	delisted       bool
	restored       bool
}) {
	channel := target.Channel
	if channel == nil || target.ModelName == "" {
		outcome.skipped = true
		return outcome
	}

	fresh, err := model.GetChannelById(channel.Id, true)
	if err != nil || fresh == nil {
		outcome.skipped = true
		return outcome
	}
	channel = fresh
	if channel.Status == common.ChannelStatusManuallyDisabled {
		outcome.skipped = true
		return outcome
	}
	ignored := channel.GetOtherSettings().UpstreamModelUpdateIgnoredModels
	if isUpstreamModelIgnored(target.ModelName, ignored) {
		outcome.skipped = true
		return outcome
	}

	state, err := model.GetModelProbeState(channel.Id, target.ModelName)
	if err != nil {
		common.SysLog(common.LogText("failed to load model probe state: channel_id=%d model=%s err=%v", channel.Id, target.ModelName, err))
	}
	if state != nil && state.IgnoredWritten {
		// Admin removed the ignore entry; restart consecutive failures from zero.
		state.ConsecutiveFails = 0
		state.IgnoredWritten = false
	}

	result := testChannelWithOptions(ctx, channel, testUserID, target.ModelName, target.EndpointType, false, testChannelOptions{
		Prompt:   "ping",
		ProbeTag: modelDailyProbeTag,
	})
	success := result.localErr == nil && result.newAPIError == nil
	outcome.succeeded = success

	now := time.Now().Unix()
	next := &model.ModelProbeState{
		ChannelID:      channel.Id,
		ModelName:      target.ModelName,
		LastCheckedAt:  now,
		UpdatedAt:      now,
		IgnoredWritten: false,
	}
	if state != nil {
		next.ID = state.ID
		next.IgnoredWritten = state.IgnoredWritten
		next.Delisted = state.Delisted
	}
	if success {
		next.ConsecutiveFails = 0
		next.LastSuccess = true
		if next.Delisted {
			restored, restoreErr := restoreChannelPublishedModel(channel.Id, target.ModelName)
			if restoreErr != nil {
				common.SysLog(common.LogText("failed to restore delisted model: channel_id=%d model=%s err=%v", channel.Id, target.ModelName, restoreErr))
			} else {
				next.Delisted = false
				if restored {
					outcome.restored = true
				}
			}
		}
	} else {
		fails := 0
		if state != nil {
			fails = state.ConsecutiveFails
		}
		next.ConsecutiveFails = fails + 1
		next.LastSuccess = false
		// Any failure takes the model offline immediately; keep probing until ignored.
		removed, removeErr := removeChannelPublishedModel(channel.Id, target.ModelName)
		if removeErr != nil {
			common.SysLog(common.LogText("failed to delist model after probe failure: channel_id=%d model=%s err=%v", channel.Id, target.ModelName, removeErr))
		} else {
			next.Delisted = true
			if removed {
				outcome.delisted = true
			}
		}
		if next.ConsecutiveFails >= threshold {
			written, writeErr := appendChannelIgnoredUpstreamModel(channel.Id, target.ModelName)
			if writeErr != nil {
				common.SysLog(common.LogText("failed to append ignored upstream model: channel_id=%d model=%s err=%v", channel.Id, target.ModelName, writeErr))
			} else if written {
				next.IgnoredWritten = true
				outcome.ignoredWritten = true
			} else {
				next.IgnoredWritten = true
			}
		}
	}
	if err := model.UpsertModelProbeState(next); err != nil {
		common.SysLog(common.LogText("failed to upsert model probe state: channel_id=%d model=%s err=%v", channel.Id, target.ModelName, err))
	}
	return outcome
}

func channelProbeLock(channelID int) *sync.Mutex {
	actual, _ := modelDailyProbeChannelLocks.LoadOrStore(channelID, &sync.Mutex{})
	return actual.(*sync.Mutex)
}

func removeChannelPublishedModel(channelID int, modelName string) (bool, error) {
	modelName = strings.TrimSpace(modelName)
	if channelID <= 0 || modelName == "" {
		return false, fmt.Errorf("invalid channel or model")
	}
	lock := channelProbeLock(channelID)
	lock.Lock()
	defer lock.Unlock()

	channel, err := model.GetChannelById(channelID, true)
	if err != nil {
		return false, err
	}
	originModels := normalizeModelNames(channel.GetModels())
	nextModels := subtractModelNames(originModels, []string{modelName})
	if len(originModels) == len(nextModels) {
		return false, nil
	}
	channel.Models = strings.Join(nextModels, ",")
	if err := model.DB.Model(&model.Channel{}).Where("id = ?", channel.Id).Update("models", channel.Models).Error; err != nil {
		return false, err
	}
	if err := channel.UpdateAbilities(nil); err != nil {
		return true, err
	}
	model.BumpSyncTopic(model.SyncTopicChannels)
	return true, nil
}

func restoreChannelPublishedModel(channelID int, modelName string) (bool, error) {
	modelName = strings.TrimSpace(modelName)
	if channelID <= 0 || modelName == "" {
		return false, fmt.Errorf("invalid channel or model")
	}
	lock := channelProbeLock(channelID)
	lock.Lock()
	defer lock.Unlock()

	channel, err := model.GetChannelById(channelID, true)
	if err != nil {
		return false, err
	}
	originModels := normalizeModelNames(channel.GetModels())
	nextModels := mergeModelNames(originModels, []string{modelName})
	if len(originModels) == len(nextModels) {
		return false, nil
	}
	channel.Models = strings.Join(nextModels, ",")
	if err := model.DB.Model(&model.Channel{}).Where("id = ?", channel.Id).Update("models", channel.Models).Error; err != nil {
		return false, err
	}
	if err := channel.UpdateAbilities(nil); err != nil {
		return true, err
	}
	model.BumpSyncTopic(model.SyncTopicChannels)
	return true, nil
}

func appendChannelIgnoredUpstreamModel(channelID int, modelName string) (bool, error) {
	modelName = strings.TrimSpace(modelName)
	if channelID <= 0 || modelName == "" {
		return false, fmt.Errorf("invalid channel or model")
	}
	lock := channelProbeLock(channelID)
	lock.Lock()
	defer lock.Unlock()

	channel, err := model.GetChannelById(channelID, true)
	if err != nil {
		return false, err
	}
	settings := channel.GetOtherSettings()
	if isUpstreamModelIgnored(modelName, settings.UpstreamModelUpdateIgnoredModels) {
		return false, nil
	}
	settings.UpstreamModelUpdateIgnoredModels = mergeModelNames(settings.UpstreamModelUpdateIgnoredModels, []string{modelName})
	if err := updateChannelUpstreamModelSettings(channel, settings, false); err != nil {
		return false, err
	}
	return true, nil
}
