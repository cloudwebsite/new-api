package operation_setting

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestValidateModelMaskRulesDefaultTable(t *testing.T) {
	require.NoError(t, ValidateModelMaskRules(DefaultModelMaskRules()))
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
