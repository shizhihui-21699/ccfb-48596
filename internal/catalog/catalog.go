// Package catalog 定义水族配鱼顾问的品种库与滤材库。
// 所有数据均为常见观赏鱼的经验区间，用于混养规划引擎；
// 体长一律指【成鱼体长】，负载计算不使用购买时的幼鱼体长。
package catalog

// Species 是一个观赏鱼品种的全部规划参数。
type Species struct {
	ID    string `json:"id"`
	Name  string `json:"name"` // 中文名
	Latin string `json:"latin"`

	Group string `json:"group"` // 类群：群游灯鱼 / 卵胎生鳉 / 迷鳃鱼 / 慈鲷 / 鲶形目 / 鲤科 / 大型掠食
	Zone  string `json:"zone"`  // 主要水层：top / mid / bottom

	AdultLen float64 `json:"adultLengthCm"` // 成鱼体长(cm)——负载唯一采用的体长

	TempMin float64 `json:"tempMin"` // 适宜水温下限 ℃
	TempMax float64 `json:"tempMax"` // 适宜水温上限 ℃
	PhMin   float64 `json:"phMin"`   // 适宜 pH 下限
	PhMax   float64 `json:"phMax"`   // 适宜 pH 上限

	// GapePreyCm 表示成鱼口裂能够整吞的猎物最大体长(cm)。
	// 若 GapePreyCm >= 另一品种成鱼体长，则二者构成捕食冲突。
	GapePreyCm float64 `json:"gapePreyCm"`

	Temperament string `json:"temperament"` // peaceful / mild / semi / aggressive / predator

	// SchoolMin 群游(或社会性)鱼种的最少同缸条数；低于该值会紧张或变凶。
	// 0 表示可以单养。SchoolIdeal 是推荐的理想群规模。
	SchoolMin   int `json:"schoolMin"`
	SchoolIdeal int `json:"schoolIdeal"`

	FinNip     bool `json:"finNip"`            // 有咬鳍习性(虎皮、潜水艇等)
	LongFins   bool `json:"longFins"`          // 长鳍/大尾品种，易被 bite
	BottomTerr bool `json:"bottomTerritorial"` // 护领地的底栖鱼，容量按缸底面积算
	// TerritoryAreaCm2 单条底栖领地鱼所需的缸底面积(cm²)
	TerritoryAreaCm2 float64 `json:"territoryAreaCm2"`

	MaxCount      int     `json:"maxCount"`      // 全缸该种上限(0=不限)，用于斗鱼/罗汉等
	PairPreferred bool    `json:"pairPreferred"` // 推荐成对
	TankLenFactor float64 `json:"tankLenFactor"` // 所需缸长 = 成鱼体长 * 该系数(游动空间)
	MinHeightCm   float64 `json:"minHeightCm"`   // 建议缸高(0=无特殊要求)，仅作提示

	Difficulty int      `json:"difficulty"` // 1 易 / 2 中 / 3 难
	Tags       []string `json:"tags"`
	Note       string   `json:"note"`
}

// Media 是一种滤材及其生化能力与水质倾向。
type Media struct {
	ID        string  `json:"id"`
	Name      string  `json:"name"`
	Kind      string  `json:"kind"`      // physical 物理 / biological 生化 / chemical 化学
	BioFactor float64 `json:"bioFactor"` // 该滤材单独支撑时的密度系数(cm 成鱼 / L 水)
	PhEffect  string  `json:"phEffect"`  // none / raise / stable
	Desc      string  `json:"desc"`
}

// MediaCatalog 滤材库。
var MediaCatalog = []Media{
	{ID: "cotton", Name: "过滤棉/羊绒棉", Kind: "physical", BioFactor: 0.55, PhEffect: "none",
		Desc: "物理过滤为主，拦截残饵粪便；几乎不培养硝化菌，单用负载能力低。"},
	{ID: "sponge", Name: "生化棉", Kind: "biological", BioFactor: 0.80, PhEffect: "stable",
		Desc: "兼具物理与生化过滤，孔隙适合硝化菌附着，常见于内置/上滤。"},
	{ID: "ceramic", Name: "陶瓷环/玻璃环", Kind: "biological", BioFactor: 1.00, PhEffect: "stable",
		Desc: "经典生化滤材，多孔结构培养硝化菌，稳定承载 1cm 鱼/L 左右。"},
	{ID: "bacteria_house", Name: "细菌屋/纳米柱", Kind: "biological", BioFactor: 1.15, PhEffect: "stable",
		Desc: "大孔隙生化滤材，培菌面积大，是较强的主力生化滤材。"},
	{ID: "lava", Name: "火山石", Kind: "biological", BioFactor: 0.95, PhEffect: "stable",
		Desc: "天然多孔、轻质，培菌同时可稳定水质，对 pH 影响小。"},
	{ID: "maifan", Name: "麦饭石", Kind: "biological", BioFactor: 0.90, PhEffect: "stable",
		Desc: "吸附有害物质并缓释矿物质，有助稳定 pH 与硬度。"},
	{ID: "coral", Name: "珊瑚骨/珊瑚砂", Kind: "biological", BioFactor: 0.85, PhEffect: "raise",
		Desc: "含钙量高，会缓慢抬升 pH 与硬度，适合三湖/花鳉等喜碱鱼，不适合弱酸品种。"},
	{ID: "carbon", Name: "活性炭", Kind: "chemical", BioFactor: 0.60, PhEffect: "none",
		Desc: "化学吸附除色除味，不培菌；通常定期更换，不能替代生化滤材。"},
}

// SpeciesCatalog 品种库（40 种，覆盖灯鱼、鳉鱼、迷鳃、慈鲷、底栖、大型掠食与冷水鱼）。
// 顺序即推荐排序的兜底顺序（常见度在前）。
var SpeciesCatalog = []Species{
	// —— 小型群游灯鱼 / 鲤科 ——
	{
		ID: "neon", Name: "红绿灯", Latin: "Paracheirodon innesi", Group: "群游灯鱼", Zone: "mid",
		AdultLen: 3.5, TempMin: 22, TempMax: 26, PhMin: 6.0, PhMax: 7.2, GapePreyCm: 0.7,
		Temperament: "peaceful", SchoolMin: 8, SchoolIdeal: 10,
		TankLenFactor: 1.0, Difficulty: 1, Tags: []string{"群游", "温和", "经典入门"},
		Note: "最经典的群游灯鱼，数量越少越紧张；喜弱酸老水，避免与大型鱼混养。",
	},
	{
		ID: "cardinal", Name: "宝莲灯", Latin: "Paracheirodon axelrodi", Group: "群游灯鱼", Zone: "mid",
		AdultLen: 5.0, TempMin: 23, TempMax: 27, PhMin: 5.5, PhMax: 7.0, GapePreyCm: 0.9,
		Temperament: "peaceful", SchoolMin: 8, SchoolIdeal: 10,
		TankLenFactor: 1.0, Difficulty: 2, Tags: []string{"群游", "温和", "喜弱酸"},
		Note: "比红绿灯更艳丽也更娇，需要稳定的弱酸水质与群养。",
	},
	{
		ID: "zebra", Name: "斑马鱼", Latin: "Danio rerio", Group: "群游鲤科", Zone: "top",
		AdultLen: 4.5, TempMin: 18, TempMax: 26, PhMin: 6.5, PhMax: 7.5, GapePreyCm: 0.8,
		Temperament: "peaceful", SchoolMin: 8, SchoolIdeal: 10,
		TankLenFactor: 1.2, Difficulty: 1, Tags: []string{"群游", "活泼", "耐低温"},
		Note: "活泼上层鱼，耐受温度宽、皮实；游动快，适合与温和中层鱼混养。",
	},
	{
		ID: "tiger_barb", Name: "虎皮鱼", Latin: "Puntigrus tetrazona", Group: "群游鲤科", Zone: "mid",
		AdultLen: 6.0, TempMin: 22, TempMax: 27, PhMin: 6.5, PhMax: 7.5, GapePreyCm: 1.0,
		Temperament: "semi", SchoolMin: 6, SchoolIdeal: 8, FinNip: true,
		TankLenFactor: 1.2, Difficulty: 1, Tags: []string{"群游", "咬鳍", "数量少变凶"},
		Note: "群游时好看，但少于 6 条会因紧张而追逐咬鳍，尤其攻击神仙、斗鱼等长鳍鱼。",
	},
	{
		ID: "black_skirt", Name: "黑裙鱼", Latin: "Gymnocorymbus ternetzi", Group: "群游灯鱼", Zone: "mid",
		AdultLen: 6.0, TempMin: 22, TempMax: 28, PhMin: 6.5, PhMax: 7.5, GapePreyCm: 1.0,
		Temperament: "peaceful", SchoolMin: 6, SchoolIdeal: 8,
		TankLenFactor: 1.0, Difficulty: 1, Tags: []string{"群游", "温和"},
		Note: "黑银色裙鳍，群养效果好；偶尔追咬，不宜与极慢长鳍鱼同缸。",
	},
	{
		ID: "rummy_nose", Name: "红鼻剪刀", Latin: "Hemigrammus rhodostomus", Group: "群游灯鱼", Zone: "mid",
		AdultLen: 5.0, TempMin: 24, TempMax: 28, PhMin: 6.0, PhMax: 7.0, GapePreyCm: 0.9,
		Temperament: "peaceful", SchoolMin: 10, SchoolIdeal: 12,
		TankLenFactor: 1.0, Difficulty: 2, Tags: []string{"群游", "喜高温弱酸"},
		Note: "群游阵列最整齐的灯鱼之一，对水质波动敏感，建议 10 条以上。",
	},
	{
		ID: "harlequin", Name: "三角灯", Latin: "Trigonostigma heteromorpha", Group: "群游灯鱼", Zone: "mid",
		AdultLen: 4.5, TempMin: 23, TempMax: 27, PhMin: 6.0, PhMax: 7.5, GapePreyCm: 0.8,
		Temperament: "peaceful", SchoolMin: 8, SchoolIdeal: 10,
		TankLenFactor: 1.0, Difficulty: 1, Tags: []string{"群游", "温和"},
		Note: "体侧三角黑斑，性格温和，适合草缸群游。",
	},
	{
		ID: "white_cloud", Name: "白云金丝", Latin: "Tanichthys albonubes", Group: "群游鲤科", Zone: "top",
		AdultLen: 4.0, TempMin: 18, TempMax: 24, PhMin: 6.5, PhMax: 7.5, GapePreyCm: 0.7,
		Temperament: "peaceful", SchoolMin: 8, SchoolIdeal: 10,
		TankLenFactor: 1.0, Difficulty: 1, Tags: []string{"群游", "耐低温", "国产"},
		Note: "中国原生小型鱼，无加热也能过冬；怕高温，不宜与七彩等高温鱼混养。",
	},
	{
		ID: "cherry_barb", Name: "樱桃灯", Latin: "Puntius titteya", Group: "群游鲤科", Zone: "mid",
		AdultLen: 5.0, TempMin: 24, TempMax: 27, PhMin: 6.5, PhMax: 7.5, GapePreyCm: 0.9,
		Temperament: "peaceful", SchoolMin: 6, SchoolIdeal: 8,
		TankLenFactor: 1.0, Difficulty: 1, Tags: []string{"群游", "温和", "发色红"},
		Note: "雄鱼发色樱桃红，性格温顺，适合草缸与灯鱼混养。",
	},
	// —— 卵胎生鳉（花鳉）——
	{
		ID: "guppy", Name: "孔雀鱼", Latin: "Poecilia reticulata", Group: "卵胎生鳉", Zone: "top",
		AdultLen: 5.0, TempMin: 22, TempMax: 28, PhMin: 6.8, PhMax: 7.8, GapePreyCm: 0.8,
		Temperament: "peaceful", SchoolMin: 5, SchoolIdeal: 8, LongFins: true,
		TankLenFactor: 1.0, Difficulty: 1, Tags: []string{"胎生", "大尾", "易繁殖"},
		Note: "尾鳍宽大易被咬鳍鱼攻击，也是大型鱼的活饵尺寸；繁殖极快需控数量。",
	},
	{
		ID: "platy", Name: "月光鱼", Latin: "Xiphophorus maculatus", Group: "卵胎生鳉", Zone: "mid",
		AdultLen: 6.0, TempMin: 22, TempMax: 28, PhMin: 7.0, PhMax: 8.0, GapePreyCm: 1.0,
		Temperament: "peaceful", SchoolMin: 3, SchoolIdeal: 6,
		TankLenFactor: 1.0, Difficulty: 1, Tags: []string{"胎生", "温和", "喜偏碱"},
		Note: "皮实温和的花鳉，喜欢偏硬弱碱水，与玛丽、剑尾同属好搭。",
	},
	{
		ID: "molly", Name: "黑玛丽", Latin: "Poecilia sphenops", Group: "卵胎生鳉", Zone: "mid",
		AdultLen: 7.0, TempMin: 24, TempMax: 28, PhMin: 7.2, PhMax: 8.2, GapePreyCm: 1.2,
		Temperament: "peaceful", SchoolMin: 3, SchoolIdeal: 5,
		TankLenFactor: 1.0, Difficulty: 1, Tags: []string{"胎生", "喜硬碱水", "吃油膜"},
		Note: "喜欢偏硬碱性水，适量加盐状态更好；刮食藻类与水面油膜。",
	},
	{
		ID: "swordtail", Name: "剑尾鱼", Latin: "Xiphophorus helleri", Group: "卵胎生鳉", Zone: "mid",
		AdultLen: 10.0, TempMin: 22, TempMax: 28, PhMin: 7.0, PhMax: 8.2, GapePreyCm: 1.5,
		Temperament: "mild", SchoolMin: 3, SchoolIdeal: 5,
		TankLenFactor: 1.2, Difficulty: 1, Tags: []string{"胎生", "雄鱼有剑尾"},
		Note: "雄鱼尾下延如剑，追鱼活跃；建议一雄多雌，避免单雄追逐过度。",
	},
	// —— 迷鳃鱼 ——
	{
		ID: "betta", Name: "泰国斗鱼", Latin: "Betta splendens", Group: "迷鳃鱼", Zone: "mid",
		AdultLen: 7.0, TempMin: 24, TempMax: 28, PhMin: 6.5, PhMax: 7.5, GapePreyCm: 1.2,
		Temperament: "aggressive", MaxCount: 1, LongFins: true,
		TankLenFactor: 1.0, MinHeightCm: 20, Difficulty: 1, Tags: []string{"雄鱼单养", "长鳍", "迷鳃"},
		Note: "雄鱼间必斗，全缸只放 1 尾；长鳍易被虎皮等咬，也不宜与强掠食鱼同缸。",
	},
	{
		ID: "blue_gourami", Name: "蓝曼龙", Latin: "Trichopodus trichopterus", Group: "迷鳃鱼", Zone: "mid",
		AdultLen: 12.0, TempMin: 24, TempMax: 28, PhMin: 6.0, PhMax: 7.5, GapePreyCm: 2.5,
		Temperament: "semi", LongFins: true,
		TankLenFactor: 1.2, Difficulty: 1, Tags: []string{"迷鳃", "丝鳍", "成鱼偏凶"},
		Note: "皮实迷鳃，成鱼有领地性，可能吞食小鱼苗、追逐慢鱼。",
	},
	{
		ID: "pearl_gourami", Name: "珍珠马甲", Latin: "Trichopodus leerii", Group: "迷鳃鱼", Zone: "mid",
		AdultLen: 12.0, TempMin: 24, TempMax: 28, PhMin: 6.5, PhMax: 8.0, GapePreyCm: 2.5,
		Temperament: "peaceful", PairPreferred: true, LongFins: true,
		TankLenFactor: 1.2, Difficulty: 2, Tags: []string{"迷鳃", "温和", "丝鳍"},
		Note: "体表珠点华丽、性格温和，建议成对；怕咬鳍鱼与强光。",
	},
	{
		ID: "dwarf_gourami", Name: "丽丽鱼", Latin: "Trichogaster lalius", Group: "迷鳃鱼", Zone: "mid",
		AdultLen: 6.0, TempMin: 23, TempMax: 28, PhMin: 6.0, PhMax: 7.5, GapePreyCm: 1.2,
		Temperament: "peaceful", PairPreferred: true, LongFins: true,
		TankLenFactor: 1.0, Difficulty: 2, Tags: []string{"迷鳃", "小型温和"},
		Note: "小型迷鳃，体色艳丽但胆小，需要水草躲避，忌与凶鱼混养。",
	},
	// —— 慈鲷（中大型 / 短鲷）——
	{
		ID: "angelfish", Name: "神仙鱼", Latin: "Pterophyllum scalare", Group: "慈鲷", Zone: "mid",
		AdultLen: 13.0, TempMin: 24, TempMax: 28, PhMin: 6.0, PhMax: 7.5, GapePreyCm: 3.2,
		Temperament: "mild", PairPreferred: true, LongFins: true,
		TankLenFactor: 1.2, MinHeightCm: 40, Difficulty: 2, Tags: []string{"高身", "长鳍", "需高缸"},
		Note: "体态高、鳍长，建议缸高 ≥40cm 并成对；成鱼嘴不小，极小灯鱼有风险。",
	},
	{
		ID: "discus", Name: "七彩神仙", Latin: "Symphysodon aequifasciatus", Group: "慈鲷", Zone: "mid",
		AdultLen: 15.0, TempMin: 28, TempMax: 32, PhMin: 6.0, PhMax: 6.8, GapePreyCm: 2.5,
		Temperament: "peaceful", SchoolMin: 4, SchoolIdeal: 6,
		TankLenFactor: 1.2, MinHeightCm: 45, Difficulty: 3, Tags: []string{"高温", "弱酸", "群养", "高难度"},
		Note: "高温弱酸、要求水质稳定，建议 4–6 尾群养；与低温灯鱼水温难交集。",
	},
	{
		ID: "firemouth", Name: "红肚火口", Latin: "Thorichthys meeki", Group: "慈鲷", Zone: "bottom",
		AdultLen: 15.0, TempMin: 24, TempMax: 28, PhMin: 6.5, PhMax: 8.0, GapePreyCm: 3.5,
		Temperament: "semi", BottomTerr: true, TerritoryAreaCm2: 1500,
		PairPreferred: true, TankLenFactor: 1.3, Difficulty: 2, Tags: []string{"底栖领地", "成对", "繁殖凶"},
		Note: "繁殖期喉部泛红、死守底床产卵区，按缸底面积给领地，建议成对。",
	},
	{
		ID: "ram", Name: "荷兰凤凰", Latin: "Mikrogeophagus ramirezi", Group: "慈鲷", Zone: "bottom",
		AdultLen: 7.0, TempMin: 26, TempMax: 30, PhMin: 6.0, PhMax: 7.0, GapePreyCm: 1.2,
		Temperament: "mild", BottomTerr: true, TerritoryAreaCm2: 500,
		PairPreferred: true, TankLenFactor: 1.2, Difficulty: 2, Tags: []string{"短鲷", "底栖领地", "高温弱酸"},
		Note: "小型短鲷，建议高温弱酸、成对饲养，需要平缓底床与躲避。",
	},
	{
		ID: "jewel", Name: "红宝石鱼", Latin: "Hemichromis bimaculatus", Group: "慈鲷", Zone: "bottom",
		AdultLen: 12.0, TempMin: 24, TempMax: 28, PhMin: 7.0, PhMax: 8.0, GapePreyCm: 3.0,
		Temperament: "aggressive", BottomTerr: true, TerritoryAreaCm2: 1200,
		PairPreferred: true, TankLenFactor: 1.3, Difficulty: 2, Tags: []string{"底栖领地", "繁殖凶猛"},
		Note: "发色艳丽但繁殖期极具攻击性，会挖底床护卵，不宜与弱小鱼混养。",
	},
	{
		ID: "flowerhorn", Name: "罗汉鱼", Latin: "Amphilophus hybrid", Group: "慈鲷", Zone: "mid",
		AdultLen: 30.0, TempMin: 26, TempMax: 30, PhMin: 6.5, PhMax: 7.5, GapePreyCm: 6.0,
		Temperament: "aggressive", MaxCount: 1, TankLenFactor: 1.5, Difficulty: 2,
		Tags: []string{"强领地", "单养", "起头"},
		Note: "人工杂交慈鲷，领域意识极强，一缸一尾，混养多数鱼会被打伤。",
	},
	// —— 底栖 / 鲶形目 / 异型 ——
	{
		ID: "cory", Name: "花椒鼠", Latin: "Corydoras paleatus", Group: "鲶形目", Zone: "bottom",
		AdultLen: 7.0, TempMin: 22, TempMax: 26, PhMin: 6.0, PhMax: 7.5, GapePreyCm: 0.5,
		Temperament: "peaceful", SchoolMin: 6, SchoolIdeal: 8,
		TankLenFactor: 1.0, Difficulty: 1, Tags: []string{"底栖群游", "除残饵", "温和"},
		Note: "最常见的鼠鱼，成群翻砂吃残饵；需要 6 尾以上与平缓底砂。",
	},
	{
		ID: "panda_cory", Name: "熊猫鼠", Latin: "Corydoras panda", Group: "鲶形目", Zone: "bottom",
		AdultLen: 5.0, TempMin: 22, TempMax: 26, PhMin: 6.0, PhMax: 7.0, GapePreyCm: 0.4,
		Temperament: "peaceful", SchoolMin: 6, SchoolIdeal: 8,
		TankLenFactor: 1.0, Difficulty: 2, Tags: []string{"底栖群游", "喜弱酸"},
		Note: "黑白花纹可爱，体型小，对水质敏感，适合稳定草缸群养。",
	},
	{
		ID: "otocinclus", Name: "小精灵", Latin: "Otocinclus affinis", Group: "异型/吸甲鲶", Zone: "bottom",
		AdultLen: 4.0, TempMin: 22, TempMax: 26, PhMin: 6.0, PhMax: 7.5, GapePreyCm: 0.0,
		Temperament: "peaceful", SchoolMin: 6, SchoolIdeal: 8,
		TankLenFactor: 1.0, Difficulty: 3, Tags: []string{"除藻", "底栖群游", "娇气"},
		Note: "迷你除藻工具鱼，只吃软藻，需充足藻类与稳定水质，群养。",
	},
	{
		ID: "bristlenose", Name: "黄金胡子", Latin: "Ancistrus sp.", Group: "异型", Zone: "bottom",
		AdultLen: 12.0, TempMin: 24, TempMax: 28, PhMin: 6.5, PhMax: 7.5, GapePreyCm: 0.0,
		Temperament: "mild", BottomTerr: true, TerritoryAreaCm2: 900,
		TankLenFactor: 1.0, Difficulty: 1, Tags: []string{"底栖领地", "除藻", "需沉木躲避"},
		Note: "最受欢迎的除藻异型，雄鱼有胡子与领地意识，需沉木和陶罐；按底面积限数。",
	},
	{
		ID: "common_pleco", Name: "豹纹清道夫", Latin: "Pterygoplichthys pardalis", Group: "异型", Zone: "bottom",
		AdultLen: 35.0, TempMin: 22, TempMax: 28, PhMin: 6.5, PhMax: 7.5, GapePreyCm: 1.5,
		Temperament: "mild", BottomTerr: true, TerritoryAreaCm2: 4000,
		TankLenFactor: 1.2, Difficulty: 1, Tags: []string{"底栖领地", "成鱼巨大", "排污大"},
		Note: "幼鱼 5cm 卖你，成鱼可达 35cm 以上、占地与排污巨大；切勿因‘清道夫’幻想它万能。",
	},
	{
		ID: "synodontis", Name: "反游猫", Latin: "Synodontis nigriventris", Group: "鲶形目", Zone: "bottom",
		AdultLen: 10.0, TempMin: 23, TempMax: 28, PhMin: 6.0, PhMax: 7.5, GapePreyCm: 1.5,
		Temperament: "mild", TankLenFactor: 1.2, Difficulty: 2, Tags: []string{"夜行", "腹朝上游泳"},
		Note: "惯于腹面朝上游泳的猫鱼，夜行；会吃能入口的小鱼，白天需躲避处。",
	},
	{
		ID: "chinese_algae_eater", Name: "金苔鼠", Latin: "Gyrinocheilus aymonieri", Group: "鲤科/吸口", Zone: "bottom",
		AdultLen: 18.0, TempMin: 24, TempMax: 28, PhMin: 6.5, PhMax: 7.5, GapePreyCm: 0.5,
		Temperament: "semi", BottomTerr: true, TerritoryAreaCm2: 1200,
		TankLenFactor: 1.2, Difficulty: 2, Tags: []string{"底栖领地", "幼鱼除藻成鱼凶", "购买体长陷阱"},
		Note: "店里常按 3–4cm 幼鱼出售，成鱼 15–20cm 且领地性强，会吸咬其他鱼体表。",
	},
	{
		ID: "redtail_shark", Name: "红尾黑鲨", Latin: "Epalzeorhynchos bicolor", Group: "鲤科", Zone: "bottom",
		AdultLen: 13.0, TempMin: 24, TempMax: 27, PhMin: 6.5, PhMax: 7.5, GapePreyCm: 1.0,
		Temperament: "semi", BottomTerr: true, TerritoryAreaCm2: 1000,
		TankLenFactor: 1.2, Difficulty: 2, Tags: []string{"底栖领地", "红尾黑身"},
		Note: "黑身红尾很漂亮，但对同类和相似底栖鱼有领地攻击，一缸建议 1 尾。",
	},
	// —— 大型掠食 / 特色鱼 ——
	{
		ID: "arowana", Name: "银龙鱼", Latin: "Osteoglossum bicirrhosum", Group: "大型掠食", Zone: "top",
		AdultLen: 70.0, TempMin: 24, TempMax: 28, PhMin: 6.5, PhMax: 7.5, GapePreyCm: 12.0,
		Temperament: "predator", MaxCount: 1, TankLenFactor: 1.6, Difficulty: 3,
		Tags: []string{"上层巡游", "掠食", "跳缸", "需大缸"},
		Note: "成鱼 60–70cm、口裂可吞 12cm 内的鱼；必须大缸+加盖，红绿灯孔雀等一律是饵料。",
	},
	{
		ID: "oscar", Name: "地图鱼", Latin: "Astronotus ocellatus", Group: "慈鲷/大型", Zone: "mid",
		AdultLen: 30.0, TempMin: 24, TempMax: 28, PhMin: 6.0, PhMax: 7.5, GapePreyCm: 8.0,
		Temperament: "predator", TankLenFactor: 1.5, Difficulty: 2,
		Tags: []string{"掠食", "贪吃", "排污大"},
		Note: "聪明贪吃的大型慈鲷，能吞 8cm 以下小鱼，食量与粪便极大，需要强过滤。",
	},
	{
		ID: "blood_parrot", Name: "血鹦鹉", Latin: "Amphilophus citrinellus × Vieja sp.", Group: "慈鲷/大型", Zone: "mid",
		AdultLen: 18.0, TempMin: 25, TempMax: 30, PhMin: 6.5, PhMax: 7.5, GapePreyCm: 3.0,
		Temperament: "mild", PairPreferred: true, TankLenFactor: 1.3, Difficulty: 1,
		Tags: []string{"杂交慈鲷", "嘴裂小", "群居"},
		Note: "杂交改良种，嘴部开合小、吞不了大鱼；性情和蔼，常成群饲养。",
	},
	{
		ID: "giant_gourami", Name: "招财鱼(战船)", Latin: "Osphronemus goramy", Group: "迷鳃/大型", Zone: "mid",
		AdultLen: 45.0, TempMin: 24, TempMax: 28, PhMin: 6.5, PhMax: 8.0, GapePreyCm: 10.0,
		Temperament: "semi", TankLenFactor: 1.5, Difficulty: 2,
		Tags: []string{"大型迷鳃", "领地性", "需大缸"},
		Note: "成鱼可达 40cm 以上，体型壮、有领地性，能吞小型鱼，需要 1.2m 以上缸。",
	},
	{
		ID: "bichir", Name: "金恐龙(多鳍鱼)", Latin: "Polypterus senegalus", Group: "古老鱼类", Zone: "bottom",
		AdultLen: 35.0, TempMin: 24, TempMax: 28, PhMin: 6.5, PhMax: 7.5, GapePreyCm: 8.0,
		Temperament: "predator", TankLenFactor: 1.5, Difficulty: 2,
		Tags: []string{"古老鱼类", "肉食", "可呼吸空气"},
		Note: "披硬鳞的古老底栖掠食者，能直接呼吸空气、会吞小鱼；与体型相当的鱼可混。",
	},
	{
		ID: "snakehead", Name: "彩虹雷龙", Latin: "Channa bleheri", Group: "鳢科", Zone: "mid",
		AdultLen: 20.0, TempMin: 22, TempMax: 28, PhMin: 6.5, PhMax: 7.5, GapePreyCm: 6.0,
		Temperament: "predator", MaxCount: 1, TankLenFactor: 1.4, Difficulty: 2,
		Tags: []string{"肉食", "强领地", "跳缸"},
		Note: "小型雷龙，体色艳丽但肉食且领地强，建议单养、缸必须加盖。",
	},
	{
		ID: "puffer", Name: "潜水艇(绿河豚)", Latin: "Dichotomyctere nigroviridis", Group: "鲀形目", Zone: "mid",
		AdultLen: 15.0, TempMin: 24, TempMax: 28, PhMin: 7.5, PhMax: 8.5, GapePreyCm: 2.0,
		Temperament: "aggressive", FinNip: true, TankLenFactor: 1.2, Difficulty: 3,
		Tags: []string{"汽水鱼", "喜碱硬水", "咬鳍咬螺"},
		Note: "幼体淡水、成体需汽水；喜欢 pH 7.5+ 硬水，牙齿专咬螺与鱼鳍，不宜混养长鳍鱼。",
	},
	{
		ID: "gar", Name: "鳄雀鳝", Latin: "Atractosteus spatula", Group: "大型掠食", Zone: "top",
		AdultLen: 100.0, TempMin: 22, TempMax: 28, PhMin: 6.0, PhMax: 8.0, GapePreyCm: 25.0,
		Temperament: "predator", MaxCount: 1, TankLenFactor: 1.6, Difficulty: 3,
		Tags: []string{"巨型掠食", "需缸2m+", "入侵物种"},
		Note: "成鱼可超 1 米，家用缸几乎不可能承载；属外来入侵物种，绝不可放生。",
	},
	{
		ID: "goldfish", Name: "金鱼", Latin: "Carassius auratus", Group: "冷水鲤科", Zone: "mid",
		AdultLen: 18.0, TempMin: 18, TempMax: 24, PhMin: 7.0, PhMax: 8.0, GapePreyCm: 2.0,
		Temperament: "peaceful", SchoolMin: 3, SchoolIdeal: 5,
		TankLenFactor: 1.2, Difficulty: 1, Tags: []string{"冷水", "高排污", "不宜搭热带鱼"},
		Note: "能吃能拉、耗氧高，适宜温度上限低；与热带鱼混养往往水温两头不讨好。",
	},
}

// MediaByID 按 ID 查滤材。
func MediaByID(id string) (Media, bool) {
	for _, m := range MediaCatalog {
		if m.ID == id {
			return m, true
		}
	}
	return Media{}, false
}

// SpeciesByID 按 ID 查品种。
func SpeciesByID(id string) (Species, bool) {
	for _, s := range SpeciesCatalog {
		if s.ID == id {
			return s, true
		}
	}
	return Species{}, false
}
