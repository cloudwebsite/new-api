package service

import (
	"testing"

	"github.com/QuantumNous/new-api/setting/operation_setting"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func withModelMaskEnabled(t *testing.T, enabled bool, rules []operation_setting.ModelMaskRule) {
	t.Helper()
	setting := operation_setting.GetModelMaskSetting()
	prevEnabled := setting.Enabled
	prevSaved := setting.RulesSaved
	prevRules := append([]operation_setting.ModelMaskRule(nil), setting.Rules...)
	setting.Enabled = enabled
	setting.RulesSaved = true
	setting.Rules = rules
	t.Cleanup(func() {
		setting.Enabled = prevEnabled
		setting.RulesSaved = prevSaved
		setting.Rules = prevRules
	})
}

func TestMaskModelIDLongestFirstAndBoundary(t *testing.T) {
	withModelMaskEnabled(t, true, operation_setting.DefaultModelMaskRules())

	assert.Equal(t, "m-02", MaskModelID("gpt-4o-mini"))
	assert.Equal(t, "m-01", MaskModelID("gpt-4o"))
	assert.Equal(t, "m-01-2024-08-06", MaskModelID("gpt-4o-2024-08-06"))
	assert.Equal(t, "vendor/m-01", MaskModelID("vendor/gpt-4o"))
	assert.Equal(t, "moonshot", MaskModelID("moonshot"))
	assert.Equal(t, "qwen-max", MaskModelID("qwen-max"))
	assert.Equal(t, "m-05", MaskModelID("o1"))
	assert.Equal(t, "m-05a", MaskModelID("o1-mini"))
}

func TestUnmaskModelIDRoundTrip(t *testing.T) {
	withModelMaskEnabled(t, true, operation_setting.DefaultModelMaskRules())

	real, ok := UnmaskModelID("m-01")
	require.True(t, ok)
	assert.Equal(t, "gpt-4o", real)

	real, ok = UnmaskModelID("m-01-2024-08-06")
	require.True(t, ok)
	assert.Equal(t, "gpt-4o-2024-08-06", real)

	real, ok = UnmaskModelID("vendor/m-02")
	require.True(t, ok)
	assert.Equal(t, "vendor/gpt-4o-mini", real)

	_, ok = UnmaskModelID("qwen-max")
	assert.False(t, ok)
}

func TestIsMaskedKeywordModel(t *testing.T) {
	withModelMaskEnabled(t, true, operation_setting.DefaultModelMaskRules())

	assert.True(t, IsMaskedKeywordModel("gpt-4o"))
	assert.True(t, IsMaskedKeywordModel("GPT-4o"))
	assert.True(t, IsMaskedKeywordModel("gpt-4o-2024-08-06"))
	assert.False(t, IsMaskedKeywordModel("m-01"))
	assert.False(t, IsMaskedKeywordModel("moonshot"))
}

func TestMaskVendorTextAndIcon(t *testing.T) {
	withModelMaskEnabled(t, true, operation_setting.DefaultModelMaskRules())

	assert.Equal(t, "Studio", MaskVendorText("OpenAI"))
	assert.Equal(t, "Built by Studio", MaskVendorText("Built by OpenAI"))
	assert.Equal(t, "", MaskIconKey("OpenAI"))
	assert.Equal(t, "", MaskIconKey("Claude.Color"))
	assert.Equal(t, "custom", MaskIconKey("custom"))
}

func TestMaskDisabledPassthrough(t *testing.T) {
	withModelMaskEnabled(t, false, operation_setting.DefaultModelMaskRules())

	assert.Equal(t, "gpt-4o", MaskModelID("gpt-4o"))
	assert.Equal(t, "OpenAI", MaskVendorText("OpenAI"))
	assert.False(t, IsMaskedKeywordModel("gpt-4o"))
	real, ok := UnmaskModelID("m-01")
	assert.False(t, ok)
	assert.Equal(t, "m-01", real)
}

func TestRewriteResponseModelJSON(t *testing.T) {
	withModelMaskEnabled(t, true, operation_setting.DefaultModelMaskRules())

	out := RewriteResponseModelJSON([]byte(`{"id":"1","model":"gpt-4o-2024-08-06","choices":[]}`), "gpt-4o")
	assert.JSONEq(t, `{"id":"1","model":"m-01","choices":[]}`, string(out))

	out = RewriteResponseModelJSON([]byte(`{"id":"1","choices":[]}`), "gpt-4o")
	assert.JSONEq(t, `{"id":"1","choices":[],"model":"m-01"}`, string(out))
}
