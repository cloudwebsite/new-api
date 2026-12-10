package nativebridge

import (
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/QuantumNous/new-api/common"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
	relayconstant "github.com/QuantumNous/new-api/relay/constant"
	"github.com/QuantumNous/new-api/relaykit/dto"
	"github.com/QuantumNous/new-api/relaykit/types"
	"github.com/QuantumNous/new-api/setting/model_setting"

	"github.com/gin-gonic/gin"
)

// ResolveOpenAIImage 解析 /v1/images/* 入站是否需要桥接。
func ResolveOpenAIImage(info *relaycommon.RelayInfo) Decision {
	if info == nil {
		return Decision{Kind: DecisionPassthrough}
	}
	channelType := 0
	if info.ChannelMeta != nil {
		channelType = info.ChannelType
	}
	return Resolve(info.OriginModelName, info.UpstreamModelName, types.RelayFormatOpenAIImage, channelType)
}

// PrepareImageBridge 在 ConvertImageRequest 之前调用：若需桥则改写 URL/格式并返回 Imagen JSON。
// 仅 generations；edits 命中档案时走 P1。返回 bridged=false 表示 ChannelHandles / Passthrough。
func PrepareImageBridge(c *gin.Context, info *relaycommon.RelayInfo, request dto.ImageRequest) (jsonBody []byte, bridged bool, err error) {
	if info == nil {
		return nil, false, nil
	}
	switch info.RelayMode {
	case relayconstant.RelayModeImagesGenerations:
		// ok
	case relayconstant.RelayModeImagesEdits:
		decision := ResolveOpenAIImage(info)
		if decision.Kind == DecisionPassthrough || decision.Kind == DecisionChannelHandles {
			return nil, false, nil
		}
		return nil, false, fmt.Errorf("%w: %s", ErrProtocolUnsupported, ProtocolUnsupportedMessage(decision.HintEndpoint))
	default:
		return nil, false, nil
	}

	decision := ResolveOpenAIImage(info)
	switch decision.Kind {
	case DecisionChannelHandles, DecisionPassthrough:
		return nil, false, nil
	case DecisionReject:
		return nil, false, fmt.Errorf("%w: %s", ErrProtocolUnsupported, ProtocolUnsupportedMessage(decision.HintEndpoint))
	case DecisionBridge:
		if decision.Bridge != BridgeOpenAIImageToGeminiImagen {
			return nil, false, fmt.Errorf("%w: %s", ErrProtocolUnsupported, ProtocolUnsupportedMessage(decision.HintEndpoint))
		}
		imagenReq, convErr := ImageToGeminiImagen(request)
		if convErr != nil {
			return nil, false, convErr
		}
		payload, marshalErr := common.Marshal(imagenReq)
		if marshalErr != nil {
			return nil, false, marshalErr
		}
		applyGeminiImagenURL(info)
		markBridged(c, info, decision.Bridge)
		return payload, true, nil
	default:
		return nil, false, nil
	}
}

func applyGeminiImagenURL(info *relaycommon.RelayInfo) {
	if info == nil || info.ChannelMeta == nil {
		return
	}
	version := model_setting.GetGeminiVersionSetting(info.UpstreamModelName)
	modelName := strings.TrimSpace(info.UpstreamModelName)
	path := fmt.Sprintf("/%s/models/%s:predict", version, modelName)
	info.RequestURLPath = path
	info.FinalRequestRelayFormat = types.RelayFormatGemini
	info.RelayFormat = types.RelayFormatGemini
}

// IsImageBridged 当前请求是否已准备 Imagen 桥。
func IsImageBridged(c *gin.Context) bool {
	if c == nil {
		return false
	}
	v, ok := c.Get(contextKeyBridgeID)
	if !ok {
		return false
	}
	s, _ := v.(string)
	return s == string(BridgeOpenAIImageToGeminiImagen)
}

// WriteGeminiImagenAsOpenAIImage 将上游 Imagen 响应写成 OpenAI images JSON，并按载荷结算张数。
func WriteGeminiImagenAsOpenAIImage(c *gin.Context, resp *http.Response, info *relaycommon.RelayInfo) (*dto.Usage, error) {
	if resp == nil {
		return nil, fmt.Errorf("empty upstream response")
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	var imagenResp dto.GeminiImageResponse
	if err := common.Unmarshal(raw, &imagenResp); err != nil {
		return nil, fmt.Errorf("unmarshal imagen response: %w", err)
	}
	openAIResp, err := GeminiImagenToOpenAIResponse(&imagenResp)
	if err != nil {
		return nil, err
	}
	jsonResponse, err := common.Marshal(openAIResp)
	if err != nil {
		return nil, err
	}
	if info != nil {
		info.UpdateImageCount(int64(len(openAIResp.Data)))
	}
	if c != nil {
		c.Writer.Header().Set("Content-Type", "application/json")
		c.Writer.WriteHeader(http.StatusOK)
		if _, wErr := c.Writer.Write(jsonResponse); wErr != nil {
			return nil, wErr
		}
	}
	const imageTokens = 258
	n := len(openAIResp.Data)
	return &dto.Usage{
		PromptTokens:     imageTokens * n,
		CompletionTokens: 0,
		TotalTokens:      imageTokens * n,
	}, nil
}
