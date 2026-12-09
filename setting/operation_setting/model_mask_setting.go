package operation_setting

import (
	"fmt"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/setting/config"
)

const (
	ModelMaskEnabledOptionKey = "model_mask_setting.enabled"
	ModelMaskRulesOptionKey   = "model_mask_setting.rules"
	ModelMaskRulesSavedKey    = "model_mask_setting.rules_saved"

	ModelMaskScopeModelID    = "model_id"
	ModelMaskScopeVendorText = "vendor_text"
	ModelMaskScopeIcon       = "icon"
)

// ModelMaskRule is one keyword replacement row.
type ModelMaskRule struct {
	Keyword string `json:"keyword"`
	Replace string `json:"replace"`
	Scope   string `json:"scope"`
	Enabled bool   `json:"enabled"`
}

// ModelMaskSetting controls keyword masking so user-facing names can differ
// from real model/vendor identifiers (differentiated billing / harder price matching).
type ModelMaskSetting struct {
	Enabled    bool            `json:"enabled"`
	RulesSaved bool            `json:"rules_saved"`
	Rules      []ModelMaskRule `json:"rules"`
}

var modelMaskSetting = ModelMaskSetting{
	Enabled:    false,
	RulesSaved: false,
	Rules:      DefaultModelMaskRules(),
}

func init() {
	config.GlobalConfig.Register("model_mask_setting", &modelMaskSetting)
}

func DefaultModelMaskRules() []ModelMaskRule {
	return []ModelMaskRule{
		{Keyword: "gpt-4o-mini", Replace: "m-02", Scope: ModelMaskScopeModelID, Enabled: true},
		{Keyword: "gpt-4.1-mini", Replace: "m-04", Scope: ModelMaskScopeModelID, Enabled: true},
		{Keyword: "gpt-4.1", Replace: "m-03", Scope: ModelMaskScopeModelID, Enabled: true},
		{Keyword: "gpt-4o", Replace: "m-01", Scope: ModelMaskScopeModelID, Enabled: true},
		{Keyword: "o3-mini", Replace: "m-07", Scope: ModelMaskScopeModelID, Enabled: true},
		{Keyword: "o1-mini", Replace: "m-05a", Scope: ModelMaskScopeModelID, Enabled: true},
		{Keyword: "o1-preview", Replace: "m-05b", Scope: ModelMaskScopeModelID, Enabled: true},
		{Keyword: "o1", Replace: "m-05", Scope: ModelMaskScopeModelID, Enabled: true},
		{Keyword: "o3", Replace: "m-06", Scope: ModelMaskScopeModelID, Enabled: true},
		{Keyword: "claude-3-5-sonnet", Replace: "m-08", Scope: ModelMaskScopeModelID, Enabled: true},
		{Keyword: "claude-3-5-haiku", Replace: "m-09", Scope: ModelMaskScopeModelID, Enabled: true},
		{Keyword: "claude-3-opus", Replace: "m-10", Scope: ModelMaskScopeModelID, Enabled: true},
		{Keyword: "gemini-2.5-flash", Replace: "m-11", Scope: ModelMaskScopeModelID, Enabled: true},
		{Keyword: "gemini-2.5-pro", Replace: "m-12", Scope: ModelMaskScopeModelID, Enabled: true},
		{Keyword: "grok-3", Replace: "m-13", Scope: ModelMaskScopeModelID, Enabled: true},
		{Keyword: "openai", Replace: "Studio", Scope: ModelMaskScopeVendorText, Enabled: true},
		{Keyword: "anthropic", Replace: "Studio", Scope: ModelMaskScopeVendorText, Enabled: true},
		{Keyword: "google", Replace: "Studio", Scope: ModelMaskScopeVendorText, Enabled: true},
		{Keyword: "xai", Replace: "Studio", Scope: ModelMaskScopeVendorText, Enabled: true},
		{Keyword: "azure", Replace: "Studio", Scope: ModelMaskScopeVendorText, Enabled: true},
		{Keyword: "mistral", Replace: "Studio", Scope: ModelMaskScopeVendorText, Enabled: true},
		{Keyword: "openai", Replace: "", Scope: ModelMaskScopeIcon, Enabled: true},
		{Keyword: "claude.color", Replace: "", Scope: ModelMaskScopeIcon, Enabled: true},
		{Keyword: "gemini.color", Replace: "", Scope: ModelMaskScopeIcon, Enabled: true},
		{Keyword: "xai", Replace: "", Scope: ModelMaskScopeIcon, Enabled: true},
	}
}

func GetModelMaskSetting() *ModelMaskSetting {
	return &modelMaskSetting
}

// EffectiveModelMaskRules returns saved rules, or code defaults when never saved.
func EffectiveModelMaskRules() []ModelMaskRule {
	s := GetModelMaskSetting()
	if s.RulesSaved && len(s.Rules) > 0 {
		return cloneModelMaskRules(s.Rules)
	}
	return DefaultModelMaskRules()
}

func cloneModelMaskRules(rules []ModelMaskRule) []ModelMaskRule {
	out := make([]ModelMaskRule, len(rules))
	copy(out, rules)
	return out
}

func IsModelMaskEnabled() bool {
	return GetModelMaskSetting().Enabled
}

func ValidateModelMaskRulesJSON(value string) error {
	var rules []ModelMaskRule
	if err := common.UnmarshalJsonStr(value, &rules); err != nil {
		return fmt.Errorf("invalid model mask rules json")
	}
	return ValidateModelMaskRules(rules)
}

// ValidateModelMaskOption validates nested model_mask_setting.* option updates.
func ValidateModelMaskOption(key, value string) error {
	setting, ok := strings.CutPrefix(key, "model_mask_setting.")
	if !ok {
		return nil
	}
	switch setting {
	case "enabled", "rules_saved":
		if value != "true" && value != "false" {
			return common.NewMessage("Invalid model mask setting")
		}
		return nil
	case "rules":
		if err := ValidateModelMaskRulesJSON(value); err != nil {
			return common.NewMessage(err.Error())
		}
		return nil
	default:
		return common.NewMessage("Invalid model mask setting")
	}
}

func ValidateModelMaskRules(rules []ModelMaskRule) error {
	seen := make(map[string]struct{}, len(rules))
	for i, rule := range rules {
		keyword := strings.TrimSpace(rule.Keyword)
		replace := rule.Replace
		scope := strings.TrimSpace(rule.Scope)
		if keyword == "" {
			return fmt.Errorf("rule %d: keyword is required", i+1)
		}
		switch scope {
		case ModelMaskScopeModelID, ModelMaskScopeVendorText, ModelMaskScopeIcon:
		default:
			return fmt.Errorf("rule %d: invalid scope", i+1)
		}
		key := strings.ToLower(keyword) + "|" + scope
		if _, ok := seen[key]; ok {
			return fmt.Errorf("duplicate keyword %q for scope %s", keyword, scope)
		}
		seen[key] = struct{}{}
		if strings.EqualFold(keyword, strings.TrimSpace(replace)) {
			return fmt.Errorf("rule %d: replace must differ from keyword", i+1)
		}
	}
	for i, rule := range rules {
		if !rule.Enabled {
			continue
		}
		replaceLower := strings.ToLower(rule.Replace)
		for _, other := range rules {
			if !other.Enabled {
				continue
			}
			kw := strings.TrimSpace(other.Keyword)
			if kw == "" {
				continue
			}
			// model_id keywords use identifier boundaries so short tokens like
			// "o1" inside "m-01" are allowed; vendor/icon stay substring-based.
			switch other.Scope {
			case ModelMaskScopeModelID:
				if modelMaskReplaceContainsModelIDKeyword(rule.Replace, kw) {
					return fmt.Errorf("rule %d: replace must not contain enabled keyword %q", i+1, kw)
				}
			default:
				if strings.Contains(replaceLower, strings.ToLower(kw)) {
					return fmt.Errorf("rule %d: replace must not contain enabled keyword %q", i+1, kw)
				}
			}
		}
	}
	return nil
}

func modelMaskReplaceContainsModelIDKeyword(replace, keyword string) bool {
	if replace == "" || keyword == "" {
		return false
	}
	if strings.EqualFold(strings.TrimSpace(replace), strings.TrimSpace(keyword)) {
		return true
	}
	lowerReplace := strings.ToLower(replace)
	lowerKeyword := strings.ToLower(keyword)
	idx := strings.Index(lowerReplace, lowerKeyword)
	for idx >= 0 {
		end := idx + len(keyword)
		beforeOK := idx == 0 || isModelMaskIDBoundary(rune(replace[idx-1]))
		afterOK := end >= len(replace) || isModelMaskIDBoundary(rune(replace[end]))
		if beforeOK && afterOK {
			return true
		}
		next := strings.Index(lowerReplace[idx+1:], lowerKeyword)
		if next < 0 {
			return false
		}
		idx = idx + 1 + next
	}
	return false
}

func isModelMaskIDBoundary(r rune) bool {
	return r == '-' || r == '/' || r == '_' || r == '.' || r == ' '
}
