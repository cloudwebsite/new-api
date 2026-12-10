package nativebridge

import (
	"testing"

	"github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/relaykit/types"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLookupProfileExactAndRule(t *testing.T) {
	p, ok := LookupProfile("gemini-2.5-flash-preview-tts")
	require.True(t, ok)
	assert.Equal(t, types.RelayFormat(types.RelayFormatGemini), p.NativeFormat)
	assert.Equal(t, CapabilityTTS, p.Capability)

	p, ok = LookupProfile("Gemini-3.0-Flash-TTS")
	require.True(t, ok)
	assert.Equal(t, CapabilityTTS, p.Capability)

	p, ok = LookupProfile("imagen-4.0-generate-001")
	require.True(t, ok)
	assert.Equal(t, CapabilityImage, p.Capability)

	p, ok = LookupProfile("imagen-3.0-generate-002")
	require.True(t, ok)
	assert.Equal(t, CapabilityImage, p.Capability)

	_, ok = LookupProfile("gpt-4o")
	assert.False(t, ok)
}

func TestResolveChannelHandlesAndBridge(t *testing.T) {
	d := Resolve("gemini-2.5-flash-preview-tts", "gemini-2.5-flash-preview-tts", types.RelayFormatOpenAIAudio, constant.ChannelTypeMiniMax)
	assert.Equal(t, DecisionChannelHandles, d.Kind)

	d = Resolve("gemini-2.5-flash-preview-tts", "gemini-2.5-flash-preview-tts", types.RelayFormatOpenAIAudio, constant.ChannelTypeNewAPI)
	require.Equal(t, DecisionBridge, d.Kind)
	assert.Equal(t, BridgeOpenAIAudioToGeminiTTS, d.Bridge)

	d = Resolve("gemini-2.5-flash-preview-tts", "gemini-2.5-flash-preview-tts", types.RelayFormatOpenAIAudio, constant.ChannelTypeGemini)
	require.Equal(t, DecisionBridge, d.Kind)

	d = Resolve("gpt-4o", "gpt-4o", types.RelayFormatOpenAIAudio, constant.ChannelTypeOpenAI)
	assert.Equal(t, DecisionPassthrough, d.Kind)

	d = Resolve("imagen-4.0-generate-001", "imagen-4.0-generate-001", types.RelayFormatOpenAIImage, constant.ChannelTypeGemini)
	assert.Equal(t, DecisionChannelHandles, d.Kind)

	d = Resolve("imagen-4.0-generate-001", "imagen-4.0-generate-001", types.RelayFormatOpenAIImage, constant.ChannelTypeNewAPI)
	require.Equal(t, DecisionBridge, d.Kind)
	assert.Equal(t, BridgeOpenAIImageToGeminiImagen, d.Bridge)
}

func TestResolveAliasRealNameUsesUpstreamForRule(t *testing.T) {
	// 额外展示别名已解成真名；表键是真名，与额外供应商无关。
	d := Resolve("gemini-2.5-flash-preview-tts", "gemini-2.5-flash-preview-tts", types.RelayFormatOpenAIAudio, constant.ChannelTypeNewAPI)
	require.Equal(t, DecisionBridge, d.Kind)
}
