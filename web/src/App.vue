<script setup>
import { ref, reactive, computed, onMounted } from 'vue'
import { fetchCatalog, fetchPlan } from './api.js'

const catalog = ref({ species: [], media: [] })
const catalogLoading = ref(true)
const catalogError = ref('')
const loading = ref(false)
const error = ref('')
const plan = ref(null)
const resultRef = ref(null)

const form = reactive({
  lengthCm: 120,
  widthCm: 50,
  heightCm: 60,
  mediaIds: ['cotton', 'ceramic', 'bacteria_house'],
  wishlist: [
    { speciesId: 'neon', star: true },
    { speciesId: 'cardinal', star: false },
    { speciesId: 'cherry_barb', star: false },
    { speciesId: 'cory', star: false },
    { speciesId: 'bristlenose', star: false },
    { speciesId: 'angelfish', star: false },
  ],
})

const search = ref('')
const groupFilter = ref('全部')

const GROUP_TABS = ['全部', '群游灯鱼', '群游鲤科', '花鳉', '迷鳃', '慈鲷', '底栖', '冷水', '大型/特色']

const SCENARIOS = [
  {
    key: 'community', label: '经典草缸社区',
    tank: { lengthCm: 120, widthCm: 50, heightCm: 60 },
    mediaIds: ['cotton', 'ceramic', 'bacteria_house'],
    wishlist: [['neon', true], ['cardinal'], ['cherry_barb'], ['cory'], ['bristlenose'], ['angelfish']],
  },
  {
    key: 'arowana', label: '龙鱼冲突·先留谁',
    tank: { lengthCm: 120, widthCm: 50, heightCm: 60 },
    mediaIds: ['ceramic', 'bacteria_house'],
    wishlist: [['arowana', true], ['neon'], ['guppy'], ['blood_parrot'], ['oscar']],
  },
  {
    key: 'betta', label: '斗鱼遇上虎皮',
    tank: { lengthCm: 60, widthCm: 30, heightCm: 36 },
    mediaIds: ['ceramic'],
    wishlist: [['betta', true], ['tiger_barb'], ['guppy']],
  },
  {
    key: 'small', label: '小缸弱滤·容量裁剪',
    tank: { lengthCm: 60, widthCm: 30, heightCm: 36 },
    mediaIds: ['cotton'],
    wishlist: [['neon', true], ['cory'], ['bristlenose']],
  },
  {
    key: 'area', label: '底栖领地·算底面积',
    tank: { lengthCm: 120, widthCm: 60, heightCm: 50 },
    mediaIds: ['ceramic', 'bacteria_house'],
    wishlist: [['bristlenose', true], ['common_pleco'], ['firemouth']],
  },
  {
    key: 'discus', label: '七彩高温·水质交集',
    tank: { lengthCm: 120, widthCm: 50, heightCm: 60 },
    mediaIds: ['ceramic', 'sponge'],
    wishlist: [['discus', true], ['zebra'], ['ram'], ['rummy_nose']],
  },
]

const PRESETS = [
  { label: '60cm 小缸', lengthCm: 60, widthCm: 30, heightCm: 36 },
  { label: '80cm 缸', lengthCm: 80, widthCm: 40, heightCm: 40 },
  { label: '120cm 缸', lengthCm: 120, widthCm: 50, heightCm: 60 },
  { label: '150cm 大缸', lengthCm: 150, widthCm: 60, heightCm: 60 },
]

const CODE_LABEL = {
  predation: '口裂捕食',
  temperature: '水温无交集',
  ph: 'pH 无交集',
  fin_nip: '咬鳍冲突',
  load: '成鱼负载不足',
  area: '缸底面积不足',
  geometry: '缸长不足',
  star_blocked: '星种不可行',
}

const EMOJI = {
  arowana: '🐉', gar: '🐊', puffer: '🐡', oscar: '🐠', flowerhorn: '🐠',
  discus: '🍂', angelfish: '🪽', betta: '👑', goldfish: '🐟',
  common_pleco: '🪵', bristlenose: '🪵', cory: '🐾', panda_cory: '🐼',
}

const volumeL = computed(() => {
  const v = num(form.lengthCm) * num(form.widthCm) * num(form.heightCm) / 1000
  return Math.round(v * 10) / 10
})
const bottomArea = computed(() => Math.round(num(form.lengthCm) * num(form.widthCm)))

function num(v) {
  const x = Number(v)
  return Number.isFinite(x) ? x : 0
}

function speciesById(id) {
  return catalog.value.species.find((s) => s.id === id)
}

function uiGroup(s) {
  const g = s.group || ''
  if (g.includes('群游灯')) return '群游灯鱼'
  if (g.includes('群游鲤')) return '群游鲤科'
  if (g.includes('卵胎生')) return '花鳉'
  if (g.includes('迷鳃')) return '迷鳃'
  if (g.includes('慈鲷')) return '慈鲷'
  if (g.includes('鲶') || g.includes('异型') || g.includes('吸口') || g === '鲤科') return '底栖'
  if (g.includes('冷水')) return '冷水'
  return '大型/特色'
}

const filteredSpecies = computed(() => {
  const q = search.value.trim().toLowerCase()
  return catalog.value.species.filter((s) => {
    if (groupFilter.value !== '全部' && uiGroup(s) !== groupFilter.value) return false
    if (!q) return true
    const hay = [s.name, s.latin, s.group, ...(s.tags || [])].join(' ').toLowerCase()
    return hay.includes(q)
  })
})

const wishRows = computed(() =>
  form.wishlist
    .map((w, i) => ({ ...w, index: i, species: speciesById(w.speciesId) }))
    .filter((r) => r.species),
)

function isWished(id) {
  return form.wishlist.some((w) => w.speciesId === id)
}

function toggleMedia(id) {
  const i = form.mediaIds.indexOf(id)
  if (i >= 0) form.mediaIds.splice(i, 1)
  else form.mediaIds.push(id)
}

function addSpecies(id) {
  if (isWished(id)) return
  form.wishlist.push({ speciesId: id, star: form.wishlist.length === 0 })
}

function removeWish(index) {
  const wasStar = form.wishlist[index]?.star
  form.wishlist.splice(index, 1)
  if (wasStar && form.wishlist.length > 0) form.wishlist[0].star = true
}

function setStar(index) {
  form.wishlist.forEach((w, i) => { w.star = i === index })
}

function moveWish(index, dir) {
  const j = index + dir
  if (j < 0 || j >= form.wishlist.length) return
  const arr = form.wishlist
  ;[arr[index], arr[j]] = [arr[j], arr[index]]
}

function applyPreset(p) {
  form.lengthCm = p.lengthCm
  form.widthCm = p.widthCm
  form.heightCm = p.heightCm
}

function applyScenario(sc) {
  form.lengthCm = sc.tank.lengthCm
  form.widthCm = sc.tank.widthCm
  form.heightCm = sc.tank.heightCm
  form.mediaIds = [...sc.mediaIds]
  form.wishlist = sc.wishlist.map(([speciesId, star = false]) => ({ speciesId, star }))
  groupFilter.value = '全部'
  search.value = ''
  runPlan()
}

async function runPlan() {
  if (form.wishlist.length === 0) {
    error.value = '请至少选择一个想养的品种'
    plan.value = null
    return
  }
  loading.value = true
  error.value = ''
  try {
    const payload = {
      tank: {
        lengthCm: num(form.lengthCm),
        widthCm: num(form.widthCm),
        heightCm: num(form.heightCm),
      },
      mediaIds: [...form.mediaIds],
      wishlist: form.wishlist.map((w) => ({ speciesId: w.speciesId, star: !!w.star })),
    }
    plan.value = await fetchPlan(payload)
    if (window.matchMedia('(max-width: 980px)').matches) {
      await Promise.resolve()
      resultRef.value?.scrollIntoView({ behavior: 'smooth', block: 'start' })
    }
  } catch (e) {
    error.value = e.message || '规划失败，请稍后重试'
    plan.value = null
  } finally {
    loading.value = false
  }
}

async function makeStar(speciesId) {
  const idx = form.wishlist.findIndex((w) => w.speciesId === speciesId)
  if (idx >= 0) {
    setStar(idx)
    await runPlan()
  }
}

async function addRecommended(rec) {
  if (!isWished(rec.species.id)) {
    form.wishlist.push({ speciesId: rec.species.id, star: false })
  }
  await runPlan()
}

function barClass(pct) {
  if (pct >= 100) return 'over'
  if (pct >= 85) return 'warn'
  return ''
}

function emojiFor(s) {
  return EMOJI[s.id] || '🐟'
}

function codeLabel(code) {
  return CODE_LABEL[code] || code
}

function fmtRange(a, b, digits = 0) {
  return `${a.toFixed(digits)}–${b.toFixed(digits)}`
}

onMounted(async () => {
  try {
    const data = await fetchCatalog()
    catalog.value = data
  } catch (e) {
    catalogError.value = '品种库加载失败，但仍可使用默认配单试算'
  } finally {
    catalogLoading.value = false
  }
  runPlan()
})
</script>

<template>
  <div class="wrap">
    <header class="site-header">
      <div class="brand-mark" aria-hidden="true">
        <svg viewBox="0 0 64 64" fill="none" xmlns="http://www.w3.org/2000/svg">
          <path d="M8 32c8-12 22-16 34-10 4 2 7 5 9 8-2 3-5 6-9 8-12 6-26 2-34-6z" fill="#ffffff" opacity="0.95"/>
          <path d="M51 30l11-9v20l-11-9z" fill="#ffffff" opacity="0.8"/>
          <circle cx="40" cy="30" r="2.6" fill="#0e7c86"/>
          <path d="M20 26c4 2 8 2 12 0M20 38c4-2 8-2 12 0" stroke="#0e7c86" stroke-width="2.4" stroke-linecap="round"/>
        </svg>
      </div>
      <div>
        <h1>水族配鱼顾问</h1>
        <p class="sub">顾客填缸与品种，后端算交集、避捕食、控密度，给出能混养的组合和每种条数</p>
      </div>
      <div class="header-badges">
        <span class="pill"><span class="dot"></span>Go 服务端 · Vue 3</span>
        <span class="pill">{{ catalog.species.length || 40 }} 种鱼 · {{ catalog.media.length || 8 }} 种滤材</span>
      </div>
    </header>

    <div class="layout">
      <!-- ================= 左侧输入 ================= -->
      <div class="input-col">
        <!-- 1 鱼缸 -->
        <section class="panel">
          <h2><span class="step-no">1</span>鱼缸尺寸</h2>
          <p class="hint">按鱼缸外径/内径填写长宽高（cm），水体按满水估算。</p>
          <div class="field-row">
            <div class="field">
              <label for="t-l">长</label>
              <div class="input-wrap">
                <input id="t-l" v-model.number="form.lengthCm" type="number" min="10" max="1000" inputmode="decimal" />
                <span class="unit">cm</span>
              </div>
            </div>
            <div class="field">
              <label for="t-w">宽</label>
              <div class="input-wrap">
                <input id="t-w" v-model.number="form.widthCm" type="number" min="10" max="1000" inputmode="decimal" />
                <span class="unit">cm</span>
              </div>
            </div>
            <div class="field">
              <label for="t-h">高</label>
              <div class="input-wrap">
                <input id="t-h" v-model.number="form.heightCm" type="number" min="10" max="1000" inputmode="decimal" />
                <span class="unit">cm</span>
              </div>
            </div>
          </div>
          <div class="tank-metrics">
            <div class="metric-chip">
              <div class="k">估算水体</div>
              <div class="v">{{ volumeL }} <small>升</small></div>
            </div>
            <div class="metric-chip">
              <div class="k">缸底面积</div>
              <div class="v">{{ bottomArea }} <small>cm²</small></div>
            </div>
          </div>
          <div class="preset-row">
            <button v-for="p in PRESETS" :key="p.label" class="btn-mini" type="button" @click="applyPreset(p)">
              {{ p.label }}
            </button>
          </div>
        </section>

        <!-- 2 滤材 -->
        <section class="panel">
          <h2><span class="step-no">2</span>滤材配置</h2>
          <p class="hint">滤材决定生化承载系数；珊瑚骨会抬升 pH，影响喜酸品种。</p>
          <div class="chip-grid">
            <button
              v-for="m in catalog.media"
              :key="m.id"
              type="button"
              class="media-chip"
              :class="{ on: form.mediaIds.includes(m.id) }"
              @click="toggleMedia(m.id)"
            >
              <span class="check">{{ form.mediaIds.includes(m.id) ? '✓' : '' }}</span>
              <span>
                <span class="m-name">{{ m.name }}</span>
                <span class="kind-tag"> · {{ m.kind === 'biological' ? '生化' : m.kind === 'physical' ? '物理' : '化学' }}</span>
                <span class="m-desc" style="display:block">{{ m.desc }}</span>
              </span>
            </button>
          </div>
        </section>

        <!-- 3 品种 -->
        <section class="panel">
          <h2><span class="step-no">3</span>想养的品种</h2>
          <p class="hint">点卡片加入配单；⭐ 标记顾客最想要的那条，冲突时引擎优先保它。</p>

          <div class="wish-list">
            <div v-if="wishRows.length === 0" class="wish-empty">还没有选品种，从下方品种库点选加入。</div>
            <div
              v-for="r in wishRows"
              :key="r.speciesId"
              class="wish-row"
              :class="{ star: r.star }"
            >
              <button
                type="button"
                class="star-btn"
                :class="{ on: r.star }"
                :title="r.star ? '当前为最想要' : '设为最想要（冲突时优先保留）'"
                @click="setStar(r.index)"
              >⭐</button>
              <span class="wish-name">
                {{ r.species.name }}
                <small>{{ r.species.adultLengthCm }}cm 成鱼</small>
              </span>
              <button type="button" class="icon-btn move-btn" title="提高优先级" @click="moveWish(r.index, -1)">↑</button>
              <button type="button" class="icon-btn move-btn" title="降低优先级" @click="moveWish(r.index, 1)">↓</button>
              <button type="button" class="icon-btn" title="移除" @click="removeWish(r.index)">✕</button>
            </div>
          </div>

          <div class="search-box">
            <span class="search-icon">🔍</span>
            <input v-model="search" type="search" placeholder="搜索中文名 / 拉丁名 / 标签，如：群游、慈鲷、除藻" />
          </div>
          <div class="filter-tabs">
            <button
              v-for="g in GROUP_TABS"
              :key="g"
              type="button"
              class="tab"
              :class="{ on: groupFilter === g }"
              @click="groupFilter = g"
            >{{ g }}</button>
          </div>

          <div v-if="catalogLoading" class="wish-empty">品种库加载中…</div>
          <div v-else-if="catalogError" class="wish-empty">{{ catalogError }}</div>
          <div v-else-if="filteredSpecies.length === 0" class="wish-empty">没有匹配的品种，换个关键词试试。</div>
          <div v-else class="species-grid">
            <button
              v-for="s in filteredSpecies"
              :key="s.id"
              type="button"
              class="species-card"
              :class="{ selected: isWished(s.id) }"
              @click="addSpecies(s.id)"
            >
              <span class="sc-top">
                <span class="sc-name">{{ s.name }}</span>
                <span class="sc-latin">{{ s.latin }}</span>
                <span class="sc-add">{{ isWished(s.id) ? '已加入 ✓' : '＋ 加入' }}</span>
              </span>
              <span class="sc-meta">
                <span class="tag temp">{{ fmtRange(s.tempMin, s.tempMax) }}℃</span>
                <span class="tag temp">pH {{ fmtRange(s.phMin, s.phMax, 1) }}</span>
                <span class="tag">成鱼 {{ s.adultLengthCm }}cm</span>
                <span v-if="s.schoolMin > 0" class="tag gold">群游≥{{ s.schoolMin }}</span>
                <span v-if="s.bottomTerritorial" class="tag warn">底领地 {{ s.territoryAreaCm2 }}cm²</span>
                <span v-if="s.temperament === 'predator'" class="tag warn">掠食·口裂{{ s.gapePreyCm }}cm</span>
                <span v-else-if="s.gapePreyCm >= 2" class="tag warn">口裂{{ s.gapePreyCm }}cm</span>
                <span v-if="s.finNip" class="tag warn">咬鳍</span>
                <span v-if="s.longFins" class="tag">长鳍</span>
                <span v-if="s.maxCount === 1" class="tag gold">全缸1条</span>
                <span v-if="s.difficulty === 3" class="tag warn">高难度</span>
              </span>
            </button>
          </div>
        </section>

        <div class="actions">
          <button class="btn-primary" type="button" :disabled="loading || form.wishlist.length === 0" @click="runPlan">
            {{ loading ? '正在计算混养方案…' : '🐠 生成混养组合与条数' }}
          </button>
          <div class="scenario-row">
            <button
              v-for="sc in SCENARIOS"
              :key="sc.key"
              type="button"
              class="btn-mini"
              :disabled="loading"
              @click="applyScenario(sc)"
            >{{ sc.label }}</button>
          </div>
        </div>

        <section class="panel" style="margin-top:16px">
          <h2>引擎掌握的六条硬规则</h2>
          <p class="hint">每条规则都在后端代码中可测试，不是“凭感觉”。</p>
          <div class="rule-grid" style="grid-template-columns:1fr">
            <div class="rule-card"><h4>🌡️ 水质区间交集</h4><p>全组水温、pH 区间必须有共同交集，并给出建议设定值。</p></div>
            <div class="rule-card"><h4>👄 成鱼口裂捕食</h4><p>捕食者口裂可吞体长 ≥ 猎物成鱼体长即判冲突，按星种优先级留谁。</p></div>
            <div class="rule-card"><h4>🪵 底栖领地面积</h4><p>护领地底栖鱼按 长×宽 缸底面积与单条领地需求算容量。</p></div>
            <div class="rule-card"><h4>🐟 群游下限</h4><p>群游鱼少于下限会紧张/变凶，条数先保下限再补理想群。</p></div>
            <div class="rule-card"><h4>📏 成鱼体长负载</h4><p>总负载一律按成鱼体长 × 条数，绝不按店里买时的幼鱼体长。</p></div>
            <div class="rule-card"><h4>⭐ 最想要优先</h4><p>星种锁定；冲突时淘汰优先级更低者，并给出完整决策说明。</p></div>
          </div>
        </section>
      </div>

      <!-- ================= 右侧结果 ================= -->
      <div class="result-col" ref="resultRef">
        <div v-if="error" class="error-banner">⚠️ {{ error }}</div>

        <div v-if="loading && !plan" class="loading-box">
          <div class="spinner"></div>
          正在比对 40 种鱼的水质、口裂、领地与负载…
        </div>

        <template v-if="plan">
          <!-- 不可行阻断 -->
          <div v-if="!plan.ok" class="blocker-card">
            <h3>🚫 当前配单无法成立</h3>
            <ul>
              <li v-for="(b, i) in plan.blockers" :key="i">{{ b }}</li>
            </ul>
            <p style="margin:10px 0 0;font-size:13px">可以换大缸、加强滤材，或把最想要的品种换成同生态位的小型鱼后重新生成。</p>
          </div>

          <!-- 总览 -->
          <section class="overview">
            <div class="overview-grid">
              <div class="stat"><div class="k">鱼缸水体</div><div class="v">{{ plan.volumeL }} <small>L</small></div></div>
              <div class="stat"><div class="k">滤材生化系数</div><div class="v">{{ plan.filter.factor }} <small>cm/L</small></div></div>
              <div class="stat water">
                <div class="k">建议水温</div>
                <div class="v">{{ plan.water.feasible ? plan.water.targetTemp + '℃' : '—' }}</div>
              </div>
              <div class="stat water">
                <div class="k">建议 pH</div>
                <div class="v">{{ plan.water.feasible ? plan.water.targetPh : '—' }}</div>
              </div>
              <div class="stat"><div class="k">组合规模</div><div class="v">{{ plan.load.speciesCount }} <small>种 / {{ plan.load.fishCount }} 尾</small></div></div>
              <div class="stat"><div class="k">最想要</div><div class="v" style="font-size:15px">⭐ {{ plan.starName }}</div></div>
            </div>
            <div v-if="plan.water.feasible" class="bars">
              <div class="bar-block">
                <div class="bar-head">
                  <span>🌡️ 共同水质窗口</span>
                  <span>{{ plan.water.tempMin }}–{{ plan.water.tempMax }}℃ · pH {{ plan.water.phMin }}–{{ plan.water.phMax }}</span>
                </div>
              </div>
              <div class="bar-block">
                <div class="bar-head">
                  <span>📏 成鱼体长负载（按成鱼，不按幼鱼）</span>
                  <span>{{ plan.load.usedCm }} / {{ plan.load.budgetCm }} cm · {{ plan.load.usagePct }}%</span>
                </div>
                <div class="bar-track">
                  <div class="bar-fill" :class="barClass(plan.load.usagePct)" :style="{ width: Math.min(100, plan.load.usagePct) + '%' }"></div>
                </div>
              </div>
              <div class="bar-block">
                <div class="bar-head">
                  <span>🪵 底栖领地面积占用</span>
                  <span>{{ plan.load.bottomUsedCm2 }} / {{ plan.load.bottomAreaCm2 }} cm² · {{ plan.load.bottomUsagePct }}%</span>
                </div>
                <div class="bar-track">
                  <div class="bar-fill" :class="barClass(plan.load.bottomUsagePct)" :style="{ width: Math.min(100, plan.load.bottomUsagePct) + '%' }"></div>
                </div>
              </div>
            </div>
          </section>

          <!-- 警告 -->
          <div v-if="plan.warnings.length" class="warnings">
            <div v-for="(w, i) in plan.warnings" :key="i" class="warning-item"><span>⚠️</span><span>{{ w }}</span></div>
          </div>

          <!-- 决策说明 -->
          <section class="decision-card">
            <h3>🧭 配鱼决策说明（先留谁，引擎拿了主意）</h3>
            <p class="policy-text">{{ plan.policy }}</p>
            <ol class="decision-list">
              <li v-for="(d, i) in plan.decisions" :key="i">{{ d }}</li>
            </ol>
          </section>

          <!-- 推荐组合 -->
          <template v-if="plan.combo.length">
            <h2 class="section-title">✅ 推荐混养组合 <span class="count-badge">{{ plan.combo.length }} 种</span></h2>
            <div class="fish-grid">
              <article
                v-for="item in plan.combo"
                :key="item.species.id"
                class="fish-card"
                :class="{ 'star-card': item.species.id === plan.starId }"
              >
                <div class="fish-head">
                  <div class="fish-avatar">{{ emojiFor(item.species) }}</div>
                  <div class="fish-title">
                    <span class="nm">
                      {{ item.species.name }}
                      <span v-if="item.species.id === plan.starId" class="star-flag">⭐ 最想要</span>
                    </span>
                    <span class="lt">{{ item.species.latin }} · {{ item.species.group }}</span>
                  </div>
                  <div class="count-big">
                    <div class="n">×{{ item.count }}</div>
                    <div class="u">条</div>
                  </div>
                </div>
                <div class="fish-params">
                  <span class="tag temp">{{ fmtRange(item.species.tempMin, item.species.tempMax) }}℃</span>
                  <span class="tag temp">pH {{ fmtRange(item.species.phMin, item.species.phMax, 1) }}</span>
                  <span class="tag">成鱼 {{ item.species.adultLengthCm }}cm</span>
                  <span class="tag">{{ item.role }}</span>
                  <span v-if="item.species.schoolMin > 0" class="tag gold">群下限 {{ item.species.schoolMin }}</span>
                  <span v-if="item.areaCm2 > 0" class="tag warn">占地 {{ item.areaCm2 }}cm²</span>
                </div>
                <div class="fish-note">{{ item.countNote }}</div>
                <div class="fish-foot">
                  <span class="load-mini">计入负载 {{ item.loadCm }}cm<template v-if="item.areaCm2 > 0"> · 底面积 {{ item.areaCm2 }}cm²</template></span>
                  <button
                    v-if="item.species.id !== plan.starId"
                    type="button"
                    class="link-btn"
                    @click="makeStar(item.species.id)"
                  >⭐ 改设为最想要</button>
                </div>
              </article>
            </div>
          </template>

          <!-- 被淘汰 -->
          <template v-if="plan.dropped.length">
            <h2 class="section-title">❌ 未纳入的意向品种 <span class="count-badge" style="background:var(--coral)">{{ plan.dropped.length }}</span></h2>
            <div class="dropped-list">
              <article v-for="(d, i) in plan.dropped" :key="d.species.id + i" class="drop-card">
                <div class="drop-head">
                  <span class="drop-name">{{ emojiFor(d.species) }} {{ d.species.name }}</span>
                  <span class="code-badge" :class="'code-' + d.code">{{ codeLabel(d.code) }}</span>
                  <span class="load-mini" style="margin-left:auto">{{ d.species.latin }}</span>
                </div>
                <p class="drop-reason">{{ d.reason }}</p>
                <div class="drop-decision">{{ d.decision }}</div>
              </article>
            </div>
          </template>

          <!-- 兼容推荐 -->
          <template v-if="plan.recommendations.length">
            <h2 class="section-title">💡 还能追加的兼容品种 <span class="count-badge" style="background:var(--green)">{{ plan.recommendations.length }}</span></h2>
            <p style="color:var(--muted);font-size:13px;margin:-4px 0 12px">
              以下品种与当前组合通过全部硬规则校验，并按剩余负载/底面积给出建议条数；点“加入配单”后会重新全局规划。
            </p>
            <div class="fish-grid">
              <article v-for="r in plan.recommendations" :key="r.species.id" class="fish-card" style="border-left-color:var(--green)">
                <div class="fish-head">
                  <div class="fish-avatar" style="background:var(--green-soft)">{{ emojiFor(r.species) }}</div>
                  <div class="fish-title">
                    <span class="nm">{{ r.species.name }}</span>
                    <span class="lt">{{ r.species.latin }} · {{ r.species.group }}</span>
                  </div>
                  <div class="count-big">
                    <div class="n" style="color:var(--green)">×{{ r.count }}</div>
                    <div class="u">条</div>
                  </div>
                </div>
                <div class="fish-params">
                  <span class="tag temp">{{ fmtRange(r.species.tempMin, r.species.tempMax) }}℃</span>
                  <span class="tag temp">pH {{ fmtRange(r.species.phMin, r.species.phMax, 1) }}</span>
                  <span class="tag">成鱼 {{ r.species.adultLengthCm }}cm</span>
                  <span class="tag">{{ r.role }}</span>
                </div>
                <div class="fish-note">{{ r.countNote }}</div>
                <div class="fish-foot">
                  <span class="load-mini">新增负载 {{ r.loadCm }}cm</span>
                  <button type="button" class="link-btn add" @click="addRecommended(r)">＋ 加入配单</button>
                </div>
              </article>
            </div>
          </template>
        </template>

        <!-- 空状态 -->
        <div v-if="!plan && !loading" class="empty-state">
          <div class="big-emoji">🐠</div>
          <h3>填好左边的缸和品种，生成第一份配鱼方案</h3>
          <p>不知道怎么选？点左侧任一“示例场景”，立刻看到冲突淘汰、条数分配与决策全过程。</p>
        </div>

        <footer class="site-footer">
          本工具基于常见观赏鱼经验参数做规则化规划，供店员配鱼与顾客沟通参考；实际混养还受个体性格、驯化、过滤成熟度与环境影响，新缸请先养水、分批下鱼。
          <br />Aquarium Advisor · Go 1.23 + Vue 3 + Vite · 40 品种 / 8 滤材 · 规则引擎与单元测试见仓库
        </footer>
      </div>
    </div>
  </div>
</template>
