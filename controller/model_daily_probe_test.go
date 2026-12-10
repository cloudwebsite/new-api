package controller

import (
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/relaykit/dto"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIsUpstreamModelIgnored(t *testing.T) {
	t.Parallel()

	assert.True(t, isUpstreamModelIgnored("gpt-4o", []string{"gpt-4o"}))
	assert.False(t, isUpstreamModelIgnored("gpt-4o-mini", []string{"gpt-4o"}))
	assert.True(t, isUpstreamModelIgnored("gpt-4o-2024-08-06", []string{"regex:^gpt-4o"}))
	assert.False(t, isUpstreamModelIgnored("claude-3-5-sonnet", []string{"regex:^gpt-"}))
}

func TestLooksLikeNonChatModel(t *testing.T) {
	t.Parallel()

	assert.True(t, looksLikeNonChatModel("text-embedding-3-small"))
	assert.True(t, looksLikeNonChatModel("bge-m3"))
	assert.True(t, looksLikeNonChatModel("dall-e-3"))
	assert.True(t, looksLikeNonChatModel("whisper-1"))
	assert.True(t, looksLikeNonChatModel("tts-1-hd"))
	assert.True(t, looksLikeNonChatModel("gemini-2.5-flash-preview-tts"))
	assert.True(t, looksLikeNonChatModel("gpt-4o-audio-preview"))
	assert.True(t, looksLikeNonChatModel("gpt-4o-realtime-preview"))
	assert.True(t, looksLikeNonChatModel("sora-2"))
	assert.True(t, looksLikeNonChatModel("veo-3"))
	assert.False(t, looksLikeNonChatModel("gpt-4o"))
	assert.False(t, looksLikeNonChatModel("claude-3-5-sonnet"))
	assert.False(t, looksLikeNonChatModel("gemini-2.5-flash"))
}

func TestResolveChatProbeEndpointPrefersChatEndpoints(t *testing.T) {
	t.Parallel()

	channel := &model.Channel{Type: constant.ChannelTypeOpenAI}
	endpoint, ok := resolveChatProbeEndpoint(channel, "gpt-4o")
	require.True(t, ok)
	assert.Equal(t, string(constant.EndpointTypeOpenAI), endpoint)

	endpoint, ok = resolveChatProbeEndpoint(channel, "text-embedding-3-small")
	assert.False(t, ok)
	assert.Empty(t, endpoint)

	endpoint, ok = resolveChatProbeEndpoint(channel, "whisper-1")
	assert.False(t, ok)
	assert.Empty(t, endpoint)

	endpoint, ok = resolveChatProbeEndpoint(channel, "sora-2")
	assert.False(t, ok)
	assert.Empty(t, endpoint)

	gemini := &model.Channel{Type: constant.ChannelTypeGemini}
	endpoint, ok = resolveChatProbeEndpoint(gemini, "gemini-2.5-flash-preview-tts")
	assert.False(t, ok)
	assert.Empty(t, endpoint)

	endpoint, ok = resolveChatProbeEndpoint(gemini, "gemini-2.5-flash")
	require.True(t, ok)
	assert.Contains(t, []string{
		string(constant.EndpointTypeGemini),
		string(constant.EndpointTypeOpenAI),
	}, endpoint)
}

func TestCollectModelDailyProbeTargetsSkipsManualDisabledAndIgnored(t *testing.T) {
	t.Parallel()

	enabled := &model.Channel{
		Id:     1,
		Type:   constant.ChannelTypeOpenAI,
		Status: common.ChannelStatusEnabled,
		Models: "gpt-4o,text-embedding-3-small,ignored-model",
	}
	enabled.SetOtherSettings(dto.ChannelOtherSettings{
		UpstreamModelUpdateIgnoredModels: []string{"ignored-model"},
	})

	manualDisabled := &model.Channel{
		Id:     2,
		Type:   constant.ChannelTypeOpenAI,
		Status: common.ChannelStatusManuallyDisabled,
		Models: "gpt-4o-mini",
	}

	targets := collectModelDailyProbeTargetsWithDelisted([]*model.Channel{enabled, manualDisabled}, nil)
	require.Len(t, targets, 1)
	assert.Equal(t, "gpt-4o", targets[0].ModelName)
	assert.Equal(t, string(constant.EndpointTypeOpenAI), targets[0].EndpointType)
}

func TestCollectModelDailyProbeTargetsIncludesDelistedSkipsIgnored(t *testing.T) {
	t.Parallel()

	channel := &model.Channel{
		Id:     3,
		Type:   constant.ChannelTypeOpenAI,
		Status: common.ChannelStatusEnabled,
		Models: "gpt-4o",
	}
	channel.SetOtherSettings(dto.ChannelOtherSettings{
		UpstreamModelUpdateIgnoredModels: []string{"ignored-delisted"},
	})

	targets := collectModelDailyProbeTargetsWithDelisted(
		[]*model.Channel{channel},
		map[int][]string{
			3: {"delisted-chat", "ignored-delisted", "text-embedding-3-small"},
		},
	)
	names := make([]string, 0, len(targets))
	for _, target := range targets {
		names = append(names, target.ModelName)
	}
	assert.ElementsMatch(t, []string{"gpt-4o", "delisted-chat"}, names)
}

func TestBuildTestRequestWithPromptUsesPing(t *testing.T) {
	t.Parallel()

	req := buildTestRequestWithPrompt("gpt-4o", string(constant.EndpointTypeOpenAI), nil, false, "ping")
	openaiReq, ok := req.(*dto.GeneralOpenAIRequest)
	require.True(t, ok)
	require.Len(t, openaiReq.Messages, 1)
	assert.Equal(t, "ping", openaiReq.Messages[0].Content)
}
