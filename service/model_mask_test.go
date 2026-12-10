package service

import (
	"testing"

	"github.com/QuantumNous/new-api/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestExtraDisplayAliasUnmaskAndRealNameAllowed(t *testing.T) {
	model.RebuildExtraDisplayAliasCache([]model.ExtraDisplayContribution{{
		ChannelID: 1,
		VendorID:  2,
		RealNames: []string{"gpt-4o"},
		Aliases:   map[string]string{"gpt-4o": "db-4o"},
	}})
	t.Cleanup(func() { model.RebuildExtraDisplayAliasCache(nil) })

	real, ok := UnmaskModelID("db-4o")
	require.True(t, ok)
	assert.Equal(t, "gpt-4o", real)

	resolved, rejected := ResolveInboundModelID("db-4o")
	assert.False(t, rejected)
	assert.Equal(t, "gpt-4o", resolved)

	resolved, rejected = ResolveInboundModelID("gpt-4o")
	assert.False(t, rejected)
	assert.Equal(t, "gpt-4o", resolved)
	assert.False(t, IsMaskedKeywordModel("gpt-4o"))
}

func TestMaskPassthroughWithoutGlobalRules(t *testing.T) {
	assert.Equal(t, "gpt-4o", MaskModelID("gpt-4o"))
	assert.Equal(t, "OpenAI", MaskVendorText("OpenAI"))
	assert.Equal(t, "OpenAI", MaskIconKey("OpenAI"))
	assert.Equal(t, "gpt-4o", ClientFacingModelName("gpt-4o"))
}

func TestRewriteResponseModelJSONUsesClientFacingName(t *testing.T) {
	out := RewriteResponseModelJSON([]byte(`{"id":"1","model":"gpt-4o-2024-08-06","choices":[]}`), "db-4o")
	assert.JSONEq(t, `{"id":"1","model":"db-4o","choices":[]}`, string(out))

	out = RewriteResponseModelJSON([]byte(`{"id":"1","choices":[]}`), "gpt-4o")
	assert.JSONEq(t, `{"id":"1","choices":[],"model":"gpt-4o"}`, string(out))

	out = RewriteResponseModelJSON([]byte(`{"id":"1","model":"x"}`), "")
	assert.JSONEq(t, `{"id":"1","model":"x"}`, string(out))
}

func TestClientFacingModelNamesAppendsAliases(t *testing.T) {
	model.RebuildExtraDisplayAliasCache([]model.ExtraDisplayContribution{{
		ChannelID: 1,
		VendorID:  2,
		RealNames: []string{"gpt-4o"},
		Aliases:   map[string]string{"gpt-4o": "db-4o"},
	}})
	t.Cleanup(func() { model.RebuildExtraDisplayAliasCache(nil) })

	// 限制关：有别名的真实名不出现，只列别名。
	names := ClientFacingModelNames([]string{"gpt-4o", "gpt-4o-mini"})
	assert.Equal(t, []string{"db-4o", "gpt-4o-mini"}, names)

	// 限制开：只列真实名。
	stripped := ClientFacingModelNamesMode([]string{"gpt-4o", "gpt-4o-mini"}, true)
	assert.Equal(t, []string{"gpt-4o", "gpt-4o-mini"}, stripped)
}

func TestApplyModelMaskToPricingNoOp(t *testing.T) {
	pricing := []model.Pricing{{ModelName: "gpt-4o", VendorID: 1}}
	vendors := []model.PricingVendor{{ID: 1, Name: "OpenAI"}}
	gotPricing, gotVendors := ApplyModelMaskToPricing(pricing, vendors)
	assert.Equal(t, pricing, gotPricing)
	assert.Equal(t, vendors, gotVendors)
}
