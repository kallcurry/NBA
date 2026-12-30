<script setup lang="ts">
import { computed, ref, onMounted, onBeforeUnmount, watch } from 'vue'
import { init, use, type ECharts } from 'echarts/core'
import { LineChart } from 'echarts/charts'
import { GridComponent, TooltipComponent } from 'echarts/components'
import { CanvasRenderer } from 'echarts/renderers'
import { club, type Game } from '../api'
import { useStore } from '../store'
import TeamLink from './TeamLink.vue'
use([LineChart, GridComponent, TooltipComponent, CanvasRenderer])
const props = defineProps<{ game: Game }>(),
  s = useStore(),
  chart = ref<HTMLElement>()
const periods = computed(() => {
  const g = props.game,
    a = g.AwayTeam.Periods || [],
    b = g.HomeTeam.Periods || []
  let l = 0,
    r = 0
  return a.slice(0, Math.min(g.Period, b.length)).map(({ Score: x }, i) => {
    const before = l - r,
      y = b[i].Score
    l += x
    r += y
    return {
      x,
      y,
      l,
      r,
      label: i < 4 ? `第${i + 1}节` : `加时${i - 3}`,
      text:
        l === r
          ? '双方战平'
          : club(l > r ? g.a : g.b).name +
            ((l - r) * before < 0 ? '反超 ' : '领先 ') +
            Math.abs(l - r) +
            ' 分',
    }
  })
})
const peak = computed(() => Math.max(1, ...periods.value.flatMap((p) => [p.x, p.y])))
import { analyze, recap, duration, quarter, type Recap } from '../recap'
const detail = ref<Recap>(),
  range = ref(0),
  point = ref(-1),
  busy = ref(false)
const valid = computed(() =>
  detail.value?.Away.Score === props.game.AwayTeam.Score &&
  detail.value?.Home.Score === props.game.HomeTeam.Score
    ? detail.value
    : undefined,
)
const stats = computed(() => analyze(valid.value?.Events || []))
const full = computed(() => !!stats.value.plays.length)
const scopes = computed(() =>
  ['全场', quarter(Math.max(1, props.game.Period)), '末两分钟'].slice(0, props.game.Period >= 4 ? 3 : 2),
)
const start = computed(() =>
  !full.value || range.value === 0
    ? 0
    : range.value === 1
      ? duration(props.game.Period - 1)
      : duration(props.game.Period) - 120,
)
const recent = computed(() => stats.value.plays.filter((p) => p.seconds >= start.value))
const focus = computed(() => recent.value[point.value] || recent.value.at(-1))
const keyPlay = computed(
  () => [...stats.value.plays].reverse().find((p) => p.flip) || stats.value.plays.at(-1),
)
const name = (a: boolean) => club(a ? props.game.a : props.game.b).name
const compare = [
  ['投篮', 'FieldGoalsMade', 'FieldGoalsAttempted'],
  ['三分', 'ThreePointersMade', 'ThreePointersAttempted'],
  ['罚球', 'FreeThrowsMade', 'FreeThrowsAttempted'],
  ['篮板', 'ReboundsTotal'],
  ['前场篮板', 'ReboundsOffensive'],
  ['助攻', 'Assists'],
  ['抢断', 'Steals'],
  ['盖帽', 'Blocks'],
  ['失误', 'Turnovers'],
  ['犯规', 'FoulsPersonal'],
]
function boxStat(away: boolean, field: string, total?: string) {
  const side = away ? valid.value?.Away : valid.value?.Home
  const st = side?.Statistics
  if (!st) return '—'
  return total
    ? st[field] +
        '/' +
        st[total] +
        (st[total] ? ' · ' + ((100 * st[field]) / st[total]).toFixed(1) + '%' : '')
    : st[field]
}
let plot: ECharts | undefined, observer: ResizeObserver | undefined
async function load() {
  if (busy.value) return
  busy.value = true
  try {
    detail.value = await recap(props.game)
  } catch {
  } finally {
    busy.value = false
  }
}
function render() {
  if (!chart.value) return
  if (!plot) {
    plot = init(chart.value)
    observer = new ResizeObserver(() => plot?.resize())
    observer.observe(chart.value)
    plot.on('updateAxisPointer', (event: unknown) => {
      const x = (event as { axesInfo?: { value: number }[] }).axesInfo?.[0]?.value
      if (x == null) return
      point.value = recent.value.findLastIndex((p) => p.seconds <= x)
    })
    plot.getZr().on('globalout', () => {
      point.value = -1
    })
  }
  const points = recent.value,
    g = props.game,
    limit = Math.max(1, g.Period),
    end = duration(limit),
    before = stats.value.plays.filter((p) => p.seconds < start.value).at(-1)
  const data = full.value
    ? [[start.value, before?.margin || 0], ...points.map((p) => [p.seconds, p.margin])]
    : [[0, 0], ...periods.value.map((p, i) => [duration(i + 1), p.l - p.r])]
  if (full.value && g.done) data.push([end, data.at(-1)![1]])
  const max = Math.max(4, ...data.map((v) => Math.abs(v[1]))) + 1
  const interval =
    full.value && range.value === 2 ? 30 : full.value && range.value === 1 ? (limit > 4 ? 60 : 180) : 720
  const axis = (x: number) => {
    if (!range.value || !full.value) {
      if (!x) return '开场'
      if (x > 2880) return 'OT' + Math.round((x - 2880) / 300)
      return 'Q' + Math.round(x / 720)
    }
    const secs = Math.round(end - x)
    return Math.floor(secs / 60) + ':' + String(secs % 60).padStart(2, '0')
  }
  plot.setOption(
    {
      animation: s.anim,
      animationDuration: 560,
      animationDurationUpdate: 220,
      grid: { left: 34, right: 34, top: 24, bottom: 32 },
      tooltip: {
        trigger: 'axis',
        showContent: false,
        axisPointer: { snap: true, lineStyle: { color: '#fafcff9c' } },
      },
      xAxis: {
        type: 'value',
        min: start.value,
        max: end,
        interval,
        axisLine: { onZero: false, show: false },
        axisLabel: { color: '#c0d3ef', fontSize: 14, formatter: axis },
        splitLine: { lineStyle: { color: '#ffffff18', type: 'dashed' } },
      },
      yAxis: {
        type: 'value',
        min: -max,
        max,
        interval: max,
        axisLabel: { show: false },
        splitLine: { lineStyle: { color: ['transparent', '#c8def378', 'transparent'] } },
      },
      series: [1, -1].map((sign, i) => ({
        type: 'line',
        step: full.value ? 'end' : false,
        data: data.map(([x, y]) => [x, sign * Math.max(0, sign * y)]),
        symbol: 'circle',
        showSymbol: !full.value,
        symbolSize: 7,
        color: i ? '#ffbd71' : '#73dcff',
        lineStyle: { width: 2.4 },
        areaStyle: { opacity: 0.24 },
        label: {
          show: !full.value,
          position: i ? 'bottom' : 'top',
          color: '#fff',
          fontSize: 15,
          formatter: ({ value }: { value: number[] }) => (value[1] ? String(Math.abs(value[1])) : ''),
        },
      })),
    },
    { notMerge: true },
  )
}
onMounted(() => {
  render()
  load()
})
watch(
  () => props.game,
  () => {
    if (props.game.live || !valid.value || (props.game.done && !valid.value.Final)) load()
  },
)
watch(
  [periods, stats, range],
  () => {
    point.value = -1
    render()
  },
  { flush: 'post' },
)
onBeforeUnmount(() => {
  observer?.disconnect()
  plot?.dispose()
})
</script>
<template>
  <div class="box momentum" v-if="periods.length || full">
    <div class="row">
      <h2>{{ full ? '比分走势' : game.live ? '分节快照' : '节末分差' }}</h2>
      <div v-if="full" class="chips">
        <button v-for="(label, i) in scopes" :key="label" :class="{ on: range === i }" @click="range = i">
          {{ label }}
        </button>
      </div>
      <button v-else class="syncRecap" @click="load">{{ busy ? '同步逐回合…' : '重试逐回合' }}</button>
    </div>
    <div v-if="full" class="insights">
      <span
        >最大领先 <b>{{ name(true) }} {{ stats.leadA }} · {{ name(false) }} {{ stats.leadB }}</b></span
      ><span
        >交替领先 <b>{{ stats.changes }} 次</b></span
      ><span
        >战平 <b>{{ stats.ties }} 次</b></span
      ><span
        >最长得分潮 <b>{{ name(stats.best > 0) }} {{ Math.abs(stats.best) }}–0</b></span
      >
    </div>
    <div class="plotGrid">
      <div class="track">
        <span class="legendSide"><img :src="`/teams/${game.a}.svg`" alt="" />{{ name(true) }}领先</span>
        <div ref="chart" class="courtChart"></div>
        <span class="legendSide bottom"
          ><img :src="`/teams/${game.b}.svg`" alt="" />{{ name(false) }}领先</span
        >
      </div>
      <aside v-if="full" aria-label="得分回合">
        <template v-if="focus"
          ><span
            >{{ point >= 0 ? '选中回合' : '最近得分' }} · {{ quarter(focus.period) }} {{ focus.clock }}</span
          ><strong>{{ focus.a }} – {{ focus.b }}</strong
          ><b>{{ name(focus.away) }} · {{ focus.player }} +{{ focus.pts }}</b></template
        ><span v-else>该时段暂无得分</span>
        <div v-if="keyPlay?.flip && range === 0" class="turning">
          最近一次反超 · {{ quarter(keyPlay.period) }} {{ keyPlay.clock }}<br />{{
            keyPlay.player || name(keyPlay.away)
          }}　{{ keyPlay.a }} – {{ keyPlay.b }}
        </div>
      </aside>
    </div>
  </div>
  <div class="twocol recapBox" v-if="periods.length">
    <div class="box">
      <h2>逐节回顾</h2>
      <div v-for="p in periods" :key="p.label" class="period">
        <span>{{ p.label }}</span><strong>{{ p.text }}</strong
        ><b>{{ p.l }} – {{ p.r }}</b>
      </div>
    </div>
    <div class="box">
      <div class="row">
        <h2>分节得分</h2>
        <div class="matchKey">
          <span v-for="n in [game.a, game.b]" :key="n"
            ><img class="crest" :src="`/teams/${n}.svg`" :alt="club(n).name" :title="club(n).name"
          /></span>
        </div>
      </div>
      <div v-for="p in periods" :key="p.label" class="splitPoints">
        <b>{{ p.x }}</b><i :style="{ '--w': (100 * p.x) / peak + '%' }" /><span>{{ p.label }}</span
        ><i :style="{ '--w': (100 * p.y) / peak + '%' }" /><b>{{ p.y }}</b>
      </div>
    </div>
  </div>
  <div v-else-if="!full" class="box">分节数据暂未更新</div>
  <div class="box compare" v-if="valid?.Away.Statistics && valid?.Home.Statistics">
    <div class="row">
      <TeamLink :id="game.a" />
      <h2>技术统计</h2>
      <TeamLink :id="game.b" />
    </div>
    <div class="boxRow" v-for="[label, key, total] in compare" :key="key">
      <b>{{ boxStat(true, key, total) }}</b><span>{{ label }}</span
      ><b>{{ boxStat(false, key, total) }}</b>
    </div>
  </div>
</template>
<style scoped>
#view .box.momentum,
#view .box.compare {
  margin-bottom: var(--space);
}
.momentum .chips {
  margin: 0;
}
.momentum .chips button {
  white-space: nowrap;
  padding: 7px 18px;
  min-height: 38px;
}
.insights {
  display: flex;
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;
  padding: 14px 0;
  border-bottom: 1px solid #ffffff14;
  color: #bcd0e1;
}
.insights b {
  color: white;
  margin-left: 6px;
}
.plotGrid {
  display: flex;
  align-items: stretch;
  gap: 2%;
  margin-top: 16px;
}
.track {
  flex: 1;
  min-width: 0;
}
.courtChart {
  height: clamp(156px, 20vh, 284px);
  width: 100%;
}
.legendSide {
  display: flex;
  align-items: center;
  gap: 8px;
  color: #73dcff;
  font-weight: 650;
}
.legendSide.bottom {
  color: #ffbd71;
}
.legendSide img {
  height: 28px;
  width: 32px;
  object-fit: contain;
}
aside {
  display: flex;
  flex-direction: column;
  justify-content: center;
  background: #08142688;
  border: 1px solid #ffffff12;
  border-radius: 20px;
  padding: 16px 22px;
  width: clamp(270px, 24vw, 440px);
  color: #b4cae2;
  gap: 6px;
}
aside strong {
  font: 700 clamp(36px, 3.5vw, 66px) Bar;
  color: white;
}
aside b {
  color: #bce6ff;
}
.turning {
  margin-top: 10px;
  border-top: 1px solid #ffffff1a;
  padding-top: 10px;
  line-height: 1.7;
}
.syncRecap {
  color: #a2d4ff;
}
.boxRow {
  display: grid;
  grid-template-columns: 1fr 1fr 1fr;
  text-align: center;
  border-top: 1px solid #ffffff12;
  padding: 11px 0;
}
.boxRow b:first-child {
  color: #92dfff;
}
.boxRow b:last-child {
  color: #ffc07a;
}
</style>
