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
	Rules:      nil,
}

func init() {
	config.GlobalConfig.Register("model_mask_setting", &modelMaskSetting)
}

// DefaultModelMaskRules 返回空表：不再内置示例规则，需管理员自行配置。
func DefaultModelMaskRules() []ModelMaskRule {
	return []ModelMaskRule{}
}

func GetModelMaskSetting() *ModelMaskSetting {
	return &modelMaskSetting
}

// EffectiveModelMaskRules 返回已保存规则；未保存或空表则不替换。
// model_id 行若 Keyword/Replace 填反（别名在 Keyword、真名在 Replace）会自动纠正，
// 保证出站伪装与入站还原一致。
func EffectiveModelMaskRules() []ModelMaskRule {
	s := GetModelMaskSetting()
	if !s.RulesSaved || len(s.Rules) == 0 {
		return NormalizeModelMaskRuleDirection(nil)
	}
	return NormalizeModelMaskRuleDirection(cloneModelMaskRules(s.Rules))
}

func cloneModelMaskRules(rules []ModelMaskRule) []ModelMaskRule {
	out := make([]ModelMaskRule, len(rules))
	copy(out, rules)
	return out
}

func IsModelMaskEnabled() bool {
	return GetModelMaskSetting().Enabled
}

// looksLikeUpstreamModelID reports whether s resembles a channel/ability model
// id rather than a short client-facing alias (m-01, kkkkt-5-mini, …).
func looksLikeUpstreamModelID(s string) bool {
	lower := strings.ToLower(strings.TrimSpace(s))
	if lower == "" {
		return false
	}
	for _, prefix := range []string{
		"gpt-", "chatgpt-", "claude-", "gemini-", "grok-", "deepseek-",
		"qwen-", "mistral-", "mixtral-", "command-", "llama-", "doubao-",
		"ernie-", "spark-", "yi-", "glm-", "hunyuan-", "minimax-",
		"baichuan-", "skylark-",
	} {
		if strings.HasPrefix(lower, prefix) {
			return true
		}
	}
	for _, family := range []string{"o1", "o3", "o4", "moonshot", "abab", "sensechat"} {
		if lower == family || strings.HasPrefix(lower, family+"-") || strings.HasPrefix(lower, family+".") {
			return true
		}
	}
	return false
}

// NormalizeModelMaskRuleDirection fixes model_id rows where Keyword/Replace were
// entered backwards (client alias in Keyword, real model id in Replace). That
// misconfiguration leaves /api/pricing unmasked and /v1/chat/completions unable
// to resolve the alias.
func NormalizeModelMaskRuleDirection(rules []ModelMaskRule) []ModelMaskRule {
	out := cloneModelMaskRules(rules)
	for i := range out {
		rule := &out[i]
		if rule.Scope != ModelMaskScopeModelID {
			continue
		}
		keyword := strings.TrimSpace(rule.Keyword)
		replace := strings.TrimSpace(rule.Replace)
		if keyword == "" || replace == "" {
			continue
		}
		if looksLikeUpstreamModelID(replace) && !looksLikeUpstreamModelID(keyword) {
			rule.Keyword, rule.Replace = replace, keyword
		}
	}
	return out
}

func ValidateModelMaskRulesJSON(value string) error {
	var rules []ModelMaskRule
	if err := common.UnmarshalJsonStr(value, &rules); err != nil {
		return fmt.Errorf("invalid model mask rules json")
	}
	return ValidateModelMaskRules(NormalizeModelMaskRuleDirection(rules))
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
