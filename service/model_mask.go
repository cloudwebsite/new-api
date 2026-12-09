package service

import (
	"sort"
	"strings"
	"unicode"

	"github.com/MoeForge/moego/ojson"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/setting/operation_setting"
)

// ClientFacingModelName returns the model name shown to end users and API tokens.
func ClientFacingModelName(realName string) string {
	return MaskModelID(realName)
}

// RewriteResponseModelJSON sets the top-level model field to the client-facing name.
func RewriteResponseModelJSON(data []byte, realOriginModel string) []byte {
	if !operation_setting.IsModelMaskEnabled() || len(data) == 0 {
		return data
	}
	facing := ClientFacingModelName(realOriginModel)
	if facing == "" {
		return data
	}
	patched, err := ojson.SetBytes(data, "model", facing)
	if err != nil || patched == nil {
		return data
	}
	return patched
}

// RewriteResponseModelJSONString is RewriteResponseModelJSON for SSE payload strings.
func RewriteResponseModelJSONString(data string, realOriginModel string) string {
	if !operation_setting.IsModelMaskEnabled() || data == "" {
		return data
	}
	return string(RewriteResponseModelJSON([]byte(data), realOriginModel))
}

// ClientFacingModelNames rewrites a model-id list for end-user / token APIs.
func ClientFacingModelNames(names []string) []string {
	if !operation_setting.IsModelMaskEnabled() || len(names) == 0 {
		return names
	}
	out := make([]string, len(names))
	for i, name := range names {
		out[i] = MaskModelID(name)
	}
	return out
}

// ApplyModelMaskToPricing returns user-facing copies of pricing rows and vendors.
func ApplyModelMaskToPricing(pricing []model.Pricing, vendors []model.PricingVendor) ([]model.Pricing, []model.PricingVendor) {
	if !operation_setting.IsModelMaskEnabled() {
		return pricing, vendors
	}
	maskedPricing := make([]model.Pricing, len(pricing))
	usedVendorIDs := make(map[int]struct{}, len(pricing))
	for i, item := range pricing {
		item.ModelName = MaskModelID(item.ModelName)
		// Descriptions/tags often embed real model ids; mask those keywords too
		// so /api/pricing does not leak names after ModelName is rewritten.
		item.Description = MaskVendorText(MaskModelKeywordsInText(item.Description))
		item.Tags = MaskVendorText(MaskModelKeywordsInText(item.Tags))
		item.Icon = MaskIconKey(item.Icon)
		item.OwnerBy = MaskVendorText(item.OwnerBy)
		if item.VendorID == -1012 {
			item.VendorID = 0
		} else if item.VendorID != 0 {
			usedVendorIDs[item.VendorID] = struct{}{}
		}
		maskedPricing[i] = item
	}
		maskedVendors := make([]model.PricingVendor, 0, len(vendors))
		keptVendorIDs := make(map[int]struct{}, len(vendors))
		for _, vendor := range vendors {
			if vendor.ID == -1012 {
				continue
			}
			if _, ok := usedVendorIDs[vendor.ID]; !ok {
				continue
			}
			vendor.Name = MaskVendorText(vendor.Name)
			vendor.Description = MaskVendorText(MaskModelKeywordsInText(vendor.Description))
			vendor.Icon = MaskIconKey(vendor.Icon)
			// 文案被替换成空时仍保留厂商条目，避免 pricing.vendor_id 对不上 vendors。
			maskedVendors = append(maskedVendors, vendor)
			keptVendorIDs[vendor.ID] = struct{}{}
		}
		for i := range maskedPricing {
			if maskedPricing[i].VendorID == 0 {
				continue
			}
			if _, ok := keptVendorIDs[maskedPricing[i].VendorID]; !ok {
				maskedPricing[i].VendorID = 0
			}
		}
		return maskedPricing, maskedVendors
	}

// ApplyModelMaskToModelSquareOrder rewrites order lists built from real names so
// they match the masked model_name values returned with pricing.
func ApplyModelMaskToModelSquareOrder(order ModelSquareOrder) ModelSquareOrder {
	if !operation_setting.IsModelMaskEnabled() {
		return order
	}
	return ModelSquareOrder{
		Recommended: maskModelSquareOrderNames(order.Recommended),
		Requests:    maskModelSquareOrderNames(order.Requests),
		Tokens:      maskModelSquareOrderNames(order.Tokens),
	}
}

func maskModelSquareOrderNames(names []string) []string {
	if len(names) == 0 {
		return names
	}
	out := make([]string, 0, len(names))
	seen := make(map[string]struct{}, len(names))
	for _, name := range names {
		masked := MaskModelID(name)
		if _, ok := seen[masked]; ok {
			continue
		}
		seen[masked] = struct{}{}
		out = append(out, masked)
	}
	return out
}

func init() {
	// Mask user-facing log model names on read so the database keeps real names
	// for admin search and settlement diagnostics.
	model.UserFacingModelNameHook = ClientFacingModelName
}

type modelMaskCompiledRule struct {
	Keyword string
	Replace string
	Scope   string
}

func enabledModelMaskRules(scope string) []modelMaskCompiledRule {
	rules := operation_setting.EffectiveModelMaskRules()
	compiled := make([]modelMaskCompiledRule, 0, len(rules))
	for _, rule := range rules {
		if !rule.Enabled {
			continue
		}
		if scope != "" && rule.Scope != scope {
			continue
		}
		keyword := strings.TrimSpace(rule.Keyword)
		if keyword == "" {
			continue
		}
		compiled = append(compiled, modelMaskCompiledRule{
			Keyword: keyword,
			Replace: rule.Replace,
			Scope:   rule.Scope,
		})
	}
	sort.SliceStable(compiled, func(i, j int) bool {
		if len(compiled[i].Keyword) != len(compiled[j].Keyword) {
			return len(compiled[i].Keyword) > len(compiled[j].Keyword)
		}
		return strings.ToLower(compiled[i].Keyword) < strings.ToLower(compiled[j].Keyword)
	})
	return compiled
}

// MaskModelID applies model-id boundary replacement for user-facing names.
func MaskModelID(name string) string {
	if !operation_setting.IsModelMaskEnabled() {
		return name
	}
	return applyModelIDRules(name, enabledModelMaskRules(operation_setting.ModelMaskScopeModelID), false)
}

// MaskModelKeywordsInText replaces model-id keywords inside free-form text
// (descriptions, tags). Uses the same rules as MaskModelID but substring-style
// so spaces/punctuation around a keyword still match.
func MaskModelKeywordsInText(text string) string {
	if !operation_setting.IsModelMaskEnabled() || text == "" {
		return text
	}
	return applySubstringRulesOnce(text, enabledModelMaskRules(operation_setting.ModelMaskScopeModelID))
}

// UnmaskModelID reverses model-id replacement for routing. Returns the real name
// and whether a masked name was resolved.
func UnmaskModelID(name string) (string, bool) {
	if !operation_setting.IsModelMaskEnabled() {
		return name, false
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return name, false
	}
	rules := enabledModelMaskRules(operation_setting.ModelMaskScopeModelID)
	// Exact full-id aliases first (custom ids like kkkkt-5-mini), then longer
	// substring replacements so partial suffixes stay stable.
	exact := make(map[string]string, len(rules))
	type pair struct {
		from string
		to   string
	}
	pairs := make([]pair, 0, len(rules))
	for _, rule := range rules {
		replace := strings.TrimSpace(rule.Replace)
		if replace == "" {
			continue
		}
		exact[strings.ToLower(replace)] = rule.Keyword
		pairs = append(pairs, pair{from: replace, to: rule.Keyword})
	}
	if real, ok := exact[strings.ToLower(name)]; ok {
		return real, true
	}
	sort.SliceStable(pairs, func(i, j int) bool {
		if len(pairs[i].from) != len(pairs[j].from) {
			return len(pairs[i].from) > len(pairs[j].from)
		}
		return strings.ToLower(pairs[i].from) < strings.ToLower(pairs[j].from)
	})
	for _, p := range pairs {
		next, changed := replaceModelIDBoundaryOnce(name, p.from, p.to)
		if changed {
			return next, true
		}
	}
	return name, false
}

// ResolveInboundModelID maps a client-facing masked model id back to the
// channel/ability name before routing. rejected means the client sent a real
// keyword that must look like an unknown model while masking is on.
func ResolveInboundModelID(name string) (resolved string, rejected bool) {
	name = strings.TrimSpace(name)
	if name == "" {
		return name, false
	}
	if IsMaskedKeywordModel(name) {
		return name, true
	}
	if realName, ok := UnmaskModelID(name); ok {
		return realName, false
	}
	return name, false
}

// IsMaskedKeywordModel reports whether the client used a real keyword that must
// be rejected while masking is enabled.
func IsMaskedKeywordModel(name string) bool {
	if !operation_setting.IsModelMaskEnabled() {
		return false
	}
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return false
	}
	for _, rule := range enabledModelMaskRules(operation_setting.ModelMaskScopeModelID) {
		if strings.EqualFold(trimmed, rule.Keyword) {
			return true
		}
		if modelIDContainsKeywordBoundary(trimmed, rule.Keyword) {
			return true
		}
	}
	return false
}

// MaskVendorText replaces vendor-facing substrings (owned_by, names, descriptions).
func MaskVendorText(text string) string {
	if !operation_setting.IsModelMaskEnabled() {
		return text
	}
	return applySubstringRulesOnce(text, enabledModelMaskRules(operation_setting.ModelMaskScopeVendorText))
}

// MaskIconKey clears or replaces icon keys.
func MaskIconKey(icon string) string {
	if !operation_setting.IsModelMaskEnabled() {
		return icon
	}
	return applySubstringRulesOnce(icon, enabledModelMaskRules(operation_setting.ModelMaskScopeIcon))
}

func applyModelIDRules(name string, rules []modelMaskCompiledRule, reverse bool) string {
	for _, rule := range rules {
		from, to := rule.Keyword, rule.Replace
		if reverse {
			from, to = rule.Replace, rule.Keyword
		}
		if strings.TrimSpace(from) == "" {
			continue
		}
		next, changed := replaceModelIDBoundaryOnce(name, from, to)
		if changed {
			return next
		}
	}
	return name
}

func replaceModelIDBoundaryOnce(name, from, to string) (string, bool) {
	if name == "" || from == "" {
		return name, false
	}
	lowerName := strings.ToLower(name)
	lowerFrom := strings.ToLower(from)
	if lowerName == lowerFrom {
		return to, true
	}
	fromLen := len(lowerFrom)
	idx := strings.Index(lowerName, lowerFrom)
	for idx >= 0 {
		end := idx + fromLen
		if modelIDBoundaryOK(name, idx, end) {
			return name[:idx] + to + name[end:], true
		}
		next := strings.Index(lowerName[idx+1:], lowerFrom)
		if next < 0 {
			break
		}
		idx = idx + 1 + next
	}
	return name, false
}

func modelIDContainsKeywordBoundary(name, keyword string) bool {
	_, ok := replaceModelIDBoundaryOnce(name, keyword, keyword)
	return ok
}

func modelIDBoundaryOK(name string, start, end int) bool {
	if start > 0 {
		prev := rune(name[start-1])
		if !isModelIDBoundaryRune(prev) {
			return false
		}
	}
	if end < len(name) {
		next := rune(name[end])
		if !isModelIDBoundaryRune(next) {
			return false
		}
	}
	return true
}

func isModelIDBoundaryRune(r rune) bool {
	return r == '-' || r == '/' || r == '_' || r == '.' || r == ' '
}

func applySubstringRulesOnce(text string, rules []modelMaskCompiledRule) string {
	if text == "" || len(rules) == 0 {
		return text
	}
	type span struct {
		start int
		end   int
		to    string
	}
	lower := strings.ToLower(text)
	chosen := make([]span, 0)
	occupied := make([]bool, len(text))
	for _, rule := range rules {
		from := strings.ToLower(rule.Keyword)
		if from == "" {
			continue
		}
		searchFrom := 0
		for {
			idx := strings.Index(lower[searchFrom:], from)
			if idx < 0 {
				break
			}
			start := searchFrom + idx
			end := start + len(rule.Keyword)
			if overlapsOccupied(occupied, start, end) {
				searchFrom = start + 1
				continue
			}
			// Short vendor tokens like "o1" are model-id only; vendor_text rules
			// already exclude them via scope. Keep letter-boundary safety for
			// very short keywords in vendor text.
			if len(from) <= 2 && !vendorSubstringBoundaryOK(text, start, end) {
				searchFrom = start + 1
				continue
			}
			for i := start; i < end && i < len(occupied); i++ {
				occupied[i] = true
			}
			chosen = append(chosen, span{start: start, end: end, to: rule.Replace})
			searchFrom = end
		}
	}
	if len(chosen) == 0 {
		return text
	}
	sort.Slice(chosen, func(i, j int) bool { return chosen[i].start < chosen[j].start })
	var b strings.Builder
	cursor := 0
	for _, s := range chosen {
		if s.start < cursor {
			continue
		}
		b.WriteString(text[cursor:s.start])
		b.WriteString(s.to)
		cursor = s.end
	}
	b.WriteString(text[cursor:])
	return b.String()
}

func overlapsOccupied(occupied []bool, start, end int) bool {
	for i := start; i < end && i < len(occupied); i++ {
		if occupied[i] {
			return true
		}
	}
	return false
}

func vendorSubstringBoundaryOK(text string, start, end int) bool {
	if start > 0 {
		prev := rune(text[start-1])
		if unicode.IsLetter(prev) || unicode.IsDigit(prev) {
			return false
		}
	}
	if end < len(text) {
		next := rune(text[end])
		if unicode.IsLetter(next) || unicode.IsDigit(next) {
			return false
		}
	}
	return true
}
