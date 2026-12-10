package relay

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/QuantumNous/new-api/common"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
	"github.com/QuantumNous/new-api/relay/helper"
	"github.com/QuantumNous/new-api/relay/nativebridge"
	"github.com/QuantumNous/new-api/relaykit/dto"
	"github.com/QuantumNous/new-api/relaykit/types"
	"github.com/QuantumNous/new-api/service"

	"github.com/gin-gonic/gin"
)

func AudioHelper(c *gin.Context, info *relaycommon.RelayInfo) (newAPIError *types.NewAPIError) {
	info.InitChannelMeta(c)

	audioReq, ok := info.Request.(*dto.AudioRequest)
	if !ok {
		return types.NewError(errors.New("invalid request type"), types.ErrorCodeInvalidRequest, types.ErrOptionWithSkipRetry())
	}

	request, err := common.DeepCopy(audioReq)
	if err != nil {
		return types.NewError(fmt.Errorf("failed to copy request to AudioRequest: %w", err), types.ErrorCodeInvalidRequest, types.ErrOptionWithSkipRetry())
	}

	err = helper.ModelMappedHelper(c, info, request)
	if err != nil {
		return types.NewError(err, types.ErrorCodeChannelModelMappedError, types.ErrOptionWithSkipRetry())
	}

	adaptor := GetAdaptor(info.ApiType)
	if adaptor == nil {
		return types.NewError(fmt.Errorf("invalid api type: %d", info.ApiType), types.ErrorCodeInvalidApiType, types.ErrOptionWithSkipRetry())
	}
	adaptor.Init(info)

	// 共享 Bridge：习惯 speech → 真名原生协议（如 Gemini TTS）；表键为真名，与额外展示供应商无关。
	bridgedBody, bridged, bridgeErr := nativebridge.PrepareSpeechBridge(c, info, *request)
	if bridgeErr != nil {
		if errors.Is(bridgeErr, nativebridge.ErrProtocolUnsupported) {
			return types.NewErrorWithStatusCode(
				bridgeErr,
				types.ErrorCodeChannelProtocolUnsupported,
				http.StatusBadRequest,
				types.ErrOptionWithSkipRetry(),
			)
		}
		return types.NewError(bridgeErr, types.ErrorCodeConvertRequestFailed, types.ErrOptionWithSkipRetry())
	}

	var ioReader = bridgedBody
	if !bridged {
		var convErr error
		ioReader, convErr = adaptor.ConvertAudioRequest(c, info, *request)
		if convErr != nil {
			return types.NewError(convErr, types.ErrorCodeConvertRequestFailed, types.ErrOptionWithSkipRetry())
		}
	}

	resp, err := adaptor.DoRequest(c, info, ioReader)
	if err != nil {
		return types.NewOpenAIError(err, types.ErrorCodeDoRequestFailed, http.StatusInternalServerError)
	}
	statusCodeMappingStr := c.GetString("status_code_mapping")

	var httpResp *http.Response
	if resp != nil {
		httpResp = resp.(*http.Response)
		if httpResp.StatusCode != http.StatusOK {
			newAPIError = service.RelayErrorHandler(c.Request.Context(), httpResp, false)
			service.ResetStatusCode(newAPIError, statusCodeMappingStr)
			return newAPIError
		}
	}

	var usage any
	if bridged {
		u, writeErr := nativebridge.WriteGeminiTTSAsSpeech(c, httpResp, info)
		if writeErr != nil {
			return types.NewError(writeErr, types.ErrorCodeBadResponseBody, types.ErrOptionWithSkipRetry())
		}
		usage = u
	} else {
		var respErr *types.NewAPIError
		usage, respErr = adaptor.DoResponse(c, httpResp, info)
		if respErr != nil {
			service.ResetStatusCode(respErr, statusCodeMappingStr)
			return respErr
		}
	}

	if usage.(*dto.Usage).CompletionTokenDetails.AudioTokens > 0 || usage.(*dto.Usage).PromptTokensDetails.AudioTokens > 0 {
		service.PostAudioConsumeQuota(c, info, usage.(*dto.Usage), nil)
	} else {
		service.PostTextConsumeQuota(c, info, usage.(*dto.Usage), nil)
	}

	return nil
}
