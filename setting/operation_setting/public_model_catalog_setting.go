package operation_setting

import (
	"fmt"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/setting/config"
)

const (
	PublicModelCatalogEnabledOptionKey   = "public_model_catalog.enabled"
	PublicModelCatalogVendorIDsOptionKey = "public_model_catalog.vendor_ids"
)

// PublicModelCatalogSetting 控制匿名 /api/pricing 可见的厂商白名单。
type PublicModelCatalogSetting struct {
	Enabled   bool  `json:"enabled"`
	VendorIDs []int `json:"vendor_ids"`
}

var publicModelCatalogSetting = PublicModelCatalogSetting{
	Enabled:   false,
	VendorIDs: []int{},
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

func GetPublicModelCatalogVendorIDSet() map[int]bool {
	ids := publicModelCatalogSetting.VendorIDs
	out := make(map[int]bool, len(ids))
	for _, id := range ids {
		if id > 0 {
			out[id] = true
		}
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
	case "vendor_ids":
		var ids []int
		if err := common.UnmarshalJsonStr(value, &ids); err != nil {
			return common.NewMessage("Invalid public model catalog vendor ids")
		}
		for _, id := range ids {
			if id <= 0 {
				return fmt.Errorf("public model catalog vendor id must be positive")
			}
		}
		return nil
	default:
		return common.NewMessage("Invalid public model catalog setting")
	}
}
