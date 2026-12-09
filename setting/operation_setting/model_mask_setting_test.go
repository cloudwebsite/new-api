package operation_setting

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestValidateModelMaskRulesEmptyDefaultTable(t *testing.T) {
	require.Empty(t, DefaultModelMaskRules())
	require.NoError(t, ValidateModelMaskRules(DefaultModelMaskRules()))
}

func TestEffectiveModelMaskRulesIgnoresUnsaved(t *testing.T) {
	setting := GetModelMaskSetting()
	prevEnabled := setting.Enabled
	prevSaved := setting.RulesSaved
	prevRules := append([]ModelMaskRule(nil), setting.Rules...)
	t.Cleanup(func() {
		setting.Enabled = prevEnabled
		setting.RulesSaved = prevSaved
		setting.Rules = prevRules
	})

	setting.RulesSaved = false
	setting.Rules = []ModelMaskRule{
		{Keyword: "gpt-4o", Replace: "m-01", Scope: ModelMaskScopeModelID, Enabled: true},
	}
	assert.Empty(t, EffectiveModelMaskRules())

	setting.RulesSaved = true
	rules := EffectiveModelMaskRules()
	require.Len(t, rules, 1)
	assert.Equal(t, "gpt-4o", rules[0].Keyword)
}

func TestValidateModelMaskRulesRejectsDuplicateAndSelfReplace(t *testing.T) {
	err := ValidateModelMaskRules([]ModelMaskRule{
		{Keyword: "gpt-4o", Replace: "m-01", Scope: ModelMaskScopeModelID, Enabled: true},
		{Keyword: "GPT-4o", Replace: "m-99", Scope: ModelMaskScopeModelID, Enabled: true},
	})
	require.Error(t, err)

	err = ValidateModelMaskRules([]ModelMaskRule{
		{Keyword: "openai", Replace: "OpenAI", Scope: ModelMaskScopeVendorText, Enabled: true},
	})
	require.Error(t, err)
}

func TestNormalizeModelMaskRuleDirectionSwapsReversedModelID(t *testing.T) {
	rules := NormalizeModelMaskRuleDirection([]ModelMaskRule{
		{Keyword: "kkkkt-5-mini", Replace: "gpt-5-mini", Scope: ModelMaskScopeModelID, Enabled: true},
		{Keyword: "gpt-4o-mini", Replace: "m-02", Scope: ModelMaskScopeModelID, Enabled: true},
		{Keyword: "openai", Replace: "Studio", Scope: ModelMaskScopeVendorText, Enabled: true},
	})
	require.Len(t, rules, 3)
	assert.Equal(t, "gpt-5-mini", rules[0].Keyword)
	assert.Equal(t, "kkkkt-5-mini", rules[0].Replace)
	assert.Equal(t, "gpt-4o-mini", rules[1].Keyword)
	assert.Equal(t, "m-02", rules[1].Replace)
	assert.Equal(t, "openai", rules[2].Keyword)
}

func TestLooksLikeUpstreamModelID(t *testing.T) {
	assert.True(t, looksLikeUpstreamModelID("gpt-5-mini"))
	assert.True(t, looksLikeUpstreamModelID("o1-mini"))
	assert.True(t, looksLikeUpstreamModelID("claude-3-5-sonnet"))
	assert.False(t, looksLikeUpstreamModelID("kkkkt-5-mini"))
	assert.False(t, looksLikeUpstreamModelID("m-02"))
}
