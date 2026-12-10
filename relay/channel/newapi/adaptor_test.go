package newapi

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/QuantumNous/new-api/common"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
	relayconstant "github.com/QuantumNous/new-api/relay/constant"
	"github.com/QuantumNous/new-api/relaykit/dto"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestConvertAudioSpeechDelegatesToOpenAI(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest(http.MethodPost, "/v1/audio/speech", nil)
	c.Request.Header.Set("Content-Type", "application/json")

	info := &relaycommon.RelayInfo{
		RelayMode: relayconstant.RelayModeAudioSpeech,
		ChannelMeta: &relaycommon.ChannelMeta{
			UpstreamModelName: "tts-1",
		},
	}
	req := dto.AudioRequest{
		Model: "tts-1",
		Input: "hello",
		Voice: "alloy",
	}

	adaptor := &Adaptor{}
	adaptor.Init(info)
	body, err := adaptor.ConvertAudioRequest(c, info, req)
	require.NoError(t, err)
	require.NotNil(t, body)

	raw, err := io.ReadAll(body)
	require.NoError(t, err)

	var parsed dto.AudioRequest
	require.NoError(t, common.Unmarshal(raw, &parsed))
	require.Equal(t, "tts-1", parsed.Model)
	require.Equal(t, "hello", parsed.Input)
	require.Equal(t, "alloy", parsed.Voice)
}

func TestConvertRerankDelegatesToOpenAI(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())

	adaptor := &Adaptor{}
	req := dto.RerankRequest{Model: "rerank-model", Query: "q", Documents: []any{"a"}}
	got, err := adaptor.ConvertRerankRequest(c, relayconstant.RelayModeRerank, req)
	require.NoError(t, err)
	require.Equal(t, req, got)
}

func TestSelectRequestTransportMatchesOpenAI(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name        string
		relayMode   int
		contentType string
		want        requestTransport
	}{
		{name: "speech json", relayMode: relayconstant.RelayModeAudioSpeech, contentType: "application/json", want: requestTransportAPI},
		{name: "transcription form", relayMode: relayconstant.RelayModeAudioTranscription, contentType: "multipart/form-data", want: requestTransportForm},
		{name: "translation form", relayMode: relayconstant.RelayModeAudioTranslation, contentType: "multipart/form-data", want: requestTransportForm},
		{name: "image edits form", relayMode: relayconstant.RelayModeImagesEdits, contentType: "multipart/form-data", want: requestTransportForm},
		{name: "image edits json", relayMode: relayconstant.RelayModeImagesEdits, contentType: "application/json", want: requestTransportAPI},
		{name: "realtime", relayMode: relayconstant.RelayModeRealtime, want: requestTransportWSS},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, _ := gin.CreateTestContext(httptest.NewRecorder())
			c.Request = httptest.NewRequest(http.MethodPost, "/", nil)
			if tt.contentType != "" {
				c.Request.Header.Set("Content-Type", tt.contentType)
			}
			got := selectRequestTransport(c, &relaycommon.RelayInfo{RelayMode: tt.relayMode})
			require.Equal(t, tt.want, got)
		})
	}
}
