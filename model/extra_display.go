package model

import (
	"fmt"
	"strings"
	"sync"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/relaykit/dto"
)

const maxExtraDisplayModelNames = 500

// extraDisplayAliasCache maps lower(alias) -> real model name for enabled channels.
var (
	extraDisplayAliasMu     sync.RWMutex
	extraDisplayAliasToReal = map[string]string{}
	extraDisplayAliasList   []string
)

// ExtraDisplayContribution is one enabled channel's extra-display config after
// intersecting with its current model list.
type ExtraDisplayContribution struct {
	ChannelID   int
	ChannelName string
	VendorID    int
	// Groups are the channel's routing/billing groups (for token group-limit scoping).
	Groups []string
	// RealNames are selected models still present on the channel.
	RealNames []string
	// Aliases maps real -> display for differing rows only.
	Aliases map[string]string
}

// RebuildExtraDisplayAliasCache refreshes the inbound alias map from enabled channels.
func RebuildExtraDisplayAliasCache(contributions []ExtraDisplayContribution) {
	aliasToReal := make(map[string]string)
	aliases := make([]string, 0)
	seenAlias := make(map[string]struct{})
	for _, c := range contributions {
		for real, display := range c.Aliases {
			real = strings.TrimSpace(real)
			display = strings.TrimSpace(display)
			if real == "" || display == "" || strings.EqualFold(real, display) {
				continue
			}
			key := strings.ToLower(display)
			if _, ok := aliasToReal[key]; !ok {
				aliasToReal[key] = real
			}
			if _, ok := seenAlias[key]; !ok {
				seenAlias[key] = struct{}{}
				aliases = append(aliases, display)
			}
		}
	}
	extraDisplayAliasMu.Lock()
	extraDisplayAliasToReal = aliasToReal
	extraDisplayAliasList = aliases
	extraDisplayAliasMu.Unlock()
}

// refreshExtraDisplayAliasCacheFromDB reloads alias→real from enabled channels.
// 渠道保存后 InitChannelCache 必须立刻调用：入站解别名不能等下一次 GetPricing。
func refreshExtraDisplayAliasCacheFromDB() {
	contributions, err := CollectExtraDisplayContributions()
	if err != nil {
		common.SysLog(common.LogText("CollectExtraDisplayContributions error: %v", err))
		RebuildExtraDisplayAliasCache(nil)
		return
	}
	RebuildExtraDisplayAliasCache(contributions)
}

// ResolveExtraDisplayAlias returns the real model name for a client-facing alias.
func ResolveExtraDisplayAlias(name string) (string, bool) {
	name = strings.TrimSpace(name)
	if name == "" {
		return name, false
	}
	extraDisplayAliasMu.RLock()
	defer extraDisplayAliasMu.RUnlock()
	real, ok := extraDisplayAliasToReal[strings.ToLower(name)]
	return real, ok
}

// ListExtraDisplayAliases returns active client-facing aliases for /v1/models.
func ListExtraDisplayAliases() []string {
	extraDisplayAliasMu.RLock()
	defer extraDisplayAliasMu.RUnlock()
	out := make([]string, len(extraDisplayAliasList))
	copy(out, extraDisplayAliasList)
	return out
}

// CollectExtraDisplayContributions loads enabled channels that contribute extra cards.
func CollectExtraDisplayContributions() ([]ExtraDisplayContribution, error) {
	if DB == nil {
		return nil, nil
	}
	var channels []Channel
	err := DB.Select("id", "name", "models", "settings", "status", "group").
		Where("status = ?", common.ChannelStatusEnabled).
		Find(&channels).Error
	if err != nil {
		return nil, err
	}
	out := make([]ExtraDisplayContribution, 0)
	for i := range channels {
		ch := &channels[i]
		settings := parseChannelOtherSettingsNoWrite(ch)
		contrib, ok := normalizeExtraDisplayContribution(ch, settings)
		if !ok {
			continue
		}
		out = append(out, contrib)
	}
	return out, nil
}

func parseChannelOtherSettingsNoWrite(channel *Channel) dto.ChannelOtherSettings {
	setting := dto.ChannelOtherSettings{}
	if channel == nil || channel.OtherSettings == "" {
		return setting
	}
	_ = common.UnmarshalJsonStr(channel.OtherSettings, &setting)
	return setting
}

func normalizeExtraDisplayContribution(channel *Channel, settings dto.ChannelOtherSettings) (ExtraDisplayContribution, bool) {
	if channel == nil || settings.ExtraDisplayVendorID == 0 || len(settings.ExtraDisplayModelNames) == 0 {
		return ExtraDisplayContribution{}, false
	}
	modelSet := make(map[string]struct{})
	for _, name := range channel.GetModels() {
		name = strings.TrimSpace(name)
		if name != "" {
			modelSet[name] = struct{}{}
		}
	}
	reals := make([]string, 0, len(settings.ExtraDisplayModelNames))
	seen := make(map[string]struct{}, len(settings.ExtraDisplayModelNames))
	for _, name := range settings.ExtraDisplayModelNames {
		name = strings.TrimSpace(name)
		if name == "" {
			continue
		}
		if _, ok := modelSet[name]; !ok {
			continue
		}
		if _, ok := seen[name]; ok {
			continue
		}
		seen[name] = struct{}{}
		reals = append(reals, name)
	}
	if len(reals) == 0 {
		return ExtraDisplayContribution{}, false
	}
	aliases := make(map[string]string)
	for real, display := range settings.ExtraDisplayAliases {
		real = strings.TrimSpace(real)
		display = strings.TrimSpace(display)
		if real == "" || display == "" || strings.EqualFold(real, display) {
			continue
		}
		if _, ok := seen[real]; !ok {
			continue
		}
		aliases[real] = display
	}
	return ExtraDisplayContribution{
		ChannelID:   channel.Id,
		ChannelName: channel.Name,
		VendorID:    settings.ExtraDisplayVendorID,
		Groups:      channel.GetGroups(),
		RealNames:   reals,
		Aliases:     aliases,
	}, true
}

// FilterExtraDisplayContributionsByGroups keeps contributions whose channel
// belongs to at least one allowed group. Empty allowed → empty result.
func FilterExtraDisplayContributionsByGroups(contributions []ExtraDisplayContribution, allowed map[string]bool) []ExtraDisplayContribution {
	if len(contributions) == 0 || len(allowed) == 0 {
		return nil
	}
	out := make([]ExtraDisplayContribution, 0, len(contributions))
	for _, contrib := range contributions {
		keep := false
		for _, group := range contrib.Groups {
			if allowed[group] {
				keep = true
				break
			}
		}
		if keep {
			out = append(out, contrib)
		}
	}
	return out
}

func extraVendorsByRealName(contributions []ExtraDisplayContribution) map[string]map[int]struct{} {
	out := make(map[string]map[int]struct{})
	for _, contrib := range contributions {
		for _, real := range contrib.RealNames {
			real = strings.TrimSpace(real)
			if real == "" {
				continue
			}
			set := out[real]
			if set == nil {
				set = make(map[int]struct{})
				out[real] = set
			}
			set[contrib.VendorID] = struct{}{}
		}
	}
	return out
}

// HidePrimaryPricingCardsForExtraDisplay drops primary-vendor cards for models
// that have an extra-display contribution in scope. Extra-vendor cards are kept.
func HidePrimaryPricingCardsForExtraDisplay(pricing []Pricing, contributions []ExtraDisplayContribution) []Pricing {
	if len(pricing) == 0 || len(contributions) == 0 {
		return pricing
	}
	extraVendorsByReal := extraVendorsByRealName(contributions)
	if len(extraVendorsByReal) == 0 {
		return pricing
	}
	out := make([]Pricing, 0, len(pricing))
	for _, item := range pricing {
		real := strings.TrimSpace(item.ModelName)
		if resolved, ok := ResolveExtraDisplayAlias(real); ok {
			real = resolved
		}
		vendors, hasExtra := extraVendorsByReal[real]
		if !hasExtra {
			out = append(out, item)
			continue
		}
		if _, ok := vendors[item.VendorID]; ok {
			out = append(out, item)
		}
	}
	return out
}

// StripExtraDisplayPricingCards removes extra-vendor cards and alias-named rows,
// leaving only primary-vendor real-name cards.
func StripExtraDisplayPricingCards(pricing []Pricing, contributions []ExtraDisplayContribution) []Pricing {
	if len(pricing) == 0 {
		return pricing
	}
	extraVendorsByReal := extraVendorsByRealName(contributions)
	out := make([]Pricing, 0, len(pricing))
	for _, item := range pricing {
		name := strings.TrimSpace(item.ModelName)
		if _, isAlias := ResolveExtraDisplayAlias(name); isAlias {
			continue
		}
		if vendors, ok := extraVendorsByReal[name]; ok {
			if _, isExtra := vendors[item.VendorID]; isExtra {
				continue
			}
		}
		out = append(out, item)
	}
	return out
}

// NormalizeExtraDisplaySettings trims and drops invalid alias rows in place.
// ExtraDisplayVendorID 可为库内正 ID，或广场内置负 ID；0 表示未配置。
func NormalizeExtraDisplaySettings(settings *dto.ChannelOtherSettings, channelModels []string) {
	if settings == nil {
		return
	}
	if settings.ExtraDisplayVendorID == 0 {
		settings.ExtraDisplayModelNames = nil
		settings.ExtraDisplayAliases = nil
		return
	}
	modelSet := make(map[string]struct{}, len(channelModels))
	for _, name := range channelModels {
		name = strings.TrimSpace(name)
		if name != "" {
			modelSet[name] = struct{}{}
		}
	}
	selected := make([]string, 0, len(settings.ExtraDisplayModelNames))
	seen := make(map[string]struct{}, len(settings.ExtraDisplayModelNames))
	for _, name := range settings.ExtraDisplayModelNames {
		name = strings.TrimSpace(name)
		if name == "" {
			continue
		}
		if _, ok := modelSet[name]; !ok {
			continue
		}
		if _, ok := seen[name]; ok {
			continue
		}
		seen[name] = struct{}{}
		selected = append(selected, name)
	}
	settings.ExtraDisplayModelNames = selected
	if len(selected) == 0 {
		settings.ExtraDisplayVendorID = 0
		settings.ExtraDisplayAliases = nil
		return
	}
	aliases := make(map[string]string)
	for real, display := range settings.ExtraDisplayAliases {
		real = strings.TrimSpace(real)
		display = strings.TrimSpace(display)
		if real == "" || display == "" || strings.EqualFold(real, display) {
			continue
		}
		if _, ok := seen[real]; !ok {
			continue
		}
		aliases[real] = display
	}
	if len(aliases) == 0 {
		settings.ExtraDisplayAliases = nil
	} else {
		settings.ExtraDisplayAliases = aliases
	}
}

// ValidateExtraDisplaySettings checks §2 rules for the channel being saved.
// excludeChannelID is the updating channel's id (0 when creating).
// Vendor ID may be a saved vendors.id (>0) or a builtin display vendor (<0).
func ValidateExtraDisplaySettings(settings dto.ChannelOtherSettings, channelModels []string, excludeChannelID int) error {
	if settings.ExtraDisplayVendorID == 0 && len(settings.ExtraDisplayModelNames) == 0 && len(settings.ExtraDisplayAliases) == 0 {
		return nil
	}
	if settings.ExtraDisplayVendorID == 0 {
		if len(settings.ExtraDisplayModelNames) > 0 || len(settings.ExtraDisplayAliases) > 0 {
			return common.NewMessage("Extra display vendor is required when models are selected")
		}
		return nil
	}
	if settings.ExtraDisplayVendorID < 0 {
		if _, ok := BuiltinDisplayVendorByID(settings.ExtraDisplayVendorID); !ok {
			return common.NewMessage("Extra display vendor does not exist")
		}
	} else {
		var vendorCount int64
		if err := DB.Model(&Vendor{}).Where("id = ?", settings.ExtraDisplayVendorID).Count(&vendorCount).Error; err != nil {
			return err
		}
		if vendorCount == 0 {
			return common.NewMessage("Extra display vendor does not exist")
		}
	}
	if len(settings.ExtraDisplayModelNames) > maxExtraDisplayModelNames {
		return common.NewMessage("At most {{max}} models can be selected for extra display", map[string]any{"max": maxExtraDisplayModelNames})
	}
	modelSet := make(map[string]struct{}, len(channelModels))
	for _, name := range channelModels {
		name = strings.TrimSpace(name)
		if name != "" {
			modelSet[name] = struct{}{}
		}
	}
	selected := make(map[string]struct{}, len(settings.ExtraDisplayModelNames))
	for _, name := range settings.ExtraDisplayModelNames {
		name = strings.TrimSpace(name)
		if name == "" {
			continue
		}
		if _, ok := modelSet[name]; !ok {
			return common.NewMessage("Extra display model {{model}} is not in the channel model list", map[string]any{"model": name})
		}
		selected[name] = struct{}{}
	}
	if len(selected) == 0 {
		return common.NewMessage("Select at least one model for extra display when a vendor is set")
	}
	for real, display := range settings.ExtraDisplayAliases {
		real = strings.TrimSpace(real)
		display = strings.TrimSpace(display)
		if display == "" {
			return common.NewMessage("Display name cannot be empty")
		}
		if _, ok := selected[real]; !ok {
			return common.NewMessage("Alias for {{model}} is not in the selected extra display models", map[string]any{"model": real})
		}
		if strings.EqualFold(real, display) {
			continue
		}
	}

	others, err := CollectExtraDisplayContributions()
	if err != nil {
		return err
	}
	allRealNames := collectEnabledChannelRealModelNames(excludeChannelID)
	for name := range modelSet {
		allRealNames[name] = struct{}{}
	}

	type claim struct {
		channelID   int
		channelName string
		display     string
	}
	// real+vendor -> display
	occupied := make(map[string]claim)
	// display(lower) -> real
	displayOwner := make(map[string]string)

	for _, other := range others {
		if other.ChannelID == excludeChannelID {
			continue
		}
		for _, real := range other.RealNames {
			display := real
			if alias, ok := other.Aliases[real]; ok && strings.TrimSpace(alias) != "" {
				display = strings.TrimSpace(alias)
			}
			key := fmt.Sprintf("%s\x00%d", real, other.VendorID)
			occupied[key] = claim{channelID: other.ChannelID, channelName: other.ChannelName, display: display}
			if !strings.EqualFold(display, real) {
				displayOwner[strings.ToLower(display)] = real
			}
		}
	}

	for real := range selected {
		display := real
		if alias, ok := settings.ExtraDisplayAliases[real]; ok {
			alias = strings.TrimSpace(alias)
			if alias != "" && !strings.EqualFold(alias, real) {
				display = alias
			}
		}
		key := fmt.Sprintf("%s\x00%d", real, settings.ExtraDisplayVendorID)
		if prev, ok := occupied[key]; ok && !strings.EqualFold(prev.display, display) {
			return common.NewMessage("Extra display for {{model}} under this vendor already uses display name {{display}} on channel {{channel}}", map[string]any{
				"model":   real,
				"display": prev.display,
				"channel": prev.channelName,
			})
		}
		if !strings.EqualFold(display, real) {
			if _, isReal := allRealNames[display]; isReal {
				return common.NewMessage("Display name {{display}} conflicts with a real model name on an enabled channel", map[string]any{"display": display})
			}
			if owner, ok := displayOwner[strings.ToLower(display)]; ok && !strings.EqualFold(owner, real) {
				return common.NewMessage("Display name {{display}} already maps to {{model}}", map[string]any{"display": display, "model": owner})
			}
			displayOwner[strings.ToLower(display)] = real
		}
	}
	return nil
}

func collectEnabledChannelRealModelNames(excludeChannelID int) map[string]struct{} {
	out := make(map[string]struct{})
	if DB == nil {
		return out
	}
	var channels []Channel
	_ = DB.Select("id", "models", "status").
		Where("status = ?", common.ChannelStatusEnabled).
		Find(&channels).Error
	for i := range channels {
		if channels[i].Id == excludeChannelID {
			continue
		}
		for _, name := range channels[i].GetModels() {
			name = strings.TrimSpace(name)
			if name != "" {
				out[name] = struct{}{}
			}
		}
	}
	return out
}

// AppendExtraDisplayPricingCards clones primary pricing rows onto extra vendors.
func AppendExtraDisplayPricingCards(pricing []Pricing, vendors []PricingVendor, contributions []ExtraDisplayContribution, vendorMap map[int]*Vendor) ([]Pricing, []PricingVendor) {
	if len(contributions) == 0 || len(pricing) == 0 {
		RebuildExtraDisplayAliasCache(contributions)
		return pricing, vendors
	}
	byReal := make(map[string]Pricing, len(pricing))
	for _, item := range pricing {
		if _, ok := byReal[item.ModelName]; !ok {
			byReal[item.ModelName] = item
		}
	}
	type cardKey struct {
		real     string
		vendorID int
	}
	seen := make(map[cardKey]struct{})
	vendorIDs := make(map[int]struct{}, len(vendors))
	for _, v := range vendors {
		vendorIDs[v.ID] = struct{}{}
	}
	for _, contrib := range contributions {
		for _, real := range contrib.RealNames {
			primary, ok := byReal[real]
			if !ok {
				continue
			}
			key := cardKey{real: real, vendorID: contrib.VendorID}
			if _, ok := seen[key]; ok {
				continue
			}
			seen[key] = struct{}{}
			card := primary
			card.VendorID = contrib.VendorID
			if alias, ok := contrib.Aliases[real]; ok && strings.TrimSpace(alias) != "" {
				card.ModelName = strings.TrimSpace(alias)
			} else {
				card.ModelName = real
			}
			pricing = append(pricing, card)
			if _, ok := vendorIDs[contrib.VendorID]; !ok {
				if v := ensureDisplayVendorInMap(contrib.VendorID, vendorMap); v != nil {
					vendors = append(vendors, PricingVendor{
						ID:          v.Id,
						Name:        v.Name,
						Description: v.Description,
						Icon:        v.Icon,
					})
					vendorIDs[contrib.VendorID] = struct{}{}
				}
			}
		}
	}
	RebuildExtraDisplayAliasCache(contributions)
	return pricing, vendors
}
