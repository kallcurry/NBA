<script setup lang="ts">
import { computed, ref, watch, nextTick } from 'vue'
import { useRoute } from 'vue-router'
import { ChevronDown } from '@lucide/vue'
import { club, type Game } from '../api'
import type { Recap, PlayerLine } from '../recap'
import PlayerPhoto from './PlayerPhoto.vue'
import type { Directive } from 'vue'
const vStatChange: Directive<HTMLElement, number | null | undefined> = {
  updated(el, { value, oldValue }) {
    if (
      value == null ||
      oldValue == null ||
      value === oldValue ||
      document.body.classList.contains('calm') ||
      !el.animate
    )
      return
    el.animate([{ color: '#d5fbff', backgroundColor: '#339ed080', borderRadius: '8px' }, {}], {
      duration: 950,
      easing: 'ease-out',
    })
  },
}
const props = defineProps<{ game: Game; detail?: Recap; busy: boolean }>()
defineEmits<{ retry: [] }>()
const home = ref(false),
  expanded = ref<number>()
const requested = Number(useRoute().query.player)
let located = false
watch(
  () => props.detail,
  async (detail) => {
    if (located || !requested || !detail) return
    const side = [detail.Away, detail.Home].findIndex((t) => t.Players?.some((p) => p.PersonID === requested))
    if (side < 0) return
    located = true
    selectTeam(side)
    expanded.value = requested
    await nextTick()
    const row = document.querySelector<HTMLElement>('#players [data-person="' + requested + '"]')
    row?.scrollIntoView({ block: 'center', behavior: 'instant' })
    row?.querySelector('button')?.focus({ preventScroll: true })
  },
  { immediate: true },
)
function selectTeam(i: number) {
  home.value = i === 1
  expanded.value = undefined
}
const side = computed(() => (home.value ? props.detail?.Home : props.detail?.Away))
const name = (p: PlayerLine) => [p.FirstName, p.FamilyName].filter(Boolean).join(' ') || p.NameI
const players = computed(() => {
  const team = side.value
  const map = new Map<number, { p: PlayerLine; state: string; played: boolean }>()
  for (const p of team?.Players || []) {
    const comment = p.Comment?.trim() || ''
    const played =
      p.Status !== 'INACTIVE' && !!p.Statistics?.Minutes?.trim() && !/^(DNP|DND|NWT|INACTIVE)/i.test(comment)
    const state =
      p.Status === 'INACTIVE'
        ? '未激活'
        : played
          ? props.detail?.Source === '腾讯体育'
            ? '已出场'
            : p.Position
              ? '首发'
              : '替补'
          : /coach/i.test(comment)
            ? '未登场 · 教练决定'
            : comment
              ? '未登场'
              : props.game.done
                ? '未登场'
                : '暂未上场'
    map.set(p.PersonID, { p, played, state })
  }
  for (const p of team?.Inactives || [])
    if (!map.get(p.PersonID)?.played) map.set(p.PersonID, { p, state: '未激活', played: false })
  return [...map.values()].sort((a, b) => Number(b.played) - Number(a.played))
})
const cols = {
  Points: '得分',
  ReboundsTotal: '篮板',
  Assists: '助攻',
  Steals: '抢断',
  Blocks: '盖帽',
  Turnovers: '失误',
  FoulsPersonal: '犯规',
  PlusMinusPoints: '正负值',
} as const
function shooting(m: number | null | undefined, n: number | null | undefined) {
  return m == null || n == null ? '—' : `${m}/${n}` + (n ? ' · ' + ((100 * m) / n).toFixed(1) + '%' : '')
}
</script>
<template>
  <section class="box boxPlayers">
    <div class="row">
      <div class="sides">
        <h2>球员数据</h2>
        <button
          v-for="(id, i) in [game.a, game.b]"
          :key="id"
          :aria-pressed="home === (i === 1)"
          @click="selectTeam(i)"
        >
          <img :src="`/teams/${id}.svg`" alt="" />{{ club(id).name }}
          <b>{{ i === 0 ? game.AwayTeam.Score : game.HomeTeam.Score }}</b>
        </button>
      </div>
      <span v-if="players.length"
        >{{ players.filter((v) => v.played).length }} 人出场 · {{ players.length }} 人名单</span
      >
    </div>
    <template v-if="players.length"
      ><div class="statGrid columns">
        <span>球员</span><span>时间</span><span v-for="col in cols" :key="col">{{ col }}</span
        ><span />
      </div>
      <div v-for="{ p, played, state } in players" :key="p.PersonID" :data-person="p.PersonID" class="line">
        <button
          class="statGrid"
          :aria-expanded="expanded === p.PersonID"
          :disabled="!played"
          @click="expanded = expanded === p.PersonID ? undefined : p.PersonID"
        >
          <div class="identity">
            <PlayerPhoto :id="p.PersonID" :name="name(p)" />
            <div>
              <strong>{{ name(p) }}</strong><small v-if="played">{{ state }}</small>
            </div>
          </div>
          <template v-if="played && p.Statistics"
            ><span>{{ p.Statistics.Minutes }}</span
            ><b
              v-for="(_, key) in cols"
              :key="key"
              v-stat-change="
                game.live && ['Points', 'Assists', 'ReboundsTotal'].includes(key)
                  ? Number(p.Statistics[key])
                  : null
              "
              :class="{ pts: key === 'Points' }"
              >{{ key === 'PlusMinusPoints' && (p.Statistics[key] ?? 0) > 0 ? '+' : ''
              }}{{ p.Statistics[key] ?? '—' }}</b
            ><ChevronDown :size="18"
          /></template>
          <span class="reason" v-else :title="p.Comment || state">{{ state }}</span>
        </button>
        <div v-if="expanded === p.PersonID && p.Statistics" class="shooting">
          <span>投篮　{{ shooting(p.Statistics.FieldGoalsMade, p.Statistics.FieldGoalsAttempted) }}</span
          ><span
            >三分　{{ shooting(p.Statistics.ThreePointersMade, p.Statistics.ThreePointersAttempted) }}</span
          ><span>罚球　{{ shooting(p.Statistics.FreeThrowsMade, p.Statistics.FreeThrowsAttempted) }}</span>
        </div>
      </div></template
    >
    <p v-else>
      {{ busy ? '正在同步球员数据…' : '本场球员数据暂未同步' }}
      <button class="pill" v-if="!busy" @click="$emit('retry')">重试</button>
    </p>
  </section>
</template>
<style scoped>
#view .box.boxPlayers {
  margin-bottom: var(--space);
}
.boxPlayers > .row {
  position: sticky;
  top: 62px;
  z-index: 3;
  background: #162338f5;
  min-height: 55px;
  border-radius: 14px;
  padding-inline: 12px;
}
.sides,
.sides button,
.identity,
.shooting {
  display: flex;
  align-items: center;
  gap: 12px;
}
.sides h2 {
  margin: 0 8px 0 0 !important;
}
.sides button {
  background: #13243aba;
  padding: 4px 18px;
  font-weight: 650;
}
.sides button[aria-pressed='true'] {
  background: #345370;
  box-shadow: inset 0 0 0 1px #8cd6ff80;
}
.sides img {
  width: 34px;
  height: 34px;
  object-fit: contain;
}
.boxPlayers .row > span,
.columns,
.reason,
small {
  color: #b6cbe3;
}
.statGrid {
  width: 100%;
  display: grid;
  align-items: center;
  grid-template-columns: minmax(215px, 2.9fr) 1.05fr repeat(8, 1fr) 24px;
  padding: 8px;
  text-align: center;
  gap: 4px;
}
.columns {
  position: sticky;
  top: 117px;
  z-index: 2;
  background: #162338fa;
  border-radius: 12px;
  margin: 18px 0 4px;
}
.columns span:first-child,
.identity {
  text-align: left;
}
.line {
  border-top: 1px solid #ffffff10;
}
.line button {
  border-radius: 16px;
  font-size: clamp(16px, 1.13vw, 22px);
}
.line button:enabled:hover,
.line [aria-expanded='true'] {
  background: #94cfff0e;
}
.line [aria-expanded='true'] svg {
  transform: rotate(180deg);
}
.statGrid:disabled {
  cursor: default;
}
.line .reason {
  grid-column: 2/-1;
  text-align: left;
}
.pts {
  color: #94dfff;
  font-size: 1.25em;
}
.line small {
  font-size: 15px;
  display: block;
}
.shooting {
  padding: 14px 16px;
  justify-content: space-around;
  color: #ace4ff;
  background: #06132470;
  border-radius: 14px;
  margin: 4px 0 10px;
}
.boxPlayers p {
  display: flex;
  align-items: center;
  gap: 14px;
}
</style>
