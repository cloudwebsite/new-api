package service

import "github.com/QuantumNous/new-api/setting/operation_setting"

// sampleModelMaskRules 仅用于测例；生产默认表已为空。
func sampleModelMaskRules() []operation_setting.ModelMaskRule {
	return []operation_setting.ModelMaskRule{
		{Keyword: "gpt-4o-mini", Replace: "m-02", Scope: operation_setting.ModelMaskScopeModelID, Enabled: true},
		{Keyword: "gpt-4.1-mini", Replace: "m-04", Scope: operation_setting.ModelMaskScopeModelID, Enabled: true},
		{Keyword: "gpt-4.1", Replace: "m-03", Scope: operation_setting.ModelMaskScopeModelID, Enabled: true},
		{Keyword: "gpt-4o", Replace: "m-01", Scope: operation_setting.ModelMaskScopeModelID, Enabled: true},
		{Keyword: "o3-mini", Replace: "m-07", Scope: operation_setting.ModelMaskScopeModelID, Enabled: true},
		{Keyword: "o1-mini", Replace: "m-05a", Scope: operation_setting.ModelMaskScopeModelID, Enabled: true},
		{Keyword: "o1-preview", Replace: "m-05b", Scope: operation_setting.ModelMaskScopeModelID, Enabled: true},
		{Keyword: "o1", Replace: "m-05", Scope: operation_setting.ModelMaskScopeModelID, Enabled: true},
		{Keyword: "o3", Replace: "m-06", Scope: operation_setting.ModelMaskScopeModelID, Enabled: true},
		{Keyword: "claude-3-5-sonnet", Replace: "m-08", Scope: operation_setting.ModelMaskScopeModelID, Enabled: true},
		{Keyword: "claude-3-5-haiku", Replace: "m-09", Scope: operation_setting.ModelMaskScopeModelID, Enabled: true},
		{Keyword: "claude-3-opus", Replace: "m-10", Scope: operation_setting.ModelMaskScopeModelID, Enabled: true},
		{Keyword: "gemini-2.5-flash", Replace: "m-11", Scope: operation_setting.ModelMaskScopeModelID, Enabled: true},
		{Keyword: "gemini-2.5-pro", Replace: "m-12", Scope: operation_setting.ModelMaskScopeModelID, Enabled: true},
		{Keyword: "grok-3", Replace: "m-13", Scope: operation_setting.ModelMaskScopeModelID, Enabled: true},
		{Keyword: "openai", Replace: "Studio", Scope: operation_setting.ModelMaskScopeVendorText, Enabled: true},
		{Keyword: "anthropic", Replace: "Studio", Scope: operation_setting.ModelMaskScopeVendorText, Enabled: true},
		{Keyword: "google", Replace: "Studio", Scope: operation_setting.ModelMaskScopeVendorText, Enabled: true},
		{Keyword: "xai", Replace: "Studio", Scope: operation_setting.ModelMaskScopeVendorText, Enabled: true},
		{Keyword: "azure", Replace: "Studio", Scope: operation_setting.ModelMaskScopeVendorText, Enabled: true},
		{Keyword: "mistral", Replace: "Studio", Scope: operation_setting.ModelMaskScopeVendorText, Enabled: true},
		{Keyword: "openai", Replace: "", Scope: operation_setting.ModelMaskScopeIcon, Enabled: true},
		{Keyword: "claude.color", Replace: "", Scope: operation_setting.ModelMaskScopeIcon, Enabled: true},
		{Keyword: "gemini.color", Replace: "", Scope: operation_setting.ModelMaskScopeIcon, Enabled: true},
		{Keyword: "xai", Replace: "", Scope: operation_setting.ModelMaskScopeIcon, Enabled: true},
	}
}
