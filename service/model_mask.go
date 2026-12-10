package service

import (
	"strings"

	"github.com/MoeForge/moego/ojson"
	"github.com/QuantumNous/new-api/model"
)

// ClientFacingModelName used to globally remask real names. Extra-display aliases
// only rename the extra pricing card; real-name calls stay real. User logs should
// already store the client-facing name, so this hook is a passthrough.
func ClientFacingModelName(name string) string {
	return name
}

// RewriteResponseModelJSON sets the top-level model field to the client-facing name
// (what the client requested). Callers pass that name, not the resolved real id.
func RewriteResponseModelJSON(data []byte, clientFacingModel string) []byte {
	clientFacingModel = strings.TrimSpace(clientFacingModel)
	if len(data) == 0 || clientFacingModel == "" {
		return data
	}
	patched, err := ojson.SetBytes(data, "model", clientFacingModel)
	if err != nil || patched == nil {
		return data
	}
	return patched
}

// RewriteResponseModelJSONString is RewriteResponseModelJSON for SSE payload strings.
func RewriteResponseModelJSONString(data string, clientFacingModel string) string {
	if data == "" || strings.TrimSpace(clientFacingModel) == "" {
		return data
	}
	return string(RewriteResponseModelJSON([]byte(data), clientFacingModel))
}

// ClientFacingModelNames appends active extra-display aliases after real names.
// Global keyword remasking of the real names is no longer applied.
func ClientFacingModelNames(names []string) []string {
	return ClientFacingModelNamesMode(names, false)
}

// ClientFacingModelNamesMode builds /v1/models ids for the channel-group-limit switch.
// stripExtras=true（开关开）：只列真实名，不追加别名。
// stripExtras=false（开关关 / 公开）：有展示名别名的真实名不出现，只列别名；无别名的真实名保留。
func ClientFacingModelNamesMode(names []string, stripExtras bool) []string {
	if len(names) == 0 {
		return names
	}
	out := make([]string, 0, len(names)+8)
	seen := make(map[string]struct{}, len(names)+8)
	aliasByRealLower := map[string]string{}
	if !stripExtras {
		for _, alias := range model.ListExtraDisplayAliases() {
			alias = strings.TrimSpace(alias)
			if alias == "" {
				continue
			}
			real, ok := model.ResolveExtraDisplayAlias(alias)
			if !ok {
				continue
			}
			aliasByRealLower[strings.ToLower(real)] = alias
		}
	}
	for _, name := range names {
		name = strings.TrimSpace(name)
		if name == "" {
			continue
		}
		if !stripExtras {
			if alias, ok := aliasByRealLower[strings.ToLower(name)]; ok {
				key := strings.ToLower(alias)
				if _, exists := seen[key]; exists {
					continue
				}
				seen[key] = struct{}{}
				out = append(out, alias)
				continue
			}
		}
		key := strings.ToLower(name)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, name)
	}
	if stripExtras {
		return out
	}
	for _, alias := range model.ListExtraDisplayAliases() {
		alias = strings.TrimSpace(alias)
		if alias == "" {
			continue
		}
		key := strings.ToLower(alias)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, alias)
	}
	return out
}

// ApplyModelMaskToPricing is a no-op: main cards keep real names; extra cards are
// appended in model.updatePricing.
func ApplyModelMaskToPricing(pricing []model.Pricing, vendors []model.PricingVendor) ([]model.Pricing, []model.PricingVendor) {
	return pricing, vendors
}

// ApplyModelMaskToModelSquareOrder is a no-op (order keys stay real model names).
func ApplyModelMaskToModelSquareOrder(order ModelSquareOrder) ModelSquareOrder {
	return order
}

func init() {
	model.UserFacingModelNameHook = ClientFacingModelName
}

// MaskModelID is a passthrough; global keyword remasking was removed.
func MaskModelID(name string) string {
	return name
}

// MaskModelKeywordsInText is a passthrough.
func MaskModelKeywordsInText(text string) string {
	return text
}

// UnmaskModelID resolves a channel extra-display alias to the real model name.
func UnmaskModelID(name string) (string, bool) {
	return model.ResolveExtraDisplayAlias(name)
}

// ResolveInboundModelID maps a client-facing alias back to the channel/ability
// name before routing. Real model names are never rejected.
func ResolveInboundModelID(name string) (resolved string, rejected bool) {
	name = strings.TrimSpace(name)
	if name == "" {
		return name, false
	}
	if realName, ok := UnmaskModelID(name); ok {
		return realName, false
	}
	return name, false
}

// IsMaskedKeywordModel is always false: real names remain callable.
func IsMaskedKeywordModel(name string) bool {
	return false
}

// MaskVendorText is a passthrough.
func MaskVendorText(text string) string {
	return text
}

// MaskIconKey is a passthrough.
func MaskIconKey(icon string) string {
	return icon
}
