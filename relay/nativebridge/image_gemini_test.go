package nativebridge

import (
	"testing"

	"github.com/QuantumNous/new-api/relaykit/dto"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestImageToGeminiImagen(t *testing.T) {
	n := uint(2)
	req := dto.ImageRequest{
		Prompt:  "a cat",
		N:       &n,
		Size:    "1792x1024",
		Quality: "hd",
	}
	out, err := ImageToGeminiImagen(req)
	require.NoError(t, err)
	require.NotNil(t, out)
	require.Len(t, out.Instances, 1)
	assert.Equal(t, "a cat", out.Instances[0].Prompt)
	assert.Equal(t, 2, out.Parameters.SampleCount)
	assert.Equal(t, "16:9", out.Parameters.AspectRatio)
	assert.Equal(t, "2K", out.Parameters.ImageSize)
}

func TestImageToGeminiImagenRequiresPrompt(t *testing.T) {
	_, err := ImageToGeminiImagen(dto.ImageRequest{Size: "1024x1024"})
	require.Error(t, err)
}

func TestGeminiImagenToOpenAIResponse(t *testing.T) {
	resp := &dto.GeminiImageResponse{
		Predictions: []dto.GeminiImagePrediction{
			{BytesBase64Encoded: "abc", MimeType: "image/png"},
			{BytesBase64Encoded: "skip", RaiFilteredReason: "blocked"},
			{BytesBase64Encoded: "def"},
		},
	}
	out, err := GeminiImagenToOpenAIResponse(resp)
	require.NoError(t, err)
	require.Len(t, out.Data, 2)
	assert.Equal(t, "abc", out.Data[0].B64Json)
	assert.Equal(t, "def", out.Data[1].B64Json)
	assert.Greater(t, out.Created, int64(0))
}

func TestImageToGeminiImagenAspectRatioPassthrough(t *testing.T) {
	out, err := ImageToGeminiImagen(dto.ImageRequest{Prompt: "x", Size: "3:2"})
	require.NoError(t, err)
	assert.Equal(t, "3:2", out.Parameters.AspectRatio)
}
