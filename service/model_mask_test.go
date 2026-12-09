package service

import (
	"testing"

	"github.com/QuantumNous/new-api/model"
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
	withModelMaskEnabled(t, true, sampleModelMaskRules())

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
	withModelMaskEnabled(t, true, sampleModelMaskRules())

	real, ok := UnmaskModelID("m-01")
	require.True(t, ok)
	assert.Equal(t, "gpt-4o", real)

	real, ok = UnmaskModelID("m-02")
	require.True(t, ok)
	assert.Equal(t, "gpt-4o-mini", real)

	real, ok = UnmaskModelID("m-01-2024-08-06")
	require.True(t, ok)
	assert.Equal(t, "gpt-4o-2024-08-06", real)

	real, ok = UnmaskModelID("vendor/m-02")
	require.True(t, ok)
	assert.Equal(t, "vendor/gpt-4o-mini", real)

	_, ok = UnmaskModelID("qwen-max")
	assert.False(t, ok)

	resolved, rejected := ResolveInboundModelID("m-02")
	assert.False(t, rejected)
	assert.Equal(t, "gpt-4o-mini", resolved)

	_, rejected = ResolveInboundModelID("gpt-4o-mini")
	assert.True(t, rejected)
}

func TestIsMaskedKeywordModel(t *testing.T) {
	withModelMaskEnabled(t, true, sampleModelMaskRules())

	assert.True(t, IsMaskedKeywordModel("gpt-4o"))
	assert.True(t, IsMaskedKeywordModel("GPT-4o"))
	assert.True(t, IsMaskedKeywordModel("gpt-4o-2024-08-06"))
	assert.False(t, IsMaskedKeywordModel("m-01"))
	assert.False(t, IsMaskedKeywordModel("moonshot"))
}

func TestMaskVendorTextAndIcon(t *testing.T) {
	withModelMaskEnabled(t, true, sampleModelMaskRules())

	assert.Equal(t, "Studio", MaskVendorText("OpenAI"))
	assert.Equal(t, "Built by Studio", MaskVendorText("Built by OpenAI"))
	assert.Equal(t, "", MaskIconKey("OpenAI"))
	assert.Equal(t, "", MaskIconKey("Claude.Color"))
	assert.Equal(t, "custom", MaskIconKey("custom"))
}

func TestMaskDisabledPassthrough(t *testing.T) {
	withModelMaskEnabled(t, false, sampleModelMaskRules())

	assert.Equal(t, "gpt-4o", MaskModelID("gpt-4o"))
	assert.Equal(t, "OpenAI", MaskVendorText("OpenAI"))
	assert.False(t, IsMaskedKeywordModel("gpt-4o"))
	real, ok := UnmaskModelID("m-01")
	assert.False(t, ok)
	assert.Equal(t, "m-01", real)
}

func TestRewriteResponseModelJSON(t *testing.T) {
	withModelMaskEnabled(t, true, sampleModelMaskRules())

	out := RewriteResponseModelJSON([]byte(`{"id":"1","model":"gpt-4o-2024-08-06","choices":[]}`), "gpt-4o")
	assert.JSONEq(t, `{"id":"1","model":"m-01","choices":[]}`, string(out))

	out = RewriteResponseModelJSON([]byte(`{"id":"1","choices":[]}`), "gpt-4o")
	assert.JSONEq(t, `{"id":"1","choices":[],"model":"m-01"}`, string(out))
}

func TestApplyModelMaskToModelSquareOrder(t *testing.T) {
	withModelMaskEnabled(t, true, sampleModelMaskRules())

	order := ApplyModelMaskToModelSquareOrder(ModelSquareOrder{
		Recommended: []string{"gpt-4o", "qwen-max", "gpt-4o-mini"},
		Requests:    []string{"gpt-4o", "gpt-4o"},
		Tokens:      []string{},
	})
	assert.Equal(t, []string{"m-01", "qwen-max", "m-02"}, order.Recommended)
	assert.Equal(t, []string{"m-01"}, order.Requests)
	assert.Empty(t, order.Tokens)

	withModelMaskEnabled(t, false, sampleModelMaskRules())
	passthrough := ApplyModelMaskToModelSquareOrder(ModelSquareOrder{
		Recommended: []string{"gpt-4o"},
	})
	assert.Equal(t, []string{"gpt-4o"}, passthrough.Recommended)
}

func TestCustomAliasRoundTripAndSwappedRules(t *testing.T) {
	withModelMaskEnabled(t, true, []operation_setting.ModelMaskRule{
		{Keyword: "gpt-5-mini", Replace: "kkkkt-5-mini", Scope: operation_setting.ModelMaskScopeModelID, Enabled: true},
	})
	assert.Equal(t, "kkkkt-5-mini", MaskModelID("gpt-5-mini"))
	real, ok := UnmaskModelID("kkkkt-5-mini")
	require.True(t, ok)
	assert.Equal(t, "gpt-5-mini", real)
	resolved, rejected := ResolveInboundModelID("kkkkt-5-mini")
	assert.False(t, rejected)
	assert.Equal(t, "gpt-5-mini", resolved)

	// Reversed rows are normalized by EffectiveModelMaskRules.
	withModelMaskEnabled(t, true, []operation_setting.ModelMaskRule{
		{Keyword: "kkkkt-5-mini", Replace: "gpt-5-mini", Scope: operation_setting.ModelMaskScopeModelID, Enabled: true},
	})
	assert.Equal(t, "kkkkt-5-mini", MaskModelID("gpt-5-mini"))
	real, ok = UnmaskModelID("kkkkt-5-mini")
	require.True(t, ok)
	assert.Equal(t, "gpt-5-mini", real)
	pricing, _ := ApplyModelMaskToPricing(
		[]model.Pricing{{ModelName: "gpt-5-mini", VendorID: 1}},
		[]model.PricingVendor{{ID: 1, Name: "OpenAI"}},
	)
	require.Len(t, pricing, 1)
	assert.Equal(t, "kkkkt-5-mini", pricing[0].ModelName)
}

func TestApplyModelMaskToPricing(t *testing.T) {
	withModelMaskEnabled(t, true, sampleModelMaskRules())

	pricing, vendors := ApplyModelMaskToPricing(
		[]model.Pricing{
			{ModelName: "gpt-4o", Description: "OpenAI flagship", VendorID: 1, Icon: "OpenAI"},
			{ModelName: "qwen-max", VendorID: 2},
		},
		[]model.PricingVendor{
			{ID: 1, Name: "OpenAI", Icon: "OpenAI"},
			{ID: 2, Name: "Qwen"},
			{ID: -1012, Name: "OpenAI"},
		},
	)
	require.Len(t, pricing, 2)
	assert.Equal(t, "m-01", pricing[0].ModelName)
	assert.Equal(t, "Studio flagship", pricing[0].Description)
	assert.Equal(t, "", pricing[0].Icon)
	assert.Equal(t, "qwen-max", pricing[1].ModelName)

	pricingWithLeak, _ := ApplyModelMaskToPricing(
		[]model.Pricing{{ModelName: "gpt-4o-mini", Description: "OpenAI gpt-4o-mini chat", VendorID: 1}},
		[]model.PricingVendor{{ID: 1, Name: "OpenAI"}},
	)
	require.Len(t, pricingWithLeak, 1)
	assert.Equal(t, "m-02", pricingWithLeak[0].ModelName)
	assert.Equal(t, "Studio m-02 chat", pricingWithLeak[0].Description)
	assert.Equal(t, []string{"m-02", "qwen-max"}, ClientFacingModelNames([]string{"gpt-4o-mini", "qwen-max"}))
	require.Len(t, vendors, 2)
	assert.Equal(t, "Studio", vendors[0].Name)
	assert.Equal(t, "", vendors[0].Icon)
	assert.Equal(t, "Qwen", vendors[1].Name)
}

func TestApplyModelMaskToPricingKeepsVendorWhenNameCleared(t *testing.T) {
	withModelMaskEnabled(t, true, []operation_setting.ModelMaskRule{
		{Keyword: "openai", Replace: "", Scope: operation_setting.ModelMaskScopeVendorText, Enabled: true},
	})

	pricing, vendors := ApplyModelMaskToPricing(
		[]model.Pricing{{ModelName: "gpt-4o", VendorID: 1}},
		[]model.PricingVendor{{ID: 1, Name: "OpenAI", Description: "OpenAI vendor"}},
	)
	require.Len(t, pricing, 1)
	assert.Equal(t, 1, pricing[0].VendorID)
	require.Len(t, vendors, 1)
	assert.Equal(t, 1, vendors[0].ID)
	assert.Equal(t, "", vendors[0].Name)
}

func TestApplyModelMaskToPricingKeepsDisplayVendorAlias(t *testing.T) {
	withModelMaskEnabled(t, true, []operation_setting.ModelMaskRule{
		{Keyword: "OpenAI", Replace: "OI", Scope: operation_setting.ModelMaskScopeVendorText, Enabled: true},
		{Keyword: "openai", Replace: "", Scope: operation_setting.ModelMaskScopeIcon, Enabled: true},
	})

	pricing, vendors := ApplyModelMaskToPricing(
		[]model.Pricing{{ModelName: "gpt-4o", VendorID: -1012}},
		[]model.PricingVendor{{ID: -1012, Name: "OpenAI", Icon: "OpenAI"}},
	)
	require.Len(t, pricing, 1)
	assert.Equal(t, -1012, pricing[0].VendorID)
	require.Len(t, vendors, 1)
	assert.Equal(t, -1012, vendors[0].ID)
	assert.Equal(t, "OI", vendors[0].Name)
	assert.Equal(t, "", vendors[0].Icon)
}
