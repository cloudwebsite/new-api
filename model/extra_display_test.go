package model

import (
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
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

func TestNormalizeExtraDisplaySettingsKeepsBuiltinNegativeVendor(t *testing.T) {
	settings := dto.ChannelOtherSettings{
		ExtraDisplayVendorID:   -1016,
		ExtraDisplayModelNames: []string{"gpt-4o"},
	}
	NormalizeExtraDisplaySettings(&settings, []string{"gpt-4o"})
	assert.Equal(t, -1016, settings.ExtraDisplayVendorID)
	assert.Equal(t, []string{"gpt-4o"}, settings.ExtraDisplayModelNames)
}

func TestAppendExtraDisplayPricingCardsResolvesBuiltinVendor(t *testing.T) {
	primary := []Pricing{
		{ModelName: "gpt-4o", VendorID: -1012, ModelRatio: 1.5, EnableGroup: []string{"default"}},
	}
	vendors := []PricingVendor{{ID: -1012, Name: "OpenAI"}}
	vendorMap := map[int]*Vendor{
		-1012: {Id: -1012, Name: "OpenAI", Status: 1},
	}
	contributions := []ExtraDisplayContribution{{
		ChannelID: 10,
		VendorID:  -1016,
		RealNames: []string{"gpt-4o"},
	}}

	gotPricing, gotVendors := AppendExtraDisplayPricingCards(primary, vendors, contributions, vendorMap)
	require.Len(t, gotPricing, 2)
	assert.Equal(t, "gpt-4o", gotPricing[1].ModelName)
	assert.Equal(t, -1016, gotPricing[1].VendorID)

	names := make([]string, 0, len(gotVendors))
	for _, v := range gotVendors {
		names = append(names, v.Name)
	}
	assert.Contains(t, names, "字节跳动")
	t.Cleanup(func() { RebuildExtraDisplayAliasCache(nil) })
}

func TestBuiltinDisplayVendorByID(t *testing.T) {
	v, ok := BuiltinDisplayVendorByID(-1016)
	require.True(t, ok)
	assert.Equal(t, "字节跳动", v.Name)
	_, ok = BuiltinDisplayVendorByID(-9999)
	assert.False(t, ok)
	_, ok = BuiltinDisplayVendorByID(1)
	assert.False(t, ok)
}

func TestFilterExtraDisplayContributionsByGroups(t *testing.T) {
	contributions := []ExtraDisplayContribution{
		{ChannelID: 1, VendorID: -1016, Groups: []string{"vip"}, RealNames: []string{"gpt-4o"}},
		{ChannelID: 2, VendorID: 3, Groups: []string{"default"}, RealNames: []string{"gpt-4o-mini"}},
	}
	scoped := FilterExtraDisplayContributionsByGroups(contributions, map[string]bool{"vip": true})
	require.Len(t, scoped, 1)
	assert.Equal(t, 1, scoped[0].ChannelID)
	assert.Nil(t, FilterExtraDisplayContributionsByGroups(contributions, nil))
}

func TestHidePrimaryPricingCardsForExtraDisplay(t *testing.T) {
	RebuildExtraDisplayAliasCache([]ExtraDisplayContribution{{
		VendorID:  -1016,
		RealNames: []string{"gpt-4o"},
		Aliases:   map[string]string{"gpt-4o": "db-4o"},
	}})
	t.Cleanup(func() { RebuildExtraDisplayAliasCache(nil) })

	pricing := []Pricing{
		{ModelName: "gpt-4o", VendorID: -1012},
		{ModelName: "db-4o", VendorID: -1016},
		{ModelName: "gpt-4o-mini", VendorID: -1012},
	}
	contributions := []ExtraDisplayContribution{{
		VendorID:  -1016,
		Groups:    []string{"vip"},
		RealNames: []string{"gpt-4o"},
		Aliases:   map[string]string{"gpt-4o": "db-4o"},
	}}
	got := HidePrimaryPricingCardsForExtraDisplay(pricing, contributions)
	require.Len(t, got, 2)
	assert.Equal(t, "db-4o", got[0].ModelName)
	assert.Equal(t, -1016, got[0].VendorID)
	assert.Equal(t, "gpt-4o-mini", got[1].ModelName)
}

func TestStripExtraDisplayPricingCards(t *testing.T) {
	RebuildExtraDisplayAliasCache([]ExtraDisplayContribution{{
		VendorID:  -1016,
		RealNames: []string{"gpt-4o"},
		Aliases:   map[string]string{"gpt-4o": "db-4o"},
	}})
	t.Cleanup(func() { RebuildExtraDisplayAliasCache(nil) })

	pricing := []Pricing{
		{ModelName: "gpt-4o", VendorID: -1012},
		{ModelName: "db-4o", VendorID: -1016},
		{ModelName: "gpt-4o-mini", VendorID: -1012},
	}
	contributions := []ExtraDisplayContribution{{
		VendorID:  -1016,
		RealNames: []string{"gpt-4o"},
		Aliases:   map[string]string{"gpt-4o": "db-4o"},
	}}
	got := StripExtraDisplayPricingCards(pricing, contributions)
	require.Len(t, got, 2)
	assert.Equal(t, "gpt-4o", got[0].ModelName)
	assert.Equal(t, -1012, got[0].VendorID)
	assert.Equal(t, "gpt-4o-mini", got[1].ModelName)
}

func TestInitChannelCacheRefreshesExtraDisplayAliasWithoutGetPricing(t *testing.T) {
	resetPricingEndpointTestTables(t)

	RebuildExtraDisplayAliasCache([]ExtraDisplayContribution{{
		Aliases: map[string]string{"gpt-4o": "stale-alias"},
	}})
	t.Cleanup(func() { RebuildExtraDisplayAliasCache(nil) })

	real, ok := ResolveExtraDisplayAlias("stale-alias")
	require.True(t, ok)
	assert.Equal(t, "gpt-4o", real)

	channel := &Channel{
		Id:     501,
		Type:   constant.ChannelTypeOpenAI,
		Key:    "key-501",
		Status: common.ChannelStatusEnabled,
		Name:   "extra-display-alias-refresh",
		Group:  "default",
		Models: "gpt-4o",
	}
	channel.SetOtherSettings(dto.ChannelOtherSettings{
		ExtraDisplayVendorID:   -1016,
		ExtraDisplayModelNames: []string{"gpt-4o"},
		ExtraDisplayAliases:    map[string]string{"gpt-4o": "xxx-5.5"},
	})
	require.NoError(t, DB.Create(channel).Error)
	insertPricingEndpointAbility(t, 501, "gpt-4o")

	InitChannelCache()

	_, ok = ResolveExtraDisplayAlias("stale-alias")
	assert.False(t, ok, "stale alias must be dropped without waiting for GetPricing")
	real, ok = ResolveExtraDisplayAlias("xxx-5.5")
	require.True(t, ok, "new alias must resolve after InitChannelCache")
	assert.Equal(t, "gpt-4o", real)
}
