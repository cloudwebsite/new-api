package controller

import (
	"net/http"
	"strconv"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/service"
	"github.com/QuantumNous/new-api/setting/operation_setting"
	"github.com/QuantumNous/new-api/setting/ratio_setting"

	"github.com/gin-gonic/gin"
)

func filterPricingByUsableGroups(pricing []model.Pricing, usableGroup map[string]string) []model.Pricing {
	if len(pricing) == 0 {
		return pricing
	}
	if len(usableGroup) == 0 {
		return []model.Pricing{}
	}

	filtered := make([]model.Pricing, 0, len(pricing))
	for _, item := range pricing {
		// The pricing cache is shared by all viewers.
		groups := make([]string, 0, len(item.EnableGroup))
		for _, group := range item.EnableGroup {
			if _, ok := usableGroup[group]; ok || group == "all" {
				groups = append(groups, group)
			}
		}
		if len(groups) > 0 {
			item.EnableGroup = groups
			filtered = append(filtered, item)
		}
	}
	return filtered
}

// filterPricingByPublicGroups 公开目录白名单：enable_groups 与名单有交或含 "all" 则保留。
func filterPricingByPublicGroups(pricing []model.Pricing, allowed map[string]bool) []model.Pricing {
	if len(pricing) == 0 {
		return pricing
	}
	if len(allowed) == 0 {
		return []model.Pricing{}
	}
	filtered := make([]model.Pricing, 0, len(pricing))
	for _, item := range pricing {
		keep := false
		for _, group := range item.EnableGroup {
			if group == "all" || allowed[group] {
				keep = true
				break
			}
		}
		if keep {
			filtered = append(filtered, item)
		}
	}
	return filtered
}

// intersectUsableGroupsByWhitelist 按渠道分组白名单再收窄 usable_group（空名单 → 空表）。
func intersectUsableGroupsByWhitelist(usable map[string]string, allowed map[string]bool) map[string]string {
	if len(usable) == 0 {
		return map[string]string{}
	}
	if len(allowed) == 0 {
		return map[string]string{}
	}
	out := make(map[string]string, len(allowed))
	for group, desc := range usable {
		if allowed[group] {
			out[group] = desc
		}
	}
	return out
}

// canUsePublicModelCatalog：无业务钥，或带钥但渠道分组限制未开。
func canUsePublicModelCatalog(tokenID int, groupLimitOn bool) bool {
	return tokenID == 0 || !groupLimitOn
}

// intersectOwnerGroupsWithPublicCatalog 限制关路径：公开目录开时按 group_names 收窄。
func intersectOwnerGroupsWithPublicCatalog(ownerGroups []string) []string {
	if !operation_setting.IsPublicModelCatalogEnabled() {
		return ownerGroups
	}
	allow := operation_setting.GetPublicModelCatalogGroupNameSet()
	if len(allow) == 0 {
		return nil
	}
	out := make([]string, 0, len(ownerGroups))
	for _, group := range ownerGroups {
		if allow[group] {
			out = append(out, group)
		}
	}
	return out
}

// vendorsUsedByPricing 只保留当前定价行实际引用的厂商（含负 ID 展示厂商）。
func vendorsUsedByPricing(vendors []model.PricingVendor, pricing []model.Pricing) []model.PricingVendor {
	used := make(map[int]struct{}, len(pricing))
	for _, item := range pricing {
		if item.VendorID != 0 {
			used[item.VendorID] = struct{}{}
		}
	}
	if len(used) == 0 {
		return []model.PricingVendor{}
	}
	out := make([]model.PricingVendor, 0, len(used))
	for _, vendor := range vendors {
		if _, ok := used[vendor.ID]; ok {
			out = append(out, vendor)
		}
	}
	return out
}

// filterPricingByTokenLimits 仅套用令牌「模型限制」；渠道分组限制开关不再按分组白名单收窄模型。
func filterPricingByTokenLimits(c *gin.Context, pricing []model.Pricing) []model.Pricing {
	modelLimitEnable := common.GetContextKeyBool(c, constant.ContextKeyTokenModelLimitEnabled)
	if !modelLimitEnable {
		return pricing
	}
	s, ok := common.GetContextKey(c, constant.ContextKeyTokenModelLimit)
	var tokenModelLimit map[string]bool
	if ok {
		tokenModelLimit, _ = s.(map[string]bool)
	}
	if tokenModelLimit == nil {
		tokenModelLimit = map[string]bool{}
	}
	filtered := make([]model.Pricing, 0, len(pricing))
	for _, item := range pricing {
		matchingName := ratio_setting.RoutingMatchModelName(item.ModelName)
		if !tokenModelLimit[item.ModelName] && !tokenModelLimit[matchingName] {
			continue
		}
		filtered = append(filtered, item)
	}
	return filtered
}

// pricingUsableGroupsForToken 把可用分组收窄到该密钥实际作用的 owner 分组。
func pricingUsableGroupsForToken(c *gin.Context, fullUsable map[string]string) (map[string]string, error) {
	groups, err := getModelListGroups(c)
	if err != nil {
		return nil, err
	}
	out := make(map[string]string, len(groups.ownerGroups))
	for _, group := range groups.ownerGroups {
		if desc, ok := fullUsable[group]; ok {
			out[group] = desc
			continue
		}
		if group != "" {
			out[group] = group
		}
	}
	return out, nil
}

func filterAutoGroupsByUsable(autoGroups []string, usable map[string]string) []string {
	if len(autoGroups) == 0 {
		return autoGroups
	}
	out := make([]string, 0, len(autoGroups))
	for _, group := range autoGroups {
		if _, ok := usable[group]; ok {
			out = append(out, group)
		}
	}
	return out
}

func applyExtraDisplayPricingMode(pricing []model.Pricing, stripExtras bool) []model.Pricing {
	contributions, err := model.CollectExtraDisplayContributions()
	if err != nil || len(contributions) == 0 {
		if stripExtras {
			// 即使收集失败，别名卡仍可按别名缓存剥离。
			return model.StripExtraDisplayPricingCards(pricing, nil)
		}
		return pricing
	}
	if stripExtras {
		return model.StripExtraDisplayPricingCards(pricing, contributions)
	}
	return model.HidePrimaryPricingCardsForExtraDisplay(pricing, contributions)
}

func GetPricing(c *gin.Context) {
	userGroup := common.GetContextKeyString(c, constant.ContextKeyUserGroup)
	fullUsable := service.GetUserUsableGroups(userGroup)
	usableGroup := fullUsable
	tokenID := c.GetInt("token_id")
	groupLimitOn := tokenID > 0 && common.GetContextKeyBool(c, constant.ContextKeyTokenGroupLimitEnabled)
	usePublicCatalog := canUsePublicModelCatalog(tokenID, groupLimitOn)
	var publicGroupAllow map[string]bool

	if groupLimitOn {
		// 带钥且限制开：不走公开目录；全量可用分组。
		usableGroup = fullUsable
	} else {
		if tokenID > 0 {
			tokenUsable, err := pricingUsableGroupsForToken(c, fullUsable)
			if err != nil {
				common.ApiErrorT(c, "get user group failed")
				return
			}
			usableGroup = tokenUsable
		}
		if usePublicCatalog && operation_setting.IsPublicModelCatalogEnabled() {
			publicGroupAllow = operation_setting.GetPublicModelCatalogGroupNameSet()
			usableGroup = intersectUsableGroupsByWhitelist(usableGroup, publicGroupAllow)
		}
	}

	pricing := filterPricingByUsableGroups(model.GetPricing(), usableGroup)
	if usePublicCatalog && operation_setting.IsPublicModelCatalogEnabled() {
		// enable_groups 含 "all" 时与白名单语义对齐再滤一轮。
		pricing = filterPricingByPublicGroups(pricing, publicGroupAllow)
	}
	if tokenID > 0 {
		pricing = filterPricingByTokenLimits(c, pricing)
	}
	// 限制开：去掉额外展示；无钥或限制关：有额外则只留额外卡。
	pricing = applyExtraDisplayPricingMode(pricing, groupLimitOn)

	order := service.BuildModelSquareOrder(pricing)
	vendors := vendorsUsedByPricing(model.GetVendors(), pricing)
	pricing, vendors = service.ApplyModelMaskToPricing(pricing, vendors)
	order = service.ApplyModelMaskToModelSquareOrder(order)
	groupRatio := ratio_setting.GetGroupRatioCopy()
	for group := range groupRatio {
		if _, ok := usableGroup[group]; !ok {
			delete(groupRatio, group)
			continue
		}
		if userGroup != "" {
			if ratio, ok := ratio_setting.GetGroupGroupRatio(userGroup, group); ok {
				groupRatio[group] = ratio
			}
		}
	}
	autoGroups := filterAutoGroupsByUsable(service.GetUserAutoGroup(userGroup), usableGroup)

	c.JSON(200, gin.H{
		"success":            true,
		"data":               pricing,
		"vendors":            vendors,
		"group_ratio":        groupRatio,
		"usable_group":       usableGroup,
		"supported_endpoint": model.GetSupportedEndpointMap(),
		"auto_groups":        autoGroups,
		"model_order":        order,
		"pricing_version":    "a42d372ccf0b5dd13ecf71203521f9d2",
	})
}

type modelSquareUsage struct {
	ModelName  string `json:"model_name"`
	Icon       string `json:"icon,omitempty"`
	VendorName string `json:"vendor_name,omitempty"`
	VendorIcon string `json:"vendor_icon,omitempty"`
	Requests   int64  `json:"requests"`
	Tokens     int64  `json:"tokens"`
}

// GetModelSquareUsage lists every model of the model square, whichever group
// can see it, with its usage for the order preview.
func GetModelSquareUsage(c *gin.Context) {
	days := c.DefaultQuery("days", "7")
	if err := operation_setting.ValidateModelSquareOption("model_square_setting.sort_days", days); err != nil {
		common.ApiErrorStatus(c, http.StatusBadRequest, err)
		return
	}
	dayCount, _ := strconv.Atoi(days)
	totals, err := service.GetModelUsageTotals(dayCount)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	usage := make(map[string]model.ModelUsageTotal, len(totals))
	for _, total := range totals {
		usage[total.ModelName] = total
	}
	pricing := model.GetPricing()
	vendors := make(map[int]model.PricingVendor)
	for _, vendor := range model.GetVendors() {
		vendors[vendor.ID] = vendor
	}
	rows := make([]modelSquareUsage, 0, len(pricing))
	for _, item := range pricing {
		vendor := vendors[item.VendorID]
		total := usage[item.ModelName]
		rows = append(rows, modelSquareUsage{
			ModelName:  item.ModelName,
			Icon:       item.Icon,
			VendorName: vendor.Name,
			VendorIcon: vendor.Icon,
			Requests:   total.Requests,
			Tokens:     total.Tokens,
		})
	}
	common.ApiSuccess(c, rows)
}

func ResetModelRatio(c *gin.Context) {
	defaultStr := ratio_setting.DefaultModelRatio2JSONString()
	err := model.UpdateOption("ModelRatio", defaultStr)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	err = ratio_setting.UpdateModelRatioByJSONString(defaultStr)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	common.ApiSuccessT(c, "Model ratios reset", nil)
}
