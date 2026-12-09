package operation_setting

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestValidatePublicModelCatalogOption(t *testing.T) {
	require.NoError(t, ValidatePublicModelCatalogOption("public_model_catalog.enabled", "true"))
	require.NoError(t, ValidatePublicModelCatalogOption("public_model_catalog.enabled", "false"))
	assert.Error(t, ValidatePublicModelCatalogOption("public_model_catalog.enabled", "yes"))

	require.NoError(t, ValidatePublicModelCatalogOption("public_model_catalog.vendor_ids", "[]"))
	require.NoError(t, ValidatePublicModelCatalogOption("public_model_catalog.vendor_ids", "[1,2]"))
	require.NoError(t, ValidatePublicModelCatalogOption("public_model_catalog.vendor_ids", "[-1012,1]"))
	assert.Error(t, ValidatePublicModelCatalogOption("public_model_catalog.vendor_ids", "[0]"))
	assert.Error(t, ValidatePublicModelCatalogOption("public_model_catalog.vendor_ids", "not-json"))
	assert.Error(t, ValidatePublicModelCatalogOption("public_model_catalog.unknown", "x"))
}

func TestPublicModelCatalogVendorIDSet(t *testing.T) {
	prev := *GetPublicModelCatalogSetting()
	t.Cleanup(func() {
		*GetPublicModelCatalogSetting() = prev
	})

	setting := GetPublicModelCatalogSetting()
	setting.Enabled = true
	setting.VendorIDs = []int{1, 0, 2, 2, -1012}
	assert.True(t, IsPublicModelCatalogEnabled())
	assert.Equal(t, map[int]bool{1: true, 2: true, -1012: true}, GetPublicModelCatalogVendorIDSet())

	setting.Enabled = false
	setting.VendorIDs = nil
	assert.False(t, IsPublicModelCatalogEnabled())
	assert.Empty(t, GetPublicModelCatalogVendorIDSet())
}
