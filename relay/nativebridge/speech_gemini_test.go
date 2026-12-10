package nativebridge

import (
	"encoding/base64"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/relaykit/dto"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSpeechToGeminiTTS(t *testing.T) {
	req := dto.AudioRequest{Input: "hello", Voice: "alloy", ResponseFormat: "mp3"}
	out, err := SpeechToGeminiTTS(req, "gemini-2.5-flash-preview-tts")
	require.NoError(t, err)
	require.NotNil(t, out)
	require.Len(t, out.Contents, 1)
	assert.Equal(t, "hello", out.Contents[0].Parts[0].Text)
	assert.Equal(t, []string{"AUDIO"}, out.GenerationConfig.ResponseModalities)
	require.NotEmpty(t, out.GenerationConfig.SpeechConfig)

	var cfg map[string]any
	require.NoError(t, common.Unmarshal(out.GenerationConfig.SpeechConfig, &cfg))
	voiceCfg := cfg["voiceConfig"].(map[string]any)
	prebuilt := voiceCfg["prebuiltVoiceConfig"].(map[string]any)
	assert.Equal(t, "Kore", prebuilt["voiceName"])
}

func TestExtractGeminiTTSAudio(t *testing.T) {
	payload := base64.StdEncoding.EncodeToString([]byte("fake-audio"))
	resp := &dto.GeminiChatResponse{
		Candidates: []dto.GeminiChatCandidate{
			{
				Content: dto.GeminiChatContent{
					Parts: []dto.GeminiPart{
						{InlineData: &dto.GeminiInlineData{MimeType: "audio/mpeg", Data: payload}},
					},
				},
			},
		},
	}
	audio, mime, err := ExtractGeminiTTSAudio(resp)
	require.NoError(t, err)
	assert.Equal(t, "audio/mpeg", mime)
	assert.Equal(t, []byte("fake-audio"), audio)
}

func TestSpeechToGeminiTTSRequiresInput(t *testing.T) {
	_, err := SpeechToGeminiTTS(dto.AudioRequest{Voice: "Kore"}, "m")
	require.Error(t, err)
}
