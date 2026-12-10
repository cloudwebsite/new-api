package nativebridge

import (
	"encoding/base64"
	"fmt"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/relaykit/dto"
)

// SpeechToGeminiTTS 将 OpenAI /v1/audio/speech 请求转为 Gemini TTS generateContent body。
func SpeechToGeminiTTS(req dto.AudioRequest, upstreamModel string) (*dto.GeminiChatRequest, error) {
	input := strings.TrimSpace(req.Input)
	if input == "" {
		return nil, fmt.Errorf("audio speech input is required")
	}

	voice := mapOpenAIVoiceToGemini(req.Voice)
	speechConfig, err := common.Marshal(map[string]any{
		"voiceConfig": map[string]any{
			"prebuiltVoiceConfig": map[string]any{
				"voiceName": voice,
			},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("marshal speechConfig: %w", err)
	}

	out := &dto.GeminiChatRequest{
		Contents: []dto.GeminiChatContent{
			{
				Role: "user",
				Parts: []dto.GeminiPart{
					{Text: input},
				},
			},
		},
		GenerationConfig: dto.GeminiChatGenerationConfig{
			ResponseModalities: []string{"AUDIO"},
			SpeechConfig:       speechConfig,
		},
	}
	if strings.TrimSpace(upstreamModel) != "" {
		out.SetModelName(upstreamModel)
	}
	return out, nil
}

// ExtractGeminiTTSAudio 从 Gemini generateContent 响应取出音频字节与 MIME。
func ExtractGeminiTTSAudio(resp *dto.GeminiChatResponse) (audio []byte, mimeType string, err error) {
	if resp == nil {
		return nil, "", fmt.Errorf("empty gemini response")
	}
	for _, cand := range resp.Candidates {
		for _, part := range cand.Content.Parts {
			if part.InlineData == nil || strings.TrimSpace(part.InlineData.Data) == "" {
				continue
			}
			raw, decErr := base64.StdEncoding.DecodeString(part.InlineData.Data)
			if decErr != nil {
				raw, decErr = base64.RawStdEncoding.DecodeString(part.InlineData.Data)
			}
			if decErr != nil {
				return nil, "", fmt.Errorf("decode gemini inline audio: %w", decErr)
			}
			mime := strings.TrimSpace(part.InlineData.MimeType)
			if mime == "" {
				mime = "audio/mpeg"
			}
			return raw, mime, nil
		}
	}
	return nil, "", fmt.Errorf("gemini TTS response has no inline audio")
}

func mapOpenAIVoiceToGemini(voice string) string {
	v := strings.TrimSpace(voice)
	if v == "" {
		return "Kore"
	}
	// OpenAI 常用名 → Gemini prebuilt；未知则原样尝试（上游可拒）。
	switch strings.ToLower(v) {
	case "alloy", "echo", "fable", "onyx", "nova", "shimmer":
		return "Kore"
	default:
		// 已是 Gemini 音色名（如 Kore、Puck）则保留大小写习惯：首字母大写其余小写不强制
		return v
	}
}

// MimeToSpeechFormat 粗映射响应 MIME 到 OpenAI response_format 名（用于时长估算等）。
func MimeToSpeechFormat(mime, fallback string) string {
	m := strings.ToLower(strings.TrimSpace(mime))
	switch {
	case strings.Contains(m, "wav"):
		return "wav"
	case strings.Contains(m, "pcm"):
		return "pcm"
	case strings.Contains(m, "ogg"):
		return "opus"
	case strings.Contains(m, "mp3"), strings.Contains(m, "mpeg"):
		return "mp3"
	case strings.TrimSpace(fallback) != "":
		return fallback
	default:
		return "mp3"
	}
}
