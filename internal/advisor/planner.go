package advisor

import (
	"fmt"
	"math"
	"strings"

	"aquarium-advisor/internal/catalog"
)

// WishItem 是顾客勾选的一个意向品种。Star=true 表示“最想要的那条”。
type WishItem struct {
	SpeciesID string `json:"speciesId"`
	Star      bool   `json:"star"`
}

// PlanRequest 是配鱼请求。
type PlanRequest struct {
	Tank     Tank       `json:"tank"`
	MediaIDs []string   `json:"mediaIds"`
	Wishlist []WishItem `json:"wishlist"`
}

// StockItem 是最终组合（或推荐）中的一个品种及其配置条数。
type StockItem struct {
	Species     catalog.Species `json:"species"`
	Count       int             `json:"count"`
	MinCount    int             `json:"minCount"`
	TargetCount int             `json:"targetCount"`
	LoadCm      float64         `json:"loadCm"`  // 本种占用成鱼体长预算 = Count*AdultLen
	AreaCm2     float64         `json:"areaCm2"` // 本种占用底面积 = Count*TerritoryArea
	CountNote   string          `json:"countNote"`
	Role        string          `json:"role"` // 中文角色定位
}

// DroppedItem 是被淘汰的意向品种及原因、决策说明。
type DroppedItem struct {
	Species          catalog.Species `json:"species"`
	Code             string          `json:"code"`
	Reason           string          `json:"reason"`
	ConflictWithID   string          `json:"conflictWithId,omitempty"`
	ConflictWithName string          `json:"conflictWithName,omitempty"`
	Decision         string          `json:"decision"`
}

// LoadReport 是负载与底面积占用总账。
type LoadReport struct {
	BudgetCm        float64 `json:"budgetCm"` // 成鱼体长总预算(cm) = 水体L × 滤材系数
	UsedCm          float64 `json:"usedCm"`
	UsagePct        float64 `json:"usagePct"`
	BottomAreaCm2   float64 `json:"bottomAreaCm2"`
	BottomBudgetCm2 float64 `json:"bottomBudgetCm2"` // 缸底总面积
	BottomUsedCm2   float64 `json:"bottomUsedCm2"`
	BottomUsagePct  float64 `json:"bottomUsagePct"`
	FishCount       int     `json:"fishCount"`
	SpeciesCount    int     `json:"speciesCount"`
}

// PlanResult 是完整规划结果。
type PlanResult struct {
	OK       bool     `json:"ok"`
	Policy   string   `json:"policy"` // 优先级决策规则说明
	Blockers []string `json:"blockers,omitempty"`

	Tank     Tank         `json:"tank"`
	VolumeL  float64      `json:"volumeL"`
	Filter   FilterReport `json:"filter"`
	Water    WaterWindow  `json:"water"`
	StarID   string       `json:"starId"`
	StarName string       `json:"starName"`

	Combo           []StockItem   `json:"combo"`
	Dropped         []DroppedItem `json:"dropped"`
	Recommendations []StockItem   `json:"recommendations"`
	Load            LoadReport    `json:"load"`
	Warnings        []string      `json:"warnings"`
	Decisions       []string      `json:"decisions"`
}

const policyText = "决策规则：顾客标记的「最想要」品种拥有最高优先级并被锁定；其余意向按勾选顺序依次评估。" +
	"凡与已保留品种在水温/pH 交集、口裂捕食、咬鳍上冲突的，淘汰优先级更低的一方；" +
	"负载按成鱼体长（非购买幼鱼体长）计算，群游鱼保证群下限，护领地底栖鱼按缸底面积计容量；" +
	"容量不足时从优先级最低的品种开始裁剪，直到最想要的品种及其群规模达标。"

// Validate 校验请求基本合法性。
func (r PlanRequest) Validate() error {
	if r.Tank.LengthCm <= 0 || r.Tank.WidthCm <= 0 || r.Tank.HeightCm <= 0 {
		return fmt.Errorf("鱼缸长宽高必须都大于 0")
	}
	if r.Tank.LengthCm > 10000 || r.Tank.WidthCm > 10000 || r.Tank.HeightCm > 10000 {
		return fmt.Errorf("鱼缸尺寸超出合理范围(cm)")
	}
	if len(r.Wishlist) == 0 {
		return fmt.Errorf("请至少选择一个想养的品种")
	}
	seen := map[string]bool{}
	for _, w := range r.Wishlist {
		if _, ok := catalog.SpeciesByID(w.SpeciesID); !ok {
			return fmt.Errorf("未知品种: %s", w.SpeciesID)
		}
		if seen[w.SpeciesID] {
			return fmt.Errorf("品种重复选择: %s", w.SpeciesID)
		}
		seen[w.SpeciesID] = true
	}
	for _, id := range r.MediaIDs {
		if _, ok := catalog.MediaByID(id); !ok {
			return fmt.Errorf("未知滤材: %s", id)
		}
	}
	return nil
}

// wishOrder 把意向排成优先级序列：带 Star 标记的（取第一个）最前，其余保持原顺序。
func wishOrder(wishes []WishItem) (ordered []catalog.Species, starID string) {
	starIdx := -1
	for i, w := range wishes {
		if w.Star {
			starIdx = i
			break
		}
	}
	if starIdx == -1 {
		starIdx = 0
	}
	starID = wishes[starIdx].SpeciesID
	star, _ := catalog.SpeciesByID(starID)
	ordered = append(ordered, star)
	for i, w := range wishes {
		if i == starIdx {
			continue
		}
		s, _ := catalog.SpeciesByID(w.SpeciesID)
		ordered = append(ordered, s)
	}
	return ordered, starID
}

type countState struct {
	sp    catalog.Species
	count int
}

func loadOf(sp catalog.Species, n int) float64 { return sp.AdultLen * float64(n) }
func areaOf(sp catalog.Species, n int) float64 {
	if sp.BottomTerr {
		return sp.TerritoryAreaCm2 * float64(n)
	}
	return 0
}

// allocateCounts 在预算内把各品种条数从群下限向目标规模做轮询补足。
// 调用前需保证所有品种的最小条数之和不超预算（裁剪阶段已保证）。
// 顺序即优先级：每一轮按顺序各加 1，先满足靠前品种的“这一轮”，整体偏向成群均衡。
func allocateCounts(states []*countState, loadBudget, areaBudget float64) (usedLoad, usedArea float64) {
	for _, st := range states {
		st.count = MinCount(st.sp)
	}
	usedLoad, usedArea = totals(states)
	// 轮询增长，直到全部达到目标或任一预算都无法再增加。
	for {
		progressed := false
		for _, st := range states {
			target := TargetCount(st.sp)
			if st.count >= target {
				continue
			}
			nextLoad := usedLoad + st.sp.AdultLen
			nextArea := usedArea + (func() float64 {
				if st.sp.BottomTerr {
					return st.sp.TerritoryAreaCm2
				}
				return 0
			}())
			if nextLoad <= loadBudget+1e-6 && nextArea <= areaBudget+1e-6 {
				st.count++
				usedLoad = round1(nextLoad)
				usedArea = round1(nextArea)
				progressed = true
			}
		}
		if !progressed {
			break
		}
	}
	return usedLoad, usedArea
}

func totals(states []*countState) (load, area float64) {
	for _, st := range states {
		load += loadOf(st.sp, st.count)
		area += areaOf(st.sp, st.count)
	}
	return round1(load), round1(area)
}

func roleLabel(s catalog.Species) string {
	zone := map[string]string{"top": "上层", "mid": "中层", "bottom": "底层"}[s.Zone]
	switch {
	case s.Temperament == "predator":
		return zone + "掠食者"
	case s.BottomTerr:
		return "底栖·领地型"
	case s.SchoolMin > 0:
		return zone + "群游"
	case s.LongFins:
		return zone + "长鳍品种"
	case s.PairPreferred:
		return zone + "成对饲养"
	default:
		return zone + "居民"
	}
}

func countNote(s catalog.Species, n int) string {
	mn, tg := MinCount(s), TargetCount(s)
	switch {
	case s.MaxCount == 1:
		return fmt.Sprintf("强领地/同种不容，全缸仅配置 1 条（成鱼 %.0fcm）", s.AdultLen)
	case s.BottomTerr:
		if n >= tg && s.PairPreferred {
			return fmt.Sprintf("底栖护领地，单条需约 %.0fcm² 缸底；推荐成对 %d 条", s.TerritoryAreaCm2, n)
		}
		return fmt.Sprintf("底栖护领地鱼，单条需约 %.0fcm² 缸底，按缸底面积容量配置 %d 条", s.TerritoryAreaCm2, n)
	case s.SchoolMin > 0:
		if n >= tg {
			return fmt.Sprintf("群游鱼，最少 %d 条才安定，按理想群规模配置 %d 条", mn, n)
		}
		if n == mn {
			return fmt.Sprintf("群游下限 %d 条（少于此数会紧张/变凶）；受容量限制暂按下限配置，理想为 %d 条", mn, tg)
		}
		return fmt.Sprintf("群游鱼，配置 %d 条（下限 %d，理想 %d）", n, mn, tg)
	case s.PairPreferred && n >= 2:
		return "推荐成对饲养，利于安定与自然行为"
	default:
		return fmt.Sprintf("按成鱼体长 %.1fcm 计入总负载，配置 %d 条", s.AdultLen, n)
	}
}

// Plan 执行完整配鱼规划。
func Plan(req PlanRequest) (*PlanResult, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	tank := req.Tank
	volume := round1(tank.VolumeL())
	bottom := round1(tank.BottomAreaCm2())
	filter := EvaluateFilter(req.MediaIDs)
	loadBudget := round1(volume * filter.Factor)

	ordered, starID := wishOrder(req.Wishlist)
	star, _ := catalog.SpeciesByID(starID)

	result := &PlanResult{
		OK:              true,
		Policy:          policyText,
		Tank:            tank,
		VolumeL:         volume,
		Filter:          filter,
		StarID:          starID,
		StarName:        star.Name,
		Combo:           []StockItem{},
		Dropped:         []DroppedItem{},
		Recommendations: []StockItem{},
		Warnings:        []string{},
		Decisions: []string{
			fmt.Sprintf("已锁定顾客最想要的「%s」（成鱼 %.1fcm，适宜 %.0f–%.0f℃ / pH %.1f–%.1f），冲突时优先保留它。",
				star.Name, star.AdultLen, star.TempMin, star.TempMax, star.PhMin, star.PhMax),
		},
	}
	if filter.Warning != "" {
		result.Warnings = append(result.Warnings, filter.Warning)
	}

	// —— 硬物理可行性：最想要的品种连缸长都不满足，直接判定不可行 ——
	if required, ok := GeometryOK(star, tank); !ok {
		result.OK = false
		result.Blockers = append(result.Blockers, fmt.Sprintf(
			"最想要的「%s」成鱼体长约 %.0fcm，按巡游空间系数需要缸长至少 %.0fcm，当前缸长仅 %.0fcm；请换更大的缸或改选小型品种。",
			star.Name, star.AdultLen, required, tank.LengthCm))
		result.Decisions = append(result.Decisions, "缸长为硬约束，无法通过数量或滤材调整解决，方案终止。")
		return result, nil
	}

	// —— 阶段一：按优先级贪心筛选品种（水质交集 + 捕食 + 咬鳍 + 缸长）——
	kept := []catalog.Species{}
	for _, sp := range ordered {
		if sp.ID != starID {
			// 缸长几何检查（星种已在上面单独检查）。
			if required, ok := GeometryOK(sp, tank); !ok {
				result.Dropped = append(result.Dropped, DroppedItem{
					Species: sp, Code: ReasonGeometry,
					Reason:   fmt.Sprintf("「%s」成鱼 %.0fcm，需要缸长至少 %.0fcm，当前 %.0fcm", sp.Name, sp.AdultLen*sp.TankLenFactor, required, tank.LengthCm),
					Decision: "缸长不足属于硬约束，淘汰该品种；可考虑同生态位的小型替代。",
				})
				result.Decisions = append(result.Decisions, fmt.Sprintf("淘汰「%s」：缸长不足（需 %.0fcm，现有 %.0fcm）。", sp.Name, required, tank.LengthCm))
				continue
			}
		}

		// 全局水质交集（把候选加入后）。
		trial := append(append([]catalog.Species{}, kept...), sp)
		w := IntersectWater(trial)
		if !w.Feasible {
			code, detail, partner := findWaterConflict(sp, kept)
			d := DroppedItem{
				Species: sp, Code: code, Reason: detail,
				ConflictWithID: partner.ID, ConflictWithName: partner.Name,
				Decision: fmt.Sprintf("水质无交集属于硬冲突；按优先级保留已入选的「%s」，淘汰「%s」。", partner.Name, sp.Name),
			}
			result.Dropped = append(result.Dropped, d)
			result.Decisions = append(result.Decisions, d.Decision)
			continue
		}

		// 两两硬冲突：捕食 / 咬鳍。
		bad := false
		for _, k := range kept {
			if pred, prey, detail, ok := PredationConflict(k, sp); ok {
				_ = pred
				_ = prey
				d := DroppedItem{
					Species: sp, Code: ReasonPredation, Reason: detail,
					ConflictWithID: k.ID, ConflictWithName: k.Name,
					Decision: fmt.Sprintf("口裂捕食冲突：按顾客优先级保留「%s」，淘汰「%s」（%s）。",
						k.Name, sp.Name, conflictRoleNote(k, sp)),
				}
				result.Dropped = append(result.Dropped, d)
				result.Decisions = append(result.Decisions, d.Decision)
				bad = true
				break
			}
			if detail, ok := FinNipConflict(k, sp); ok {
				d := DroppedItem{
					Species: sp, Code: ReasonFinNip, Reason: detail,
					ConflictWithID: k.ID, ConflictWithName: k.Name,
					Decision: fmt.Sprintf("咬鳍冲突：保留优先级更高的「%s」，淘汰「%s」；若坚持养咬鳍鱼需去掉长鳍品种。", k.Name, sp.Name),
				}
				result.Dropped = append(result.Dropped, d)
				result.Decisions = append(result.Decisions, d.Decision)
				bad = true
				break
			}
		}
		if bad {
			continue
		}
		kept = append(kept, sp)
	}

	// —— 阶段二：最小条数容量裁剪（负载按成鱼体长、底栖按缸底面积）——
	states := make([]*countState, 0, len(kept))
	for _, sp := range kept {
		states = append(states, &countState{sp: sp, count: MinCount(sp)})
	}
	for {
		load, area := totals(states)
		loadOver := load > loadBudget+1e-6
		areaOver := area > bottom+1e-6
		if !loadOver && !areaOver {
			break
		}

		// 面积超标只可能由护领地底栖鱼造成：优先裁掉优先级最低的占地品种。
		if areaOver {
			idx := -1
			for i := len(states) - 1; i >= 0; i-- {
				if states[i].sp.ID != starID && states[i].sp.BottomTerr {
					idx = i
					break
				}
			}
			if idx >= 0 {
				victim := states[idx].sp
				d := DroppedItem{
					Species: victim, Code: ReasonArea,
					Reason: fmt.Sprintf("底栖领地鱼「%s」最小配置需 %.0fcm² 缸底（单条 %.0fcm²），"+
						"而当前组合领地需求合计 %.0fcm² > 缸底 %.0fcm²",
						victim.Name, areaOf(victim, MinCount(victim)), victim.TerritoryAreaCm2, area, bottom),
					Decision: fmt.Sprintf("缸底面积是硬约束，按优先级裁掉最低的占地品种「%s」，以保全「%s」。", victim.Name, star.Name),
				}
				result.Dropped = append(result.Dropped, d)
				result.Decisions = append(result.Decisions, d.Decision)
				states = append(states[:idx], states[idx+1:]...)
				continue
			}
			// 没有可裁的占地非星种：若仅剩星种则落到下面的不可行判定。
		}

		// 负载超标：裁掉优先级最低的非星种（任何品种都占用成鱼体长预算）。
		if loadOver {
			idx := -1
			for i := len(states) - 1; i >= 0; i-- {
				if states[i].sp.ID != starID {
					idx = i
					break
				}
			}
			if idx >= 0 {
				victim := states[idx].sp
				d := DroppedItem{
					Species: victim, Code: ReasonLoad,
					Reason: fmt.Sprintf("「%s」最小配置 %d 条、成鱼 %.1fcm，需占用 %.1fcm 负载预算；"+
						"当前组合最小需求合计 %.1fcm > 预算 %.1fcm（%dL × 滤材系数 %.2f）",
						victim.Name, MinCount(victim), victim.AdultLen, loadOf(victim, MinCount(victim)),
						load, loadBudget, int(math.Round(volume)), filter.Factor),
					Decision: fmt.Sprintf("成鱼体长负载不足（注意按成鱼而非购买幼鱼体长计算），按优先级从最低的「%s」开始裁剪以保全「%s」。",
						victim.Name, star.Name),
				}
				result.Dropped = append(result.Dropped, d)
				result.Decisions = append(result.Decisions, d.Decision)
				states = append(states[:idx], states[idx+1:]...)
				continue
			}
		}

		// 只剩最想要的星种仍超容量 → 物理不可行。
		starState := states[0]
		result.OK = false
		if loadOver {
			result.Blockers = append(result.Blockers, fmt.Sprintf(
				"最想要的「%s」按群游/单养下限 %d 条、成鱼 %.1fcm 计算，至少需要 %.1fcm 负载预算，"+
					"但当前 %dL 水体配合所选滤材仅提供 %.1fcm 预算（系数 %.2f）。请换大缸或升级生化滤材。",
				star.Name, starState.count, star.AdultLen, load, int(math.Round(volume)), loadBudget, filter.Factor))
		}
		if areaOver {
			result.Blockers = append(result.Blockers, fmt.Sprintf(
				"最想要的底栖领地鱼「%s」单条需 %.0fcm² 缸底，当前缸底仅 %.0fcm²，无法满足 1 条的领地需求。",
				star.Name, star.TerritoryAreaCm2, bottom))
		}
		result.Decisions = append(result.Decisions, "即使只保留最想要的品种，最小配置仍超出缸体/滤材承载，方案不可行。")
		return result, nil
	}

	// —— 阶段三：在预算内把条数补到推荐规模 ——
	usedLoad, usedArea := allocateCounts(states, loadBudget, bottom)

	combo := make([]StockItem, 0, len(states))
	fishCount := 0
	for _, st := range states {
		n := st.count
		fishCount += n
		combo = append(combo, StockItem{
			Species:     st.sp,
			Count:       n,
			MinCount:    MinCount(st.sp),
			TargetCount: TargetCount(st.sp),
			LoadCm:      round1(loadOf(st.sp, n)),
			AreaCm2:     round1(areaOf(st.sp, n)),
			CountNote:   countNote(st.sp, n),
			Role:        roleLabel(st.sp),
		})
	}
	result.Combo = combo
	result.Water = IntersectWater(keptSpecies(states))

	// —— 阶段四：负载/面积总账与提示 ——
	loadPct := 0.0
	if loadBudget > 0 {
		loadPct = round1(usedLoad / loadBudget * 100)
	}
	areaPct := 0.0
	if bottom > 0 {
		areaPct = round1(usedArea / bottom * 100)
	}
	result.Load = LoadReport{
		BudgetCm: loadBudget, UsedCm: usedLoad, UsagePct: loadPct,
		BottomAreaCm2: bottom, BottomBudgetCm2: bottom, BottomUsedCm2: usedArea, BottomUsagePct: areaPct,
		FishCount: fishCount, SpeciesCount: len(combo),
	}
	if loadPct >= 90 {
		result.Warnings = append(result.Warnings, fmt.Sprintf(
			"成鱼负载已达预算的 %.0f%%（%.1f/%.1fcm），新缸建议先少放鱼、待硝化系统成熟再补；密度过高容易水质崩溃。",
			loadPct, usedLoad, loadBudget))
	}
	if areaPct >= 85 {
		result.Warnings = append(result.Warnings, fmt.Sprintf(
			"缸底领地占用已达 %.0f%%（%.0f/%.0fcm²），底栖鱼之间打斗风险高，建议减少领地型底栖鱼或加大缸底。",
			areaPct, usedArea, bottom))
	}
	if result.Water.Narrow {
		result.Warnings = append(result.Warnings, fmt.Sprintf(
			"组合的水质交集很窄：水温仅 %.1f–%.1f℃（宽 %.1f℃）、pH 仅 %.1f–%.1f（宽 %.2f），建议设定 %.1f℃ / pH %.1f 并保持稳定，换水注意温差。",
			result.Water.TempMin, result.Water.TempMax, result.Water.TempOverlap,
			result.Water.PhMin, result.Water.PhMax, result.Water.PhOverlap,
			result.Water.TargetTemp, result.Water.TargetPh))
	}
	for _, it := range combo {
		if it.Species.MinHeightCm > 0 && tank.HeightCm < it.Species.MinHeightCm {
			result.Warnings = append(result.Warnings, fmt.Sprintf(
				"「%s」成鱼高身/长鳍，建议缸高 ≥%.0fcm，当前缸高 %.0fcm，长期可能压鳍、影响体态。",
				it.Species.Name, it.Species.MinHeightCm, tank.HeightCm))
		}
		if it.Species.Difficulty == 3 {
			result.Warnings = append(result.Warnings, fmt.Sprintf(
				"「%s」属于高难度品种，对水质/温度稳定要求高，建议有养鱼经验或先养试水鱼。", it.Species.Name))
		}
	}
	if filter.HasCoral && result.Water.Feasible && result.Water.PhMax <= 7.0 {
		result.Warnings = append(result.Warnings,
			"所选珊瑚骨会抬升 pH 与硬度，而组合中的品种偏好弱酸（交集 pH 上限 ≤7.0）；建议移除珊瑚骨改用陶瓷环/火山石，或改选喜碱品种。")
	}

	// —— 阶段五：从品种库推荐可追加的兼容品种（不与意向重复）——
	result.Recommendations = buildRecommendations(combo, result.Water, tank, loadBudget-usedLoad, bottom-usedArea)

	// 决策小结：条数分配中未达理想规模的群游种。
	for _, it := range combo {
		if it.Species.SchoolMin > 0 && it.Count < it.TargetCount {
			result.Decisions = append(result.Decisions, fmt.Sprintf(
				"「%s」受当前负载预算限制按群游下限 %d 条配置（理想 %d 条）；加大缸体或升级滤材后可补足。",
				it.Species.Name, it.Count, it.TargetCount))
		}
	}
	return result, nil
}

func keptSpecies(states []*countState) []catalog.Species {
	out := make([]catalog.Species, 0, len(states))
	for _, st := range states {
		out = append(out, st.sp)
	}
	return out
}

// findWaterConflict 在候选 sp 与已保留集合之间找出造成水质交集失败的那一对。
func findWaterConflict(sp catalog.Species, kept []catalog.Species) (code, detail string, partner catalog.Species) {
	for _, k := range kept {
		if c, d := waterPairConflict(k, sp); c != "" {
			return c, d, k
		}
	}
	// 理论上不会走到（区间 Helly 性质），兜底给出全局说明。
	w := IntersectWater(append(append([]catalog.Species{}, kept...), sp))
	return ReasonTemperature, fmt.Sprintf("与当前组合的水质区间无共同交集（共同水温 %.0f–%.0f℃）", w.TempMin, w.TempMax), kept[0]
}

// conflictRoleNote 给决策说明补充谁是捕食者/猎物。
func conflictRoleNote(k, sp catalog.Species) string {
	if p, _, _, ok := PredationConflict(k, sp); ok {
		if p.ID == k.ID {
			return fmt.Sprintf("%s 是捕食方、%s 是猎物方", k.Name, sp.Name)
		}
		return fmt.Sprintf("%s 是捕食方、%s 是猎物方", sp.Name, k.Name)
	}
	return "存在冲突"
}

// buildRecommendations 从品种库挑选与最终组合全部兼容、且最小配置能放进剩余预算的品种，
// 并在剩余预算内给出推荐条数。最多返回 6 个。
func buildRecommendations(combo []StockItem, water WaterWindow, tank Tank, remLoad, remArea float64) []StockItem {
	usedIDs := map[string]bool{}
	comboSpecies := make([]catalog.Species, 0, len(combo))
	for _, it := range combo {
		usedIDs[it.Species.ID] = true
		comboSpecies = append(comboSpecies, it.Species)
	}

	var chosen []catalog.Species
	for _, cand := range catalog.SpeciesCatalog {
		if usedIDs[cand.ID] {
			continue
		}
		if len(chosen) >= 6 {
			break
		}
		// 缸长。
		if _, ok := GeometryOK(cand, tank); !ok {
			continue
		}
		// 与组合的全局水质交集。推荐是引擎主动给出的“安全追加”，
		// 要求交集有实际宽度（拒绝仅在边界点相切的勉强组合）。
		trialWindow := IntersectWater(append(append([]catalog.Species{}, comboSpecies...), cand))
		if !trialWindow.Feasible || trialWindow.TempOverlap < 1.0 || trialWindow.PhOverlap < 0.4 {
			continue
		}
		// 推荐只给温和品种；凶猛/掠食/强领地品种应由顾客显式选择并走优先级决策。
		if cand.Temperament != "peaceful" && cand.Temperament != "mild" {
			continue
		}
		// 与组合及已选推荐的两两硬冲突。
		hardConflict := false
		for _, it := range combo {
			if _, _, _, ok := PredationConflict(it.Species, cand); ok {
				hardConflict = true
				break
			}
			if _, ok := FinNipConflict(it.Species, cand); ok {
				hardConflict = true
				break
			}
		}
		if hardConflict {
			continue
		}
		for _, rc := range chosen {
			if _, _, _, ok := PredationConflict(rc, cand); ok {
				hardConflict = true
				break
			}
			if _, ok := FinNipConflict(rc, cand); ok {
				hardConflict = true
				break
			}
			if c, _ := waterPairConflict(rc, cand); c != "" {
				hardConflict = true
				break
			}
		}
		if hardConflict {
			continue
		}
		// 最小配置必须能放进剩余预算。
		mn := MinCount(cand)
		minLoad := loadOf(cand, mn)
		minArea := areaOf(cand, mn)
		// 已选推荐的最小占用也要计入。
		curLoad, curArea := 0.0, 0.0
		for _, rc := range chosen {
			curLoad += loadOf(rc, MinCount(rc))
			curArea += areaOf(rc, MinCount(rc))
		}
		if curLoad+minLoad > remLoad+1e-6 || curArea+minArea > remArea+1e-6 {
			continue
		}
		chosen = append(chosen, cand)
	}

	if len(chosen) == 0 {
		return []StockItem{}
	}
	states := make([]*countState, len(chosen))
	for i := range chosen {
		states[i] = &countState{sp: chosen[i]}
	}
	// 推荐条数在剩余预算内轮询补足（选择时按品种库顺序，即常见度优先）。
	allocateCounts(states, remLoad, remArea)
	out := make([]StockItem, 0, len(states))
	for _, st := range states {
		out = append(out, StockItem{
			Species:     st.sp,
			Count:       st.count,
			MinCount:    MinCount(st.sp),
			TargetCount: TargetCount(st.sp),
			LoadCm:      round1(loadOf(st.sp, st.count)),
			AreaCm2:     round1(areaOf(st.sp, st.count)),
			CountNote:   "兼容推荐：" + countNote(st.sp, st.count),
			Role:        roleLabel(st.sp),
		})
	}
	return out
}

func HumanWater(w WaterWindow) string {
	if !w.Feasible {
		return "无共同水质区间"
	}
	return strings.TrimSpace(fmt.Sprintf("水温 %.1f–%.1f℃（建议 %.1f℃），pH %.1f–%.1f（建议 %.1f）",
		w.TempMin, w.TempMax, w.TargetTemp, w.PhMin, w.PhMax, w.TargetPh))
}
