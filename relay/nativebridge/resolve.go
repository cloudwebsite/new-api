package nativebridge

import (
	"strings"

	"github.com/QuantumNous/new-api/relaykit/types"
)

// Resolve 按真名档案 + 入站习惯格式 + 渠道类型决定是否桥接。
// realName / upstreamName 均为解别名后的名字；优先用 upstreamName 做规则命中（mapping 后），
// 档案查找先 upstream 再 real（表键仍是真名语义，mapping 后名也可能是 gemini-*-tts）。
func Resolve(realName, upstreamName string, client types.RelayFormat, channelType int) Decision {
	if ChannelHandlesHabitual(channelType, client) {
		return Decision{Kind: DecisionChannelHandles}
	}

	profile, ok := LookupProfile(firstNonEmpty(upstreamName, realName))
	if !ok {
		profile, ok = LookupProfile(realName)
	}
	if !ok {
		return Decision{Kind: DecisionPassthrough}
	}

	if clientMatchesNative(client, profile) {
		// 客户端已打原生面，无需桥。
		return Decision{Kind: DecisionPassthrough, Profile: &profile, NativeFormat: profile.NativeFormat, Capability: profile.Capability, HintEndpoint: profile.HintEndpoint}
	}

	if !habitualAllowed(client, profile) {
		return Decision{
			Kind:         DecisionReject,
			NativeFormat: profile.NativeFormat,
			Capability:   profile.Capability,
			HintEndpoint: profile.HintEndpoint,
			Profile:      &profile,
		}
	}

	bridge, ok := BridgeFor(client, profile.NativeFormat, profile.Capability)
	if !ok {
		return Decision{
			Kind:         DecisionReject,
			NativeFormat: profile.NativeFormat,
			Capability:   profile.Capability,
			HintEndpoint: profile.HintEndpoint,
			Profile:      &profile,
		}
	}

	return Decision{
		Kind:         DecisionBridge,
		Bridge:       bridge,
		NativeFormat: profile.NativeFormat,
		Capability:   profile.Capability,
		HintEndpoint: profile.HintEndpoint,
		Profile:      &profile,
	}
}

func clientMatchesNative(client types.RelayFormat, p Profile) bool {
	return client == p.NativeFormat
}

func habitualAllowed(client types.RelayFormat, p Profile) bool {
	for _, h := range p.HabitualClients {
		if h == client {
			return true
		}
	}
	return false
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}
