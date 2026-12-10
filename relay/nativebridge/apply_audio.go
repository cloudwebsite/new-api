package nativebridge

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
	relayconstant "github.com/QuantumNous/new-api/relay/constant"
	"github.com/QuantumNous/new-api/relaykit/dto"
	"github.com/QuantumNous/new-api/relaykit/types"
	"github.com/QuantumNous/new-api/setting/model_setting"

	"github.com/gin-gonic/gin"
)

const (
	contextKeyBridgeID  = "nativebridge_bridge_id"
	contextKeyAudioMime = "nativebridge_audio_mime"
)

// ErrProtocolUnsupported 习惯端点与真名原生协议不兼容且无法自动桥接（P1）。
var ErrProtocolUnsupported = errors.New("this model does not support the requested endpoint; use the model's native protocol instead")

// ProtocolUnsupportedMessage 返回给客户端的英文固定句（兼前端 i18n key）。
func ProtocolUnsupportedMessage(hintEndpoint string) string {
	hint := strings.TrimSpace(hintEndpoint)
	if hint == "" {
		return "This model does not support the requested endpoint. Please use a supported native endpoint for this model."
	}
	return fmt.Sprintf("This model does not support the requested endpoint. Please use %s instead.", hint)
}

// ResolveAudioSpeech 解析 /v1/audio/speech 入站是否需要桥接。
func ResolveAudioSpeech(info *relaycommon.RelayInfo) Decision {
	if info == nil {
		return Decision{Kind: DecisionPassthrough}
	}
	channelType := 0
	if info.ChannelMeta != nil {
		channelType = info.ChannelType
	}
	return Resolve(info.OriginModelName, info.UpstreamModelName, types.RelayFormatOpenAIAudio, channelType)
}

// PrepareSpeechBridge 在 ConvertAudioRequest 之前调用：若需桥则改写 URL/格式标记并返回 Gemini body reader。
// 返回 ok=false 表示不走桥（ChannelHandles / Passthrough）；error 为 P1 或转换失败。
func PrepareSpeechBridge(c *gin.Context, info *relaycommon.RelayInfo, request dto.AudioRequest) (body io.Reader, bridged bool, err error) {
	if info == nil || info.RelayMode != relayconstant.RelayModeAudioSpeech {
		return nil, false, nil
	}
	decision := ResolveAudioSpeech(info)
	switch decision.Kind {
	case DecisionChannelHandles, DecisionPassthrough:
		return nil, false, nil
	case DecisionReject:
		return nil, false, fmt.Errorf("%w: %s", ErrProtocolUnsupported, ProtocolUnsupportedMessage(decision.HintEndpoint))
	case DecisionBridge:
		if decision.Bridge != BridgeOpenAIAudioToGeminiTTS {
			return nil, false, fmt.Errorf("%w: %s", ErrProtocolUnsupported, ProtocolUnsupportedMessage(decision.HintEndpoint))
		}
		geminiReq, convErr := SpeechToGeminiTTS(request, info.UpstreamModelName)
		if convErr != nil {
			return nil, false, convErr
		}
		payload, marshalErr := common.Marshal(geminiReq)
		if marshalErr != nil {
			return nil, false, marshalErr
		}
		applyGeminiSpeechURL(info)
		markBridged(c, info, decision.Bridge)
		return bytes.NewReader(payload), true, nil
	default:
		return nil, false, nil
	}
}

func applyGeminiSpeechURL(info *relaycommon.RelayInfo) {
	if info == nil || info.ChannelMeta == nil {
		return
	}
	version := model_setting.GetGeminiVersionSetting(info.UpstreamModelName)
	modelName := strings.TrimSpace(info.UpstreamModelName)
	path := fmt.Sprintf("/%s/models/%s:generateContent", version, modelName)
	info.RequestURLPath = path
	info.FinalRequestRelayFormat = types.RelayFormatGemini
	// New API 等透传渠按 RequestURLPath 拼 URL；并让 SetupRequestHeader 走 Gemini key。
	info.RelayFormat = types.RelayFormatGemini
}

func markBridged(c *gin.Context, _ *relaycommon.RelayInfo, id BridgeID) {
	if c != nil {
		c.Set(contextKeyBridgeID, string(id))
	}
}

// IsSpeechBridged 当前请求是否已准备 Gemini TTS 桥。
func IsSpeechBridged(c *gin.Context) bool {
	if c == nil {
		return false
	}
	v, ok := c.Get(contextKeyBridgeID)
	if !ok {
		return false
	}
	s, _ := v.(string)
	return s == string(BridgeOpenAIAudioToGeminiTTS)
}

// WriteGeminiTTSAsSpeech 将上游 Gemini 响应写成 OpenAI speech 音频字节，并返回 usage。
func WriteGeminiTTSAsSpeech(c *gin.Context, resp *http.Response, info *relaycommon.RelayInfo) (*dto.Usage, error) {
	if resp == nil {
		return nil, fmt.Errorf("empty upstream response")
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	var geminiResp dto.GeminiChatResponse
	if err := common.Unmarshal(raw, &geminiResp); err != nil {
		return nil, fmt.Errorf("unmarshal gemini TTS response: %w", err)
	}
	audio, mime, err := ExtractGeminiTTSAudio(&geminiResp)
	if err != nil {
		return nil, err
	}
	format := "mp3"
	if audioReq, ok := info.Request.(*dto.AudioRequest); ok && audioReq != nil && audioReq.ResponseFormat != "" {
		format = MimeToSpeechFormat(mime, audioReq.ResponseFormat)
	} else {
		format = MimeToSpeechFormat(mime, "mp3")
	}
	if c != nil {
		c.Set(contextKeyAudioMime, mime)
		if ct := strings.TrimSpace(mime); ct != "" {
			c.Writer.Header().Set("Content-Type", ct)
		} else {
			c.Writer.Header().Set("Content-Type", "audio/mpeg")
		}
		c.Writer.WriteHeader(http.StatusOK)
		if _, wErr := c.Writer.Write(audio); wErr != nil {
			return nil, wErr
		}
	}
	usage := &dto.Usage{}
	if info != nil {
		usage.PromptTokens = info.GetEstimatePromptTokens()
		usage.TotalTokens = usage.PromptTokens
	}
	// 将 PCM/时长估算交给现有 OpenaiTTSHandler 逻辑较重；桥接路径先用 prompt 估算，
	// 若上游带 usageMetadata 则覆盖。
	if meta := geminiResp.GetUsageMetadata(); meta != nil {
		if meta.PromptTokenCount > 0 {
			usage.PromptTokens = meta.PromptTokenCount
		}
		if meta.CandidatesTokenCount > 0 {
			usage.CompletionTokens = meta.CandidatesTokenCount
		}
		if meta.TotalTokenCount > 0 {
			usage.TotalTokens = meta.TotalTokenCount
		} else {
			usage.TotalTokens = usage.PromptTokens + usage.CompletionTokens
		}
	}
	_ = format
	return usage, nil
}

// NeedsGeminiAuthHeader 桥接后透传渠应带 x-goog-api-key。
func NeedsGeminiAuthHeader(c *gin.Context, info *relaycommon.RelayInfo) bool {
	if IsSpeechBridged(c) || IsImageBridged(c) {
		return true
	}
	if info != nil && info.FinalRequestRelayFormat == types.RelayFormatGemini {
		return true
	}
	return false
}

// ChannelUsesGeminiGeneratePath 这些渠道类型在桥接后应用 Gemini generateContent URL。
func ChannelUsesGeminiGeneratePath(channelType int) bool {
	switch channelType {
	case constant.ChannelTypeGemini, constant.ChannelTypeVertexAi,
		constant.ChannelTypeNewAPI, constant.ChannelTypeSub2API:
		return true
	default:
		return false
	}
}
