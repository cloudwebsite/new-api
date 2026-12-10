package model

import (
	"testing"

	"github.com/QuantumNous/new-api/relaykit/dto"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAppendExtraDisplayPricingCardsClonesWithAlias(t *testing.T) {
	primary := []Pricing{
		{ModelName: "gpt-4o", VendorID: 1, ModelRatio: 1.5, EnableGroup: []string{"default"}},
		{ModelName: "gpt-4o-mini", VendorID: 1, ModelRatio: 0.5, EnableGroup: []string{"default"}},
	}
	vendors := []PricingVendor{{ID: 1, Name: "OpenAI"}}
	vendorMap := map[int]*Vendor{
		1: {Id: 1, Name: "OpenAI"},
		2: {Id: 2, Name: "Doubao"},
	}
	contributions := []ExtraDisplayContribution{{
		ChannelID: 10,
		VendorID:  2,
		RealNames: []string{"gpt-4o"},
		Aliases:   map[string]string{"gpt-4o": "db-4o"},
	}}

	gotPricing, gotVendors := AppendExtraDisplayPricingCards(primary, vendors, contributions, vendorMap)
	require.Len(t, gotPricing, 3)
	assert.Equal(t, "gpt-4o", gotPricing[0].ModelName)
	assert.Equal(t, 1, gotPricing[0].VendorID)
	assert.Equal(t, "db-4o", gotPricing[2].ModelName)
	assert.Equal(t, 2, gotPricing[2].VendorID)
	assert.Equal(t, 1.5, gotPricing[2].ModelRatio)

	names := make([]string, 0, len(gotVendors))
	for _, v := range gotVendors {
		names = append(names, v.Name)
	}
	assert.Contains(t, names, "Doubao")

	real, ok := ResolveExtraDisplayAlias("db-4o")
	require.True(t, ok)
	assert.Equal(t, "gpt-4o", real)
	t.Cleanup(func() { RebuildExtraDisplayAliasCache(nil) })
}

func TestNormalizeExtraDisplaySettingsDropsMissingModels(t *testing.T) {
	settings := dto.ChannelOtherSettings{
		ExtraDisplayVendorID:   2,
		ExtraDisplayModelNames: []string{"gpt-4o", "missing", "gpt-4o-mini"},
		ExtraDisplayAliases: map[string]string{
			"gpt-4o":      "db-4o",
			"missing":     "x",
			"gpt-4o-mini": "gpt-4o-mini",
		},
	}
	NormalizeExtraDisplaySettings(&settings, []string{"gpt-4o", "gpt-4o-mini"})
	assert.Equal(t, []string{"gpt-4o", "gpt-4o-mini"}, settings.ExtraDisplayModelNames)
	assert.Equal(t, map[string]string{"gpt-4o": "db-4o"}, settings.ExtraDisplayAliases)
	assert.Equal(t, 2, settings.ExtraDisplayVendorID)
}
