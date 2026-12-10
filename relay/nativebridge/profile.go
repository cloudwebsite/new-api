package nativebridge

import (
	"strings"

	"github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/relaykit/types"
)

// Capability 标识档案面向的能力（如表内 TTS / 图像）。
type Capability string

const (
	CapabilityTTS   Capability = "tts"
	CapabilityImage Capability = "image"
)

// Profile 按能力真名登记：原生协议与可从哪些习惯端点桥过来。
// 键是真名，与额外展示供应商无关。
type Profile struct {
	NativeFormat    types.RelayFormat
	Capability      Capability
	HabitualClients []types.RelayFormat
	// HintEndpoint 供 P1 文案提示客户端应使用的原生端点。
	HintEndpoint string
}

// BridgeID 共享桥标识。
type BridgeID string

const (
	BridgeOpenAIAudioToGeminiTTS    BridgeID = "openai_audio_to_gemini_tts"
	BridgeOpenAIImageToGeminiImagen BridgeID = "openai_image_to_gemini_imagen"
)

// DecisionKind 解析结果。
type DecisionKind int

const (
	// DecisionPassthrough 无档案命中，保持现网行为。
	DecisionPassthrough DecisionKind = iota
	// DecisionChannelHandles 渠道已能处理该习惯端点，不抢桥。
	DecisionChannelHandles
	// DecisionBridge 需走共享 Bridge。
	DecisionBridge
	// DecisionReject 能判定错配但无桥或参数无法映射。
	DecisionReject
)

// Decision 是 Resolve 的结果。
type Decision struct {
	Kind         DecisionKind
	Bridge       BridgeID
	NativeFormat types.RelayFormat
	Capability   Capability
	HintEndpoint string
	Profile      *Profile
}

// exactProfiles 精确真名表（表为主）。可继续追加已知 speech / images 错配。
var exactProfiles = map[string]Profile{
	"gemini-2.5-flash-preview-tts":  geminiTTSprofile(),
	"gemini-2.5-pro-preview-tts":    geminiTTSprofile(),
	"gemini-2.0-flash-preview-tts":  geminiTTSprofile(),
	"imagen-4.0-generate-001":       geminiImagenProfile(),
	"imagen-4.0-ultra-generate-001": geminiImagenProfile(),
	"imagen-4.0-fast-generate-001":  geminiImagenProfile(),
}

func geminiTTSprofile() Profile {
	return Profile{
		NativeFormat:    types.RelayFormatGemini,
		Capability:      CapabilityTTS,
		HabitualClients: []types.RelayFormat{types.RelayFormatOpenAIAudio},
		HintEndpoint:    "/v1beta/models/{model}:generateContent",
	}
}

func geminiImagenProfile() Profile {
	return Profile{
		NativeFormat:    types.RelayFormatGemini,
		Capability:      CapabilityImage,
		HabitualClients: []types.RelayFormat{types.RelayFormatOpenAIImage},
		HintEndpoint:    "/v1beta/models/{model}:predict",
	}
}

// LookupProfile 表为主、规则为辅；realName 必须是解别名后的能力真名。
func LookupProfile(realName string) (Profile, bool) {
	name := strings.TrimSpace(realName)
	if name == "" {
		return Profile{}, false
	}
	if p, ok := exactProfiles[strings.ToLower(name)]; ok {
		return p, true
	}
	if p, ok := exactProfiles[name]; ok {
		return p, true
	}
	folded := strings.ToLower(name)
	// 规则为辅：gemini* 且含 tts
	if strings.Contains(folded, "gemini") && strings.Contains(folded, "tts") {
		return geminiTTSprofile(), true
	}
	// 规则为辅：imagen 前缀（Imagen 原生 predict）
	if strings.HasPrefix(folded, "imagen") {
		return geminiImagenProfile(), true
	}
	return Profile{}, false
}

// ChannelHandlesHabitual 渠道自身已实现该习惯端点（不抢桥）。
func ChannelHandlesHabitual(channelType int, client types.RelayFormat) bool {
	switch client {
	case types.RelayFormatOpenAIAudio:
		switch channelType {
		case constant.ChannelTypeMiniMax, constant.ChannelTypeVolcEngine:
			return true
		}
	case types.RelayFormatOpenAIImage:
		// Gemini / Vertex 已在 adaptor 内把 OpenAI images 转到 Imagen predict。
		switch channelType {
		case constant.ChannelTypeGemini, constant.ChannelTypeVertexAi:
			return true
		}
	}
	return false
}

// BridgeFor 返回习惯→原生对应的桥 ID。
func BridgeFor(client, native types.RelayFormat, cap Capability) (BridgeID, bool) {
	if client == types.RelayFormatOpenAIAudio && native == types.RelayFormatGemini && cap == CapabilityTTS {
		return BridgeOpenAIAudioToGeminiTTS, true
	}
	if client == types.RelayFormatOpenAIImage && native == types.RelayFormatGemini && cap == CapabilityImage {
		return BridgeOpenAIImageToGeminiImagen, true
	}
	return "", false
}
