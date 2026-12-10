package operation_setting

import (
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/setting/config"
)

const (
	PublicModelCatalogEnabledOptionKey    = "public_model_catalog.enabled"
	PublicModelCatalogGroupNamesOptionKey = "public_model_catalog.group_names"
)

// PublicModelCatalogSetting 控制公开目录渠道分组白名单。
// 仅在无业务 API 密钥，或带钥但渠道分组限制未开启时套用。
type PublicModelCatalogSetting struct {
	Enabled    bool     `json:"enabled"`
	GroupNames []string `json:"group_names"`
}

var publicModelCatalogSetting = PublicModelCatalogSetting{
	Enabled:    false,
	GroupNames: []string{},
}

func init() {
	config.GlobalConfig.Register("public_model_catalog", &publicModelCatalogSetting)
}

func GetPublicModelCatalogSetting() *PublicModelCatalogSetting {
	return &publicModelCatalogSetting
}

func IsPublicModelCatalogEnabled() bool {
	return publicModelCatalogSetting.Enabled
}

func GetPublicModelCatalogGroupNameSet() map[string]bool {
	names := publicModelCatalogSetting.GroupNames
	out := make(map[string]bool, len(names))
	for _, name := range names {
		name = strings.TrimSpace(name)
		if name == "" || name == "auto" {
			continue
		}
		out[name] = true
	}
	return out
}

func ValidatePublicModelCatalogOption(key, value string) error {
	setting, ok := strings.CutPrefix(key, "public_model_catalog.")
	if !ok {
		return nil
	}
	switch setting {
	case "enabled":
		if value != "true" && value != "false" {
			return common.NewMessage("Invalid public model catalog setting")
		}
		return nil
	case "group_names":
		var names []string
		if err := common.UnmarshalJsonStr(value, &names); err != nil {
			return common.NewMessage("Invalid public model catalog group names")
		}
		seen := make(map[string]struct{}, len(names))
		for _, name := range names {
			name = strings.TrimSpace(name)
			if name == "" || name == "auto" {
				return common.NewMessage("Invalid public model catalog group name")
			}
			if _, ok := seen[name]; ok {
				return common.NewMessage("Duplicate public model catalog group name")
			}
			seen[name] = struct{}{}
		}
		return nil
	default:
		return common.NewMessage("Invalid public model catalog setting")
	}
}
