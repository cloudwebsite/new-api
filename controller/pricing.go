package controller

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/middleware"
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

// filterPricingByPublicGroups 匿名定价专用：开关开时仅保留白名单渠道分组；名单空则空目录。
// enable_groups 含 "all" 时与可用分组过滤一致：白名单非空即视为命中。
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

// filterPricingByTokenLimits 与 ListModels 同源：非空的模型限制 / 渠道分组白名单取交集。
func filterPricingByTokenLimits(c *gin.Context, pricing []model.Pricing) []model.Pricing {
	modelLimitEnable := common.GetContextKeyBool(c, constant.ContextKeyTokenModelLimitEnabled)
	var tokenModelLimit map[string]bool
	if modelLimitEnable {
		s, ok := common.GetContextKey(c, constant.ContextKeyTokenModelLimit)
		if ok {
			tokenModelLimit, _ = s.(map[string]bool)
		}
		if tokenModelLimit == nil {
			tokenModelLimit = map[string]bool{}
		}
	}
	groupLimitEnable := common.GetContextKeyBool(c, constant.ContextKeyTokenGroupLimitEnabled)
	var groupLimitModels map[string]bool
	if groupLimitEnable {
		s, ok := common.GetContextKey(c, constant.ContextKeyTokenGroupLimit)
		var tokenGroupLimit map[string]bool
		if ok {
			tokenGroupLimit, _ = s.(map[string]bool)
		}
		if tokenGroupLimit == nil {
			tokenGroupLimit = map[string]bool{}
		}
		groupLimitModels = middleware.BuildTokenGroupLimitModelSet(tokenGroupLimit)
	}
	if !modelLimitEnable && !groupLimitEnable {
		return pricing
	}
	filtered := make([]model.Pricing, 0, len(pricing))
	for _, item := range pricing {
		if modelLimitEnable {
			matchingName := ratio_setting.RoutingMatchModelName(item.ModelName)
			if !tokenModelLimit[item.ModelName] && !tokenModelLimit[matchingName] {
				continue
			}
		}
		if groupLimitEnable && !middleware.TokenGroupLimitModelSetAllows(groupLimitModels, item.ModelName) {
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

// tokenGroupLimitWhitelist 读取令牌渠道分组白名单；未启用时返回 nil。
func tokenGroupLimitWhitelist(c *gin.Context) map[string]bool {
	if !common.GetContextKeyBool(c, constant.ContextKeyTokenGroupLimitEnabled) {
		return nil
	}
	s, ok := common.GetContextKey(c, constant.ContextKeyTokenGroupLimit)
	if !ok {
		return map[string]bool{}
	}
	limit, _ := s.(map[string]bool)
	if limit == nil {
		return map[string]bool{}
	}
	out := make(map[string]bool, len(limit))
	for group, allowed := range limit {
		if !allowed {
			continue
		}
		group = strings.TrimSpace(group)
		if group == "" || group == "auto" {
			continue
		}
		out[group] = true
	}
	return out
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

func GetPricing(c *gin.Context) {
	userGroup := common.GetContextKeyString(c, constant.ContextKeyUserGroup)
	fullUsable := service.GetUserUsableGroups(userGroup)
	usableGroup := fullUsable
	tokenID := c.GetInt("token_id")
	guestPublicCatalog := tokenID == 0 && c.GetInt("id") == 0 &&
		operation_setting.IsPublicModelCatalogEnabled()
	var publicGroupAllow map[string]bool
	if tokenID > 0 {
		if whitelist := tokenGroupLimitWhitelist(c); whitelist != nil {
			// 渠道分组限制开启：usable_group / auto_groups 按白名单 ∩ 用户可用分组输出。
			usableGroup = intersectUsableGroupsByWhitelist(fullUsable, whitelist)
		} else {
			tokenUsable, err := pricingUsableGroupsForToken(c, fullUsable)
			if err != nil {
				common.ApiErrorT(c, "get user group failed")
				return
			}
			usableGroup = tokenUsable
		}
	} else if guestPublicCatalog {
		publicGroupAllow = operation_setting.GetPublicModelCatalogGroupNameSet()
		usableGroup = intersectUsableGroupsByWhitelist(fullUsable, publicGroupAllow)
	}
	pricing := filterPricingByUsableGroups(model.GetPricing(), usableGroup)
	if tokenID > 0 {
		// 带业务 API 密钥：与 /v1/models 同源收窄，不套匿名访客白名单。
		pricing = filterPricingByTokenLimits(c, pricing)
	} else if guestPublicCatalog {
		// enable_groups 含 "all" 时仍按白名单语义再过滤一轮。
		pricing = filterPricingByPublicGroups(pricing, publicGroupAllow)
	}
	// Order against real names (manual pins + usage totals), then mask the
	// returned names so they match the masked pricing rows.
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
