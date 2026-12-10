package nativebridge

import (
	"fmt"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/relaykit/dto"

	"github.com/samber/lo"
)

// ImageToGeminiImagen 将 OpenAI /v1/images/generations 请求转为 Gemini Imagen :predict body。
func ImageToGeminiImagen(req dto.ImageRequest) (*dto.GeminiImageRequest, error) {
	prompt := strings.TrimSpace(req.Prompt)
	if prompt == "" {
		return nil, fmt.Errorf("image prompt is required")
	}

	aspectRatio := "1:1"
	size := strings.TrimSpace(req.Size)
	if size != "" {
		if strings.Contains(size, ":") {
			aspectRatio = size
		} else {
			switch size {
			case "256x256", "512x512", "1024x1024":
				aspectRatio = "1:1"
			case "1536x1024":
				aspectRatio = "3:2"
			case "1024x1536":
				aspectRatio = "2:3"
			case "1024x1792":
				aspectRatio = "9:16"
			case "1792x1024":
				aspectRatio = "16:9"
			}
		}
	}

	sampleCount := int(lo.FromPtrOr(req.N, uint(1)))
	if sampleCount < 1 {
		sampleCount = 1
	}
	if uint(sampleCount) > dto.MaxImageN {
		return nil, fmt.Errorf("image n exceeds maximum of %d", dto.MaxImageN)
	}

	out := &dto.GeminiImageRequest{
		Instances: []dto.GeminiImageInstance{
			{Prompt: prompt},
		},
		Parameters: dto.GeminiImageParameters{
			SampleCount:      sampleCount,
			AspectRatio:      aspectRatio,
			PersonGeneration: "allow_adult",
		},
	}

	if req.Quality != "" {
		imageSize := "1K"
		switch req.Quality {
		case "hd", "high", "2K":
			imageSize = "2K"
		case "standard", "medium", "low", "auto", "1K":
			imageSize = "1K"
		}
		out.Parameters.ImageSize = imageSize
	}

	return out, nil
}

// GeminiImagenToOpenAIResponse 将 Imagen predict 响应编回 OpenAI images 形态。
func GeminiImagenToOpenAIResponse(resp *dto.GeminiImageResponse) (*dto.ImageResponse, error) {
	if resp == nil {
		return nil, fmt.Errorf("empty imagen response")
	}
	if len(resp.Predictions) == 0 {
		return nil, fmt.Errorf("no images generated")
	}
	out := &dto.ImageResponse{
		Created: common.GetTimestamp(),
		Data:    make([]dto.ImageData, 0, len(resp.Predictions)),
	}
	for _, prediction := range resp.Predictions {
		if prediction.RaiFilteredReason != "" {
			continue
		}
		if strings.TrimSpace(prediction.BytesBase64Encoded) == "" {
			continue
		}
		out.Data = append(out.Data, dto.ImageData{
			B64Json: prediction.BytesBase64Encoded,
		})
	}
	if len(out.Data) == 0 {
		return nil, fmt.Errorf("imagen response has no usable image payloads")
	}
	return out, nil
}
