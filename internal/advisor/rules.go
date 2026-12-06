package advisor

import (
	"fmt"
	"math"

	"aquarium-advisor/internal/catalog"
)

// 冲突原因码，前端据此渲染中文说明。
const (
	ReasonTemperature = "temperature" // 水温区间无交集
	ReasonPH          = "ph"          // pH 区间无交集
	ReasonPredation   = "predation"   // 成鱼口裂可吞下对方
	ReasonFinNip      = "fin_nip"     // 咬鳍鱼 vs 长鳍鱼
	ReasonLoad        = "load"        // 成鱼体长负载预算不足
	ReasonArea        = "area"        // 底栖领地面积不足
	ReasonGeometry    = "geometry"    // 缸长不足以容纳成鱼巡游
	ReasonStarBlocked = "star_blocked"
)

// Tank 是顾客填写的鱼缸尺寸(cm)。
type Tank struct {
	LengthCm float64 `json:"lengthCm"`
	WidthCm  float64 `json:"widthCm"`
	HeightCm float64 `json:"heightCm"`
}

// VolumeL 水体体积(升)，按满水估算：长×宽×高 / 1000。
func (t Tank) VolumeL() float64 { return t.LengthCm * t.WidthCm * t.HeightCm / 1000 }

// BottomAreaCm2 缸底面积(cm²)，用于底栖领地鱼容量。
func (t Tank) BottomAreaCm2() float64 { return t.LengthCm * t.WidthCm }

// round1 保留一位小数，避免浮点噪音。
func round1(v float64) float64 { return math.Round(v*10) / 10 }

func round2(v float64) float64 { return math.Round(v*100) / 100 }

// WaterWindow 是一个品种集合共同可行的水质区间（各品种区间的交集）。
type WaterWindow struct {
	TempMin     float64 `json:"tempMin"` // 共同水温下限 = max(各下限)
	TempMax     float64 `json:"tempMax"` // 共同水温上限 = min(各上限)
	PhMin       float64 `json:"phMin"`
	PhMax       float64 `json:"phMax"`
	TempOverlap float64 `json:"tempOverlap"` // 交集宽度 ℃
	PhOverlap   float64 `json:"phOverlap"`   // 交集宽度 pH
	TargetTemp  float64 `json:"targetTemp"`  // 建议设定水温(中点, 0.5 取整)
	TargetPh    float64 `json:"targetPh"`    // 建议 pH(0.1 取整)
	Feasible    bool    `json:"feasible"`
	Narrow      bool    `json:"narrow"` // 交集过窄，需提示
}

// IntersectWater 计算一组品种的水质交集。空集合返回零值且 Feasible=false。
func IntersectWater(species []catalog.Species) WaterWindow {
	if len(species) == 0 {
		return WaterWindow{}
	}
	w := WaterWindow{
		TempMin: species[0].TempMin, TempMax: species[0].TempMax,
		PhMin: species[0].PhMin, PhMax: species[0].PhMax,
	}
	for _, s := range species[1:] {
		w.TempMin = math.Max(w.TempMin, s.TempMin)
		w.TempMax = math.Min(w.TempMax, s.TempMax)
		w.PhMin = math.Max(w.PhMin, s.PhMin)
		w.PhMax = math.Min(w.PhMax, s.PhMax)
	}
	w.TempOverlap = round1(math.Max(0, w.TempMax-w.TempMin))
	w.PhOverlap = round2(math.Max(0, w.PhMax-w.PhMin))
	w.Feasible = w.TempMin <= w.TempMax+1e-9 && w.PhMin <= w.PhMax+1e-9
	if w.Feasible {
		// 目标温度按 0.5℃ 取整，pH 按 0.1 取整，便于店员设缸。
		w.TargetTemp = math.Round(((w.TempMin+w.TempMax)/2)*2) / 2
		w.TargetPh = math.Round(((w.PhMin+w.PhMax)/2)*10) / 10
		w.Narrow = w.TempOverlap < 1 || w.PhOverlap < 0.4
		w.TempMin, w.TempMax = round1(w.TempMin), round1(w.TempMax)
		w.PhMin, w.PhMax = round2(w.PhMin), round2(w.PhMax)
	}
	return w
}

// waterPairConflict 返回两个品种水质两两冲突的原因码与说明；无冲突返回空串。
func waterPairConflict(a, b catalog.Species) (code, detail string) {
	if a.TempMax < b.TempMin || b.TempMax < a.TempMin {
		return ReasonTemperature, fmt.Sprintf(
			"水温区间无交集：%s 适宜 %.0f–%.0f℃，%s 适宜 %.0f–%.0f℃",
			a.Name, a.TempMin, a.TempMax, b.Name, b.TempMin, b.TempMax)
	}
	if a.PhMax < b.PhMin || b.PhMax < a.PhMin {
		return ReasonPH, fmt.Sprintf(
			"pH 区间无交集：%s 适宜 pH %.1f–%.1f，%s 适宜 pH %.1f–%.1f",
			a.Name, a.PhMin, a.PhMax, b.Name, b.PhMin, b.PhMax)
	}
	return "", ""
}

// PredationConflict 判断二者是否构成捕食关系。
// 返回捕食者、猎物与说明；不构成返回 ok=false。
// 规则：捕食者【成鱼口裂可吞最大体长】 >= 猎物【成鱼体长】即判定可吞食。
func PredationConflict(a, b catalog.Species) (predator, prey catalog.Species, detail string, ok bool) {
	if a.GapePreyCm > 0 && a.GapePreyCm >= b.AdultLen {
		return a, b, fmt.Sprintf("%s 成鱼口裂可吞约 %.0fcm 内的鱼，而 %s 成鱼仅 %.1fcm，会被吞食",
			a.Name, a.GapePreyCm, b.Name, b.AdultLen), true
	}
	if b.GapePreyCm > 0 && b.GapePreyCm >= a.AdultLen {
		return b, a, fmt.Sprintf("%s 成鱼口裂可吞约 %.0fcm 内的鱼，而 %s 成鱼仅 %.1fcm，会被吞食",
			b.Name, b.GapePreyCm, a.Name, a.AdultLen), true
	}
	return catalog.Species{}, catalog.Species{}, "", false
}

// FinNipConflict 判断咬鳍/长鳍冲突。
func FinNipConflict(a, b catalog.Species) (detail string, ok bool) {
	switch {
	case a.FinNip && b.LongFins:
		return fmt.Sprintf("%s 有咬鳍习性，%s 长鳍大尾，混养会被追咬鳍条", a.Name, b.Name), true
	case b.FinNip && a.LongFins:
		return fmt.Sprintf("%s 有咬鳍习性，%s 长鳍大尾，混养会被追咬鳍条", b.Name, a.Name), true
	}
	return "", false
}

// GeometryOK 检查缸长是否满足成鱼巡游空间（按品种系数）。
func GeometryOK(s catalog.Species, tank Tank) (required float64, ok bool) {
	factor := s.TankLenFactor
	if factor <= 0 {
		factor = 1
	}
	required = round1(s.AdultLen * factor)
	return required, tank.LengthCm+1e-9 >= required
}

// MinCount 该品种在规划中必须保证的最少条数（群游下限，否则 1 条）。
func MinCount(s catalog.Species) int {
	if s.SchoolMin > 0 {
		return s.SchoolMin
	}
	return 1
}

// TargetCount 引擎推荐的目标条数（理想群规模 / 成对 / 单养上限）。
func TargetCount(s catalog.Species) int {
	if s.MaxCount > 0 {
		return s.MaxCount
	}
	if s.SchoolIdeal > 0 {
		return s.SchoolIdeal
	}
	if s.SchoolMin > 0 {
		return s.SchoolMin
	}
	if s.PairPreferred {
		return 2
	}
	return 1
}

// FilterReport 滤材对负载系数的估算结果。
type FilterReport struct {
	Selected    []catalog.Media `json:"selected"`
	Factor      float64         `json:"factor"`   // 有效密度系数 cm(成鱼)/L
	BioCount    int             `json:"bioCount"` // 生化滤材数量
	HasBioMedia bool            `json:"hasBioMedia"`
	HasCoral    bool            `json:"hasCoral"` // 含珊瑚骨(pH 抬升)
	Label       string          `json:"label"`
	Warning     string          `json:"warning,omitempty"`
}

// EvaluateFilter 根据所选滤材估算生化承载系数。
// 模型：取所选滤材中最高的单项系数为基准；每多一种生化滤材 +0.06 协同，上限 1.35。
// 未选任何滤材按 0.5 保守估算；只有物理/化学滤材按 0.6 并提示缺生化滤材。
func EvaluateFilter(ids []string) FilterReport {
	rep := FilterReport{Factor: 0.5, Label: "未选择滤材（按最弱过滤估算）"}
	if len(ids) == 0 {
		rep.Warning = "顾客未选择滤材，已按最弱过滤（0.5cm/L）保守估算负载；建议至少配置生化滤材。"
		return rep
	}
	var selected []catalog.Media
	base := 0.0
	for _, id := range ids {
		m, ok := catalog.MediaByID(id)
		if !ok {
			continue
		}
		selected = append(selected, m)
		if m.BioFactor > base {
			base = m.BioFactor
		}
		if m.Kind == "biological" {
			rep.BioCount++
		}
		if m.ID == "coral" {
			rep.HasCoral = true
		}
	}
	rep.Selected = selected
	rep.HasBioMedia = rep.BioCount > 0
	if base == 0 {
		base = 0.5
	}
	factor := base + 0.06*float64(maxInt(rep.BioCount-1, 0))
	rep.Factor = math.Min(1.35, round2(factor))
	names := ""
	for i, m := range selected {
		if i > 0 {
			names += "、"
		}
		names += m.Name
	}
	rep.Label = fmt.Sprintf("%s（生化系数 %.2f cm/L）", names, rep.Factor)
	if !rep.HasBioMedia {
		rep.Warning = "所选滤材缺少生化滤材（如陶瓷环/细菌屋/生化棉），硝化系统薄弱，已按低承载估算。"
	}
	return rep
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
