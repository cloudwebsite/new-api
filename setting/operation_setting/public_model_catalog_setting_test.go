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

	require.NoError(t, ValidatePublicModelCatalogOption("public_model_catalog.group_names", "[]"))
	require.NoError(t, ValidatePublicModelCatalogOption("public_model_catalog.group_names", `["default","vip"]`))
	assert.Error(t, ValidatePublicModelCatalogOption("public_model_catalog.group_names", `[""]`))
	assert.Error(t, ValidatePublicModelCatalogOption("public_model_catalog.group_names", `["auto"]`))
	assert.Error(t, ValidatePublicModelCatalogOption("public_model_catalog.group_names", `["default","default"]`))
	assert.Error(t, ValidatePublicModelCatalogOption("public_model_catalog.group_names", "not-json"))
	assert.Error(t, ValidatePublicModelCatalogOption("public_model_catalog.vendor_ids", "[1]"))
	assert.Error(t, ValidatePublicModelCatalogOption("public_model_catalog.unknown", "x"))
}

func TestPublicModelCatalogGroupNameSet(t *testing.T) {
	prev := *GetPublicModelCatalogSetting()
	t.Cleanup(func() {
		*GetPublicModelCatalogSetting() = prev
	})

	setting := GetPublicModelCatalogSetting()
	setting.Enabled = true
	setting.GroupNames = []string{"default", " vip ", "auto", ""}
	assert.True(t, IsPublicModelCatalogEnabled())
	assert.Equal(t, map[string]bool{"default": true, "vip": true}, GetPublicModelCatalogGroupNameSet())

	setting.Enabled = false
	setting.GroupNames = nil
	assert.False(t, IsPublicModelCatalogEnabled())
	assert.Empty(t, GetPublicModelCatalogGroupNameSet())
}
