<script setup lang="ts">
import { computed, ref, watch, onMounted, onUnmounted } from 'vue'
import { useRoute } from 'vue-router'
import { useStore } from '../store'
import Lights from '../components/Lights.vue'
import { openChannel, dateText, club, type Game } from '../api'
import TeamLink from '../components/TeamLink.vue'
import Book from '../components/Book.vue'
import RevealScores from '../components/RevealScores.vue'
import Recent from '../components/Recent.vue'
import { recap, type Recap } from '../recap'
import { magazine, type Story } from '../media'
import StoryGrid from '../components/StoryGrid.vue'
import BoxPlayers from '../components/BoxPlayers.vue'
import Report from '../components/Report.vue'
import TeamComparison from '../components/TeamComparison.vue'
const id = String(useRoute().params.id),
  s = useStore(),
  g = computed(() => s.byID(id)),
  dialog = ref<HTMLDialogElement>()
const snapshot = ref<Game>(),
  detail = ref<Recap>(),
  busy = ref(false),
  failed = ref(false)
const valid = computed(() =>
  g.value &&
  detail.value?.Away.Score === g.value.AwayTeam.Score &&
  detail.value?.Home.Score === g.value.HomeTeam.Score
    ? detail.value
    : undefined,
)
const displayed = computed(() => {
  const current = valid.value ? g.value : (snapshot.value ?? g.value)
  const split = detail.value?.Splits
  if (!current || !split?.[0]?.length || !split[1]?.length) return current
  const periods = (row: number[]) => row.map((Score) => ({ Score }))
  return {
    ...current,
    Period: current.done ? split[0].length : current.Period,
    AwayTeam: { ...current.AwayTeam, Periods: periods(split[0]) },
    HomeTeam: { ...current.HomeTeam, Periods: periods(split[1]) },
  }
})
async function load() {
  const match = g.value
  if (!match || busy.value || match.GameStatus === 1 || s.prefs.privacy) return
  busy.value = true
  try {
    const next = await recap(match)
    const latest = g.value
    if (latest && next.Away.Score === latest.AwayTeam.Score && next.Home.Score === latest.HomeTeam.Score) {
      snapshot.value = latest
      detail.value = next
      failed.value = !!next.Stale
    } else if (
      latest &&
      latest.live &&
      next.Away.Statistics &&
      next.Home.Statistics &&
      next.Away.Players?.length &&
      next.Home.Players?.length &&
      (!detail.value || next.Away.Score + next.Home.Score > detail.value.Away.Score + detail.value.Home.Score)
    ) {
      snapshot.value = {
        ...latest,
        AwayTeam: { ...latest.AwayTeam, Score: next.Away.Score, Periods: null },
        HomeTeam: { ...latest.HomeTeam, Score: next.Home.Score, Periods: null },
      }
      detail.value = next
      failed.value = !!next.Stale
    } else failed.value = true
  } catch {
    failed.value = true
  } finally {
    busy.value = false
  }
}
watch(
  [g, () => s.prefs.privacy],
  ([match, hidden], [previous, wasHidden]) => {
    if (match?.live && previous?.live && match.ObservedAt && !hidden && !wasHidden) return
    if (
      !valid.value ||
      !valid.value.Final ||
      failed.value ||
      !valid.value.Away.Statistics ||
      !valid.value.Home.Statistics ||
      !valid.value.Events?.length ||
      !valid.value.Away.Players?.length ||
      !valid.value.Home.Players?.length
    )
      load()
  },
  { immediate: true },
)
const localClips = ref<Story[]>([])
const clips = computed(() => [...localClips.value, ...(detail.value?.Clips || [])])
watch(
  () => g.value?.done && !s.prefs.privacy,
  async (enabled) => {
    if (!enabled || !g.value || !window.go?.main?.App) return
    const game = g.value
    try {
      const m = await magazine()
      if (g.value?.id !== game.id) return
      localClips.value = m.Items.filter(
        (v) =>
          v.Source === 'NBA 中国' &&
          v.Kind === '集锦' &&
          v.Title.includes(club(game.a).name) &&
          v.Title.includes(club(game.b).name) &&
          new Date(Date.parse(v.Date) + 8 * 3600000).toISOString().slice(0, 10) === game.date,
      )
    } catch {
      /* The game report remains usable independently. */
    }
  },
  { immediate: true },
)
async function open(key: 'nba' | 'qq') {
  dialog.value?.close()
  try {
    await openChannel(key)
    s.notify('直播平台地址已复制')
  } catch {
    s.notify('复制地址失败')
  }
}
function retry() {
  s.sync()
  s.loadWeek()
}
const links = computed(() => [
  ['overview', '比赛数据'],
  ['quarters', '分节得分'],
  ['compare', '球队对比'],
  ['players', '球员数据'],
  ...(clips.value.length ? [['clips', '集锦']] : []),
  ['recent', '近期比赛'],
])
const current = ref('overview'),
  pinned = ref(false),
  nav = ref<HTMLElement>()
let shell: HTMLElement | null = null
function updateNav() {
  if (!nav.value || !shell) return
  pinned.value = nav.value.getBoundingClientRect().top <= 1
  let section = 'overview'
  for (const [id] of links.value) {
    const el = document.getElementById(id)
    if (el && el.getBoundingClientRect().top <= nav.value.offsetHeight + 34) section = id
  }
  if (shell.scrollTop > 0 && shell.scrollTop + shell.clientHeight >= shell.scrollHeight - 2)
    section = 'recent'
  current.value = section
}
function jump(id: string) {
  const target = document.getElementById(id)
  if (!shell || !target || !nav.value) return
  const top =
    id === 'overview' ? 0 : target.getBoundingClientRect().top + shell.scrollTop - nav.value.offsetHeight - 10
  shell.scrollTo({ top, behavior: s.anim ? 'smooth' : 'instant' })
}
let refreshTimer = 0
onUnmounted(() => clearInterval(refreshTimer))
onMounted(() => {
  let check = 0
  refreshTimer = window.setInterval(() => {
    check++
    if (
      g.value?.live ||
      (g.value?.done && (!detail.value?.Final || (!detail.value.Clips?.length && check % 60 === 0)))
    )
      load()
  }, 5000)
  shell = document.querySelector('.shell')
  shell?.addEventListener('scroll', updateNav, { passive: true })
})
onUnmounted(() => shell?.removeEventListener('scroll', updateNav))
</script>
<template>
  <template v-if="g"
    ><div class="summary" :style="{ '--away': '#' + club(g.a).color, '--host': '#' + club(g.b).color }">
      <Lights />
      <div :title="'比分 · ' + (g.Source || 'NBA') + '　统计 · ' + (detail?.Source || 'NBA')">
        {{ dateText(g.date) }} · {{ s.status(g) }}
      </div>
      <div class="duel">
        <TeamLink :id="g.a" /><strong :class="{ masked: s.prefs.privacy && g.GameStatus > 1 }">{{
          s.score(g)
        }}</strong
        ><TeamLink :id="g.b" />
      </div>
      <div v-if="g.GameStatus === 1 || s.prefs.privacy" class="row">
        <RevealScores /><Book :g="g" /><button class="pill" @click="dialog?.showModal()">观赛渠道</button>
      </div>
    </div>
    <template v-if="g.GameStatus > 1 && !s.prefs.privacy && displayed">
      <div class="matchNav" ref="nav" :class="{ pinned }">
        <button
          v-for="[key, title] in links"
          :key="key"
          :data-report="key === 'overview' ? '' : undefined"
          :data-players="key === 'players' ? '' : undefined"
          :aria-current="current === key ? 'location' : undefined"
          @click="jump(key)"
        >
          {{ key === 'overview' && pinned && detail && !valid ? '统计至 ' + s.score(displayed) : title }}
        </button>
        <button v-if="!g.done" @click="dialog?.showModal()">观赛渠道</button>
      </div>
      <div v-if="(detail && !valid) || failed" class="detailNotice" role="status">
        {{
          valid
            ? '更新中断，已保留上次数据'
            : detail
              ? '以下统计截至 ' + s.score(displayed) + '，等待明细同步'
              : '本场明细暂未同步'
        }}<button v-if="!busy" @click="load">重试</button>
      </div>
      <section id="overview" class="report">
        <Report :game="displayed" :detail="detail" :busy="busy" @retry="load" />
      </section>
      <TeamComparison id="compare" :game="displayed" :detail="detail" :busy="busy" @retry="load" />
      <BoxPlayers id="players" :game="displayed" :detail="detail" :busy="busy" @retry="load" />
      <template v-if="clips.length"
        ><h2 id="clips">本场集锦与高光</h2>
        <StoryGrid :items="clips.slice(0, 8 + localClips.length)"
      /></template>
    </template>
    <div id="recent" class="twocol"><Recent v-for="n in [g.a, g.b]" :key="n" :id="n" :except="g.id" /></div>
    <dialog id="channels" ref="dialog">
      <div class="row">
        <h2>观赛渠道</h2>
        <button @click="dialog?.close()">关闭</button>
      </div>
      <button class="pill" @click="open('nba')">复制 NBA 直播地址</button
      ><button class="pill" @click="open('qq')">复制腾讯体育地址</button>
    </dialog></template
  >
  <div class="loading" v-else>
    {{ s.weekBusy ? '正在查询比赛…' : '暂时无法获取比赛' }}
    <button class="pill" @click="retry">重新同步</button>
  </div>
</template>
<style scoped>
#view.page-game .summary:has(+ .matchNav) {
  padding-bottom: 0;
}
.matchNav {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: clamp(5px, 0.75vw, 15px);
  position: sticky;
  top: 0;
  z-index: 9;
  padding: 8px 0 12px;
  margin-bottom: 8px;
  transition: background 0.2s;
}
.matchNav.pinned {
  background: #0b1627f7;
  box-shadow: 0 8px 24px #030a1626;
  border-radius: 0 0 20px 20px;
}
.matchNav button {
  font-weight: 650;
  background: #12243fc9;
  color: #d1e5ff;
  border: 1px solid #ffffff26;
  min-height: 42px;
  padding-inline: clamp(12px, 1.2vw, 22px);
  white-space: nowrap;
  transition:
    background 0.22s,
    color 0.22s;
}
.matchNav button:hover {
  background: #355776;
}
.matchNav button[aria-current] {
  background: #ecf7ff;
  color: #0b1829;
}
.detailNotice {
  color: #ffcb78;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 14px;
}
@media (max-width: 1160px) {
  .matchNav button {
    padding-inline: 7px;
    font-size: 15px;
  }
}
</style>
