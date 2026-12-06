# 水族配鱼顾问（Aquarium Advisor）

水族店店员给顾客配鱼常凭感觉，新缸没几天就打架死鱼。本项目用 **Go 服务端 + Vue 3 页面**
把配鱼决策做成可测试的规则引擎：顾客填写鱼缸长宽高、滤材和想养的品种（可标记「最想要」），
后端给出**能混养的组合、每种放几条、建议水温和 pH**，并说明哪些品种被淘汰、为什么、冲突时先留谁。

- 后端：Go 1.23+，**仅用标准库**，REST JSON API，并用 `go:embed` 直接托管 Vue 构建产物（单进程部署）
- 前端：Vue 3 + Vite（`web/`），无 UI 框架，响应式，手机宽度可用
- 品种库：**40 种常见观赏鱼**，每种含成鱼体长、水温/pH 区间、口裂可吞体长、群游上下限、
  底栖领地面积、咬鳍/长鳍/单养等属性；滤材库 8 种

## 六条核心规则与实现位置

| 需求规则 | 模型/算法 | 代码位置 |
| --- | --- | --- |
| 各鱼水温和酸碱度区间要有交集 | 全组区间取交集 `max(下限)…min(上限)`，交集为空即不可混养；两两冲突给出具体区间说明 | `internal/advisor/rules.go` `IntersectWater` / `waterPairConflict` |
| 成鱼口裂吞得下的小鱼不能同缸 | `捕食者.GapePreyCm >= 猎物.AdultLengthCm` 即捕食冲突（双向判定） | `rules.go` `PredationConflict`；数据在 `internal/catalog/catalog.go` |
| 护领地的底栖鱼按缸底面积算容量 | `缸底面积 = 长×宽`；领地鱼每条占用 `TerritoryAreaCm2`，最小配置超面积时按优先级裁剪 | `planner.go` 阶段二裁剪循环、`areaOf` |
| 群游鱼少于一定条数反而变凶 | `SchoolMin` 群下限（虎皮等还带 `FinNip`）；先保下限，再轮询补足 `SchoolIdeal` | `rules.go` `MinCount/TargetCount`；`planner.go` `allocateCounts` |
| 总负载按成鱼体长而非买时体长 | 负载预算 `水体L × 滤材系数`，每条占用一律 `AdultLen × 条数`（金苔鼠、清道夫等特意标注幼鱼/成鱼差异） | `rules.go` `EvaluateFilter`；`planner.go` `loadOf` |
| 最想要的那条和别的冲突时先留谁 | 星种置顶且锁定；候选按优先级贪心过规则；容量不足从最低优先级非星种裁剪；全过程写入 `decisions` | `planner.go` `wishOrder` / `Plan` |

额外 realism：咬鳍鱼（虎皮、潜水艇）vs 长鳍鱼（斗鱼、神仙、孔雀、马甲）硬冲突；
缸长按 `成鱼体长 × TankLenFactor` 校验巡游空间（银龙需 ≥112cm，60cm 缸直接判不可行）；
缸高不足给提示；珊瑚骨抬 pH 与喜酸组合冲突时告警；负载/底面积利用率 ≥85%/90% 告警；
推荐品种比顾客意向更保守（要求水质交集有宽度、仅温和品种、最小配置须放进剩余预算）。

## 目录结构

```
.
├── main.go                  # 入口：-addr/ADDR 监听，嵌入 web/dist
├── go.mod
├── Makefile
├── internal/
│   ├── catalog/catalog.go   # 40 个品种 + 8 种滤材的参数库
│   ├── advisor/
│   │   ├── rules.go         # 水质交集、捕食、咬鳍、几何、滤材系数、条数策略
│   │   ├── planner.go      # 优先级筛选 → 容量裁剪 → 条数分配 → 推荐 → 决策叙事
│   │   ├── planner_test.go  # 13 个测试，逐条规则 + 7 个场景不变量
│   │   └── export_test.go
│   └── api/server.go        # /api/health /api/catalog /api/plan + 静态托管/SPA 回退
└── web/                     # Vue 3 + Vite 前端
    ├── index.html
    ├── vite.config.js       # dev 代理 /api → :8080
    ├── src/{main.js,App.vue,api.js,style.css}
    └── dist/                # 已构建产物，被 Go go:embed 打包（也可自行 npm run build）
```

## 快速运行

### 方式一：直接跑 Go（`web/dist` 已随仓库提供构建产物）

```bash
go run .                # 默认监听 :8080，打开 http://localhost:8080
# 端口被占用时：
ADDR=:18080 go run .
# 或
go build -o aqua-server . && ./aqua-server -addr :18080
```

### 方式二：前端开发模式（热更新）

```bash
# 终端 1：Go API
go run . -addr :8080

# 终端 2：Vue dev server
cd web
npm install
npm run dev             # http://localhost:5173 ，/api 自动代理到 8080
```

修改前端后要让单进程方式生效，重新构建即可（Go 会在编译时嵌入新的 `dist`）：

```bash
cd web && npm run build && cd .. && go build -o aqua-server .
```

### 测试

```bash
go test -count=1 ./...
```

测试覆盖：品种库完整性、水质交集、银龙/地图捕食小鱼、七彩 vs 斑马水温冲突、
小缸弱滤按成鱼负载裁剪、缸底面积淘汰大异型、斗鱼 vs 虎皮咬鳍、缸长/群下限不可行阻断、
输入校验、经典社区组合不变量、推荐兼容性，以及 HTTP 端点。

## HTTP API

### `GET /api/catalog`

返回 `{ species: [...40], media: [...8], count: 40 }`，前端品种库与滤材选项均来自此接口。

### `GET /api/health` → `{"ok":true,...}`

### `POST /api/plan`

请求体：

```json
{
  "tank": { "lengthCm": 120, "widthCm": 50, "heightCm": 60 },
  "mediaIds": ["cotton", "ceramic", "bacteria_house"],
  "wishlist": [
    { "speciesId": "arowana", "star": true },
    { "speciesId": "neon" },
    { "speciesId": "blood_parrot" }
  ]
}
```

- `mediaIds` 取值见 `/api/catalog` 的 `media[].id`（如 `ceramic`、`bacteria_house`、`coral`）
- `wishlist[].star=true` 标记最想要的品种（多个取第一个；都不标则第一个为星种）
- 尺寸/品种/滤材非法返回 `400 {"ok":false,"error":"..."}`
- 物理上无法成立（如 60cm 缸养银龙、星种群下限超负载）时 HTTP 仍为 200，
  但响应 `ok=false` 且 `blockers` 给出原因和换缸/换滤材建议

响应关键字段：

```jsonc
{
  "ok": true,
  "policy": "决策规则全文…",
  "starId": "arowana", "starName": "银龙鱼",
  "volumeL": 360,
  "filter": { "factor": 1.21, "label": "…", "warning": "" },
  "water": { "tempMin": 25, "tempMax": 28, "phMin": 6.5, "phMax": 7.5,
             "targetTemp": 26.5, "targetPh": 7.0, "narrow": false },
  "combo": [ { "species": { /* 完整品种参数 */ }, "count": 1,
               "minCount": 1, "targetCount": 1, "loadCm": 70, "areaCm2": 0,
               "countNote": "…", "role": "上层掠食者" } ],
  "dropped": [ { "species": {...}, "code": "predation",
                 "reason": "银龙鱼 成鱼口裂可吞约 12cm 内的鱼，而 红绿灯 成鱼仅 3.5cm…",
                 "conflictWithName": "银龙鱼", "decision": "…保留…淘汰…" } ],
  "recommendations": [ /* 与组合兼容的追加品种及建议条数 */ ],
  "load": { "budgetCm": 435.6, "usedCm": 136, "usagePct": 31.2,
            "bottomAreaCm2": 6000, "bottomUsedCm2": 0, "bottomUsagePct": 0,
            "fishCount": 4, "speciesCount": 3 },
  "warnings": ["…"],
  "decisions": ["…逐条决策叙事…"],
  "blockers": null
}
```

`dropped[].code` 取值：`predation` / `temperature` / `ph` / `fin_nip` / `load` / `area` / `geometry`。

命令行试一下「龙鱼冲突」场景：

```bash
curl -s http://localhost:8080/api/plan -H 'Content-Type: application/json' -d '{
  "tank":{"lengthCm":120,"widthCm":50,"heightCm":60},
  "mediaIds":["ceramic","bacteria_house"],
  "wishlist":[{"speciesId":"arowana","star":true},{"speciesId":"neon"},{"speciesId":"guppy"}]
}' | python3 -m json.tool
```

页面内置 6 个一键示例：经典草缸社区、龙鱼冲突（先留谁）、斗鱼遇上虎皮、
小缸弱滤容量裁剪、底栖领地算底面积、七彩高温水质交集，以及缸长硬阻断场景。

## 数据与使用边界

品种参数（区间、口裂、领地面积、群规模）是常见饲养经验的工程化取值，用于门店快速沟通与初筛，
不构成绝对饲养保证。实际混养还受个体性格、驯化程度、过滤成熟度、换水与环境影响：
新缸应先养水、分批下鱼；鳄雀鳝等巨型/外来物种切勿放生（品种备注中已提示）。
调整 `internal/catalog/catalog.go` 中的参数即可改变全部规划结果，测试会校验数据完整性。
