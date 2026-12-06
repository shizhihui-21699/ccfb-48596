package advisor_test

import (
	"testing"

	"aquarium-advisor/internal/advisor"
	"aquarium-advisor/internal/catalog"
)

func tank120() advisor.Tank { return advisor.Tank{LengthCm: 120, WidthCm: 50, HeightCm: 60} }

func mediaStrong() []string { return []string{"cotton", "ceramic", "bacteria_house"} }

// wish 生成意向列表：第一个为最想要（star）。
func wish(ids ...string) []advisor.WishItem {
	out := make([]advisor.WishItem, 0, len(ids))
	for i, id := range ids {
		out = append(out, advisor.WishItem{SpeciesID: id, Star: i == 0})
	}
	return out
}

func findItem(t *testing.T, plan *advisor.PlanResult, id string) *advisor.StockItem {
	t.Helper()
	for i := range plan.Combo {
		if plan.Combo[i].Species.ID == id {
			return &plan.Combo[i]
		}
	}
	return nil
}

func findDropped(plan *advisor.PlanResult, id string) *advisor.DroppedItem {
	for i := range plan.Dropped {
		if plan.Dropped[i].Species.ID == id {
			return &plan.Dropped[i]
		}
	}
	return nil
}

// assertCommunityInvariants 校验最终组合满足全部硬规则。
func assertCommunityInvariants(t *testing.T, plan *advisor.PlanResult) {
	t.Helper()
	if !plan.OK {
		t.Fatalf("期望方案可行， blockers=%v", plan.Blockers)
	}
	sps := make([]catalog.Species, 0, len(plan.Combo))
	for _, it := range plan.Combo {
		s := it.Species
		sps = append(sps, s)
		if it.Count < advisor.MinCount(s) {
			t.Errorf("%s 条数 %d 低于群游/最小下限 %d", s.Name, it.Count, advisor.MinCount(s))
		}
	}
	w := advisor.IntersectWater(sps)
	if !w.Feasible {
		t.Errorf("组合水质交集不可行: %+v", w)
	}
	for i := 0; i < len(plan.Combo); i++ {
		for j := i + 1; j < len(plan.Combo); j++ {
			a, b := plan.Combo[i].Species, plan.Combo[j].Species
			if c, _ := advisor.WaterPairConflictForTest(a, b); c != "" {
				t.Errorf("组合内水质冲突: %s vs %s (%s)", a.Name, b.Name, c)
			}
			if _, _, _, ok := advisor.PredationConflict(a, b); ok {
				t.Errorf("组合内存在捕食冲突: %s vs %s", a.Name, b.Name)
			}
			if _, ok := advisor.FinNipConflict(a, b); ok {
				t.Errorf("组合内存在咬鳍冲突: %s vs %s", a.Name, b.Name)
			}
		}
	}
	if plan.Load.UsedCm > plan.Load.BudgetCm+0.2 {
		t.Errorf("成鱼负载超预算: used=%.1f budget=%.1f", plan.Load.UsedCm, plan.Load.BudgetCm)
	}
	if plan.Load.BottomUsedCm2 > plan.Load.BottomAreaCm2+1 {
		t.Errorf("缸底面积超用: used=%.0f area=%.0f", plan.Load.BottomUsedCm2, plan.Load.BottomAreaCm2)
	}
}

// 品种库规模与数据完整性（三四十种）。
func TestCatalogSizeAndIntegrity(t *testing.T) {
	n := len(catalog.SpeciesCatalog)
	if n < 30 || n > 45 {
		t.Fatalf("品种库数量 %d 不在三四十种范围", n)
	}
	ids := map[string]bool{}
	for _, s := range catalog.SpeciesCatalog {
		if ids[s.ID] {
			t.Fatalf("重复品种 ID: %s", s.ID)
		}
		ids[s.ID] = true
		if s.AdultLen <= 0 || s.TempMin >= s.TempMax || s.PhMin >= s.PhMax {
			t.Fatalf("品种 %s 基础参数非法", s.ID)
		}
		if s.SchoolMin > 0 && s.SchoolIdeal < s.SchoolMin {
			t.Fatalf("品种 %s 理想群规模小于下限", s.ID)
		}
		if s.BottomTerr && s.TerritoryAreaCm2 <= 0 {
			t.Fatalf("底栖领地鱼 %s 缺少领地面积", s.ID)
		}
	}
	if len(catalog.MediaCatalog) < 6 {
		t.Fatalf("滤材库过少: %d", len(catalog.MediaCatalog))
	}
}

// 水质交集规则：七彩与斑马水温无交集；红绿灯与宝莲灯有交集。
func TestWaterIntersection(t *testing.T) {
	discus, _ := catalog.SpeciesByID("discus")
	zebra, _ := catalog.SpeciesByID("zebra")
	if code, _ := advisor.WaterPairConflictForTest(discus, zebra); code != advisor.ReasonTemperature {
		t.Fatalf("七彩 vs 斑马应判水温冲突， got code=%q", code)
	}
	neon, _ := catalog.SpeciesByID("neon")
	cardinal, _ := catalog.SpeciesByID("cardinal")
	w := advisor.IntersectWater([]catalog.Species{neon, cardinal})
	if !w.Feasible || w.TempMin > w.TempMax {
		t.Fatalf("红绿灯+宝莲灯应有水质交集: %+v", w)
	}
}

// 最想要银龙，意向里有红绿灯/孔雀 → 捕食冲突淘汰小鱼，银龙与血鹦鹉保留。
func TestStarArowanaEatsSmallFish(t *testing.T) {
	req := advisor.PlanRequest{
		Tank:     tank120(),
		MediaIDs: mediaStrong(),
		Wishlist: wish("arowana", "neon", "guppy", "blood_parrot"),
	}
	plan, err := advisor.Plan(req)
	if err != nil {
		t.Fatal(err)
	}
	assertCommunityInvariants(t, plan)

	star := findItem(t, plan, "arowana")
	if star == nil || star.Count != 1 {
		t.Fatalf("最想要的银龙必须保留且仅 1 条, combo=%+v", plan.Combo)
	}
	if p := findDropped(plan, "neon"); p == nil || p.Code != advisor.ReasonPredation {
		t.Fatalf("红绿灯应因捕食被淘汰: %+v", plan.Dropped)
	}
	if p := findDropped(plan, "guppy"); p == nil || p.Code != advisor.ReasonPredation {
		t.Fatalf("孔雀鱼应因捕食被淘汰: %+v", plan.Dropped)
	}
	if p := findDropped(plan, "neon"); p.ConflictWithName != "银龙鱼" {
		t.Fatalf("淘汰原因应指向银龙, got %q", p.ConflictWithName)
	}
	parrot := findItem(t, plan, "blood_parrot")
	if parrot == nil || parrot.Count < 2 {
		t.Fatalf("血鹦鹉成鱼 18cm 口裂 3cm 不应被银龙吞食，应成对保留: %+v", plan.Combo)
	}
}

// 最想要地图：8cm 口裂能吞下 7cm 花椒鼠和 3.5cm 红绿灯。
func TestStarOscarEatsCory(t *testing.T) {
	req := advisor.PlanRequest{
		Tank:     advisor.Tank{LengthCm: 100, WidthCm: 45, HeightCm: 50},
		MediaIDs: []string{"ceramic", "bacteria_house"},
		Wishlist: wish("oscar", "neon", "cory", "blood_parrot"),
	}
	plan, err := advisor.Plan(req)
	if err != nil {
		t.Fatal(err)
	}
	assertCommunityInvariants(t, plan)
	if findItem(t, plan, "oscar") == nil {
		t.Fatal("地图(星)必须保留")
	}
	if p := findDropped(plan, "cory"); p == nil || p.Code != advisor.ReasonPredation {
		t.Fatalf("花椒鼠成鱼 7cm ≤ 地图口裂 8cm，应捕食淘汰: %+v", plan.Dropped)
	}
	if p := findDropped(plan, "neon"); p == nil || p.Code != advisor.ReasonPredation {
		t.Fatalf("红绿灯应捕食淘汰: %+v", plan.Dropped)
	}
	if findItem(t, plan, "blood_parrot") == nil {
		t.Fatal("血鹦鹉 18cm 超出地图口裂，应保留")
	}
}

// 水温冲突：星种七彩 + 斑马(低温) → 斑马因温度淘汰；荷兰凤凰(高温弱酸)保留。
func TestTemperatureConflictDropsZebra(t *testing.T) {
	req := advisor.PlanRequest{
		Tank:     tank120(),
		MediaIDs: []string{"ceramic"},
		Wishlist: wish("discus", "zebra", "ram"),
	}
	plan, err := advisor.Plan(req)
	if err != nil {
		t.Fatal(err)
	}
	assertCommunityInvariants(t, plan)
	if p := findDropped(plan, "zebra"); p == nil || p.Code != advisor.ReasonTemperature {
		t.Fatalf("斑马与七彩水温无交集应淘汰: %+v", plan.Dropped)
	}
	discus := findItem(t, plan, "discus")
	if discus == nil || discus.Count < 4 {
		t.Fatalf("七彩群养下限 4 条必须满足: %+v", plan.Combo)
	}
	if findItem(t, plan, "ram") == nil {
		t.Fatal("荷兰凤凰与七彩水质兼容应保留")
	}
	if plan.Water.TempMin < 28 {
		t.Fatalf("最终共同水温下限应 ≥28, got %+v", plan.Water)
	}
}

// 小缸 + 弱滤材 + 大群下限：负载裁剪到只剩最想要的红绿灯(10 条)，鼠鱼/胡子被裁。
func TestSmallTankLoadTrimmingByAdultLength(t *testing.T) {
	req := advisor.PlanRequest{
		Tank:     advisor.Tank{LengthCm: 60, WidthCm: 30, HeightCm: 36}, // 64.8L
		MediaIDs: []string{"cotton"},                                    // 系数 0.55 → 预算约 35.6cm
		Wishlist: wish("neon", "cory", "bristlenose"),
	}
	plan, err := advisor.Plan(req)
	if err != nil {
		t.Fatal(err)
	}
	assertCommunityInvariants(t, plan)
	if len(plan.Combo) != 1 || plan.Combo[0].Species.ID != "neon" {
		t.Fatalf("负载不足时应只保留星种红绿灯, got %+v", plan.Combo)
	}
	if plan.Combo[0].Count != 10 {
		t.Fatalf("红绿灯在预算内应补到理想群 10 条, got %d", plan.Combo[0].Count)
	}
	if p := findDropped(plan, "cory"); p == nil || p.Code != advisor.ReasonLoad {
		t.Fatalf("花椒鼠应因成鱼负载被裁剪: %+v", plan.Dropped)
	}
	if p := findDropped(plan, "bristlenose"); p == nil || p.Code != advisor.ReasonLoad {
		t.Fatalf("黄金胡子应因负载被裁剪: %+v", plan.Dropped)
	}
	// 关键：负载按成鱼体长。花椒鼠成鱼 7cm × 6 条 = 42cm，而非幼鱼尺寸。
	for _, d := range plan.Dropped {
		if d.Code == advisor.ReasonLoad && !contains(d.Reason, "成鱼") {
			t.Fatalf("负载淘汰说明应强调成鱼体长: %s", d.Reason)
		}
	}
}

// 缸底面积规则：80×40 缸底 3200cm²，豹纹清道夫单条领地 4000cm² → 面积淘汰。
func TestBottomAreaTerritory(t *testing.T) {
	req := advisor.PlanRequest{
		Tank:     advisor.Tank{LengthCm: 80, WidthCm: 40, HeightCm: 40},
		MediaIDs: []string{"ceramic", "bacteria_house"},
		Wishlist: wish("bristlenose", "common_pleco"),
	}
	plan, err := advisor.Plan(req)
	if err != nil {
		t.Fatal(err)
	}
	assertCommunityInvariants(t, plan)
	if p := findDropped(plan, "common_pleco"); p == nil || p.Code != advisor.ReasonArea {
		t.Fatalf("豹纹清道夫领地 4000>缸底 3200 应按面积淘汰: %+v", plan.Dropped)
	}
	bn := findItem(t, plan, "bristlenose")
	if bn == nil || bn.Count != 1 {
		t.Fatalf("黄金胡子应保留 1 条: %+v", plan.Combo)
	}
	if plan.Load.BottomUsedCm2 > plan.Load.BottomAreaCm2 {
		t.Fatal("底面积超用")
	}
}

// 咬鳍规则：星种斗鱼(长鳍单养) + 虎皮(咬鳍群游) → 虎皮淘汰。
func TestFinNipBettaTigerBarb(t *testing.T) {
	req := advisor.PlanRequest{
		Tank:     advisor.Tank{LengthCm: 60, WidthCm: 30, HeightCm: 36},
		MediaIDs: []string{"ceramic"},
		Wishlist: wish("betta", "tiger_barb", "guppy"),
	}
	plan, err := advisor.Plan(req)
	if err != nil {
		t.Fatal(err)
	}
	assertCommunityInvariants(t, plan)
	if p := findDropped(plan, "tiger_barb"); p == nil || p.Code != advisor.ReasonFinNip {
		t.Fatalf("虎皮咬鳍 vs 斗鱼长鳍应淘汰虎皮: %+v", plan.Dropped)
	}
	if b := findItem(t, plan, "betta"); b == nil || b.Count != 1 {
		t.Fatalf("斗鱼为星种且 MaxCount=1, 应保留 1 条: %+v", plan.Combo)
	}
	if findItem(t, plan, "guppy") == nil {
		t.Fatal("孔雀鱼与斗鱼无冲突应保留")
	}
}

// 缸长硬约束：60cm 缸养银龙(需 ≥112cm) → OK=false 且给出 blocker。
func TestStarGeometryBlocker(t *testing.T) {
	req := advisor.PlanRequest{
		Tank:     advisor.Tank{LengthCm: 60, WidthCm: 30, HeightCm: 36},
		MediaIDs: mediaStrong(),
		Wishlist: wish("arowana"),
	}
	plan, err := advisor.Plan(req)
	if err != nil {
		t.Fatal(err)
	}
	if plan.OK {
		t.Fatal("缸长不足以容纳银龙应判定不可行")
	}
	if len(plan.Blockers) == 0 {
		t.Fatal("应给出阻断原因")
	}
}

// 星种群游下限都放不下：40cm 小缸 + 仅过滤棉，星种红鼻剪刀(10 条×5cm) → 不可行。
func TestStarSchoolMinimumOverBudget(t *testing.T) {
	req := advisor.PlanRequest{
		Tank:     advisor.Tank{LengthCm: 40, WidthCm: 25, HeightCm: 30}, // 30L
		MediaIDs: []string{"cotton"},                                    // 0.55 → 16.5cm 预算
		Wishlist: wish("rummy_nose"),                                    // 下限 10 × 5 = 50cm
	}
	plan, err := advisor.Plan(req)
	if err != nil {
		t.Fatal(err)
	}
	if plan.OK {
		t.Fatalf("星种群下限负载超预算应不可行, combo=%+v", plan.Combo)
	}
	if len(plan.Blockers) == 0 {
		t.Fatal("应说明负载阻断")
	}
}

// 输入校验。
func TestValidation(t *testing.T) {
	if _, err := advisor.Plan(advisor.PlanRequest{Tank: advisor.Tank{1, 2, 3}, Wishlist: nil}); err == nil {
		t.Fatal("空意向应报错")
	}
	if _, err := advisor.Plan(advisor.PlanRequest{
		Tank: advisor.Tank{10, 10, 10}, Wishlist: wish("not_a_fish"),
	}); err == nil {
		t.Fatal("未知品种应报错")
	}
	if _, err := advisor.Plan(advisor.PlanRequest{
		Tank: advisor.Tank{10, 10, 10}, MediaIDs: []string{"nope"}, Wishlist: wish("neon"),
	}); err == nil {
		t.Fatal("未知滤材应报错")
	}
	if _, err := advisor.Plan(advisor.PlanRequest{
		Tank: advisor.Tank{0, 30, 30}, Wishlist: wish("neon"),
	}); err == nil {
		t.Fatal("尺寸为 0 应报错")
	}
}

// 经典社区场景：所有意向兼容，组合满足全部不变量，且推荐品种同样兼容且不超剩余预算。
func TestHappyCommunityAndRecommendations(t *testing.T) {
	req := advisor.PlanRequest{
		Tank:     tank120(),
		MediaIDs: mediaStrong(),
		Wishlist: wish("neon", "cardinal", "cherry_barb", "cory", "bristlenose", "angelfish"),
	}
	plan, err := advisor.Plan(req)
	if err != nil {
		t.Fatal(err)
	}
	assertCommunityInvariants(t, plan)
	if len(plan.Combo) != 6 {
		t.Fatalf("6 个兼容意向应全部保留, got %d: %+v", len(plan.Combo), plan.Dropped)
	}
	if len(plan.Recommendations) == 0 {
		t.Fatal("应给出兼容推荐")
	}
	recLoad, recArea := 0.0, 0.0
	for _, r := range plan.Recommendations {
		// 推荐不得与组合内任何品种冲突。
		for _, it := range plan.Combo {
			if _, _, _, ok := advisor.PredationConflict(it.Species, r.Species); ok {
				t.Errorf("推荐 %s 与组合 %s 捕食冲突", r.Species.Name, it.Species.Name)
			}
			if _, ok := advisor.FinNipConflict(it.Species, r.Species); ok {
				t.Errorf("推荐 %s 与组合 %s 咬鳍冲突", r.Species.Name, it.Species.Name)
			}
		}
		if r.Count < advisor.MinCount(r.Species) {
			t.Errorf("推荐 %s 条数低于下限", r.Species.Name)
		}
		recLoad += r.LoadCm
		recArea += r.AreaCm2
	}
	if plan.Load.UsedCm+recLoad > plan.Load.BudgetCm+0.5 {
		t.Errorf("推荐负载 %.1f + 组合 %.1f 超预算 %.1f", recLoad, plan.Load.UsedCm, plan.Load.BudgetCm)
	}
	if plan.Load.BottomUsedCm2+recArea > plan.Load.BottomAreaCm2+1 {
		t.Errorf("推荐底面积超用")
	}
}

// 决策叙事必须说明星种优先。
func TestDecisionNarrativeMentionsStar(t *testing.T) {
	req := advisor.PlanRequest{
		Tank:     tank120(),
		MediaIDs: mediaStrong(),
		Wishlist: wish("arowana", "neon"),
	}
	plan, err := advisor.Plan(req)
	if err != nil {
		t.Fatal(err)
	}
	joined := ""
	for _, d := range plan.Decisions {
		joined += d + "\n"
	}
	if !contains(joined, "银龙鱼") || !contains(joined, "优先") {
		t.Fatalf("决策说明应解释星种优先留谁: %s", joined)
	}
	if plan.Policy == "" {
		t.Fatal("应返回统一决策规则说明")
	}
}

func contains(s, sub string) bool {
	return len(s) >= len(sub) && (indexOf(s, sub) >= 0)
}

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}
