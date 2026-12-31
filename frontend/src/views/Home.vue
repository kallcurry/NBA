<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted, watch, nextTick } from 'vue'
import { storeToRefs } from 'pinia'
import { useStore } from '../store'
import { EyeOff, Radio } from '@lucide/vue'
import Lights from '../components/Lights.vue'
import { club, today } from '../api'
import DatePicker from '../components/DatePicker.vue'
import Portrait from '../components/Portrait.vue'
import RevealScores from '../components/RevealScores.vue'
import Book from '../components/Book.vue'
const s = useStore(),
  { hero: g, board, rows } = storeToRefs(s)
const rail = ref<HTMLElement>(),
  cols = ref(5),
  prev = ref(false),
  next = ref(false),
  resizing = ref(false)
const ids = computed(() => rows.value.map((t) => t.id).join(','))
const syncText = computed(() =>
  !board.value ? '同步中' : board.value.stale ? (s.games.length ? '离线缓存' : '重试') : '已同步',
)
let resize = 0
function preview(id: string) {
  s.focus = id
}
// Keep the visible strip and one neighbour mounted so switching never reassigns image sources.
const firstVisible = ref(0)
const covers = computed(() =>
  rows.value.filter(
    (v, i) => v.id === g.value?.id || (i >= firstVisible.value - 1 && i <= firstVisible.value + cols.value),
  ),
)
function update() {
  const el = rail.value
  if (el) {
    firstVisible.value = Math.floor(el.scrollLeft / ((el.clientWidth + gap(el)) / cols.value)) || 0
    prev.value = el.scrollLeft > 1
    next.value = el.scrollWidth - el.clientWidth - el.scrollLeft > 1
  }
}
function gap(el: HTMLElement) {
  return parseFloat(getComputedStyle(el).columnGap)
}
function slide(dir: number) {
  const el = rail.value
  if (el) el.scrollBy({ left: dir * (el.clientWidth + gap(el)), behavior: s.anim ? 'smooth' : 'instant' })
}
function reveal(smooth = false) {
  const el = rail.value
  if (!el) return
  const i = rows.value.findIndex((v) => v.id === g.value?.id)
  const pitch = (el.clientWidth + gap(el)) / cols.value
  const first = Math.round(el.scrollLeft / pitch)
  const left = Math.max(0, Math.min(i, Math.max(first, i - cols.value + 1))) * pitch
  el.scrollTo({ left, behavior: smooth && s.anim ? 'smooth' : 'instant' })
  update()
}
async function layout() {
  const el = rail.value
  if (!el?.clientWidth) return
  const desired = Math.max(198, Math.min(410, innerWidth * 0.087 + 86))
  cols.value = Math.max(
    1,
    Math.min(rows.value.length, Math.floor((el.clientWidth + gap(el)) / (desired + gap(el)))),
  )
  await nextTick()
  reveal()
  requestAnimationFrame(() => reveal())
}
function sized() {
  clearTimeout(resize)
  resizing.value = true
  layout()
  resize = window.setTimeout(() => (resizing.value = false), 180)
}
function step(n: number) {
  const list = rows.value
  if (!list.length) return
  s.focus = list[(list.findIndex((v) => v.id === g.value?.id) + n + list.length) % list.length].id
  nextTick(() => reveal(true))
}
function key(e: KeyboardEvent) {
  if (
    !document.querySelector('dialog[open]') &&
    !e.altKey &&
    !(e.target instanceof HTMLInputElement) &&
    ['ArrowLeft', 'ArrowRight'].includes(e.key)
  ) {
    e.preventDefault()
    step(e.key === 'ArrowLeft' ? -1 : 1)
  }
}
watch(
  ids,
  () => {
    if (!rows.value.some((t) => t.id === s.focus)) s.focus = ''
    nextTick(() => layout())
  },
  { flush: 'post' },
)
// Sample only the visible home screen. Slow compositors should spend their
// frame budget on the selected game, not continuous full-window effects.
let sampleFrame = 0
let started = 0
let frames = 0
function sample(now: number) {
  if (document.hidden) {
    started = 0
    frames = 0
  } else if (!started) started = now
  else if (now - started >= 1200) {
    if ((frames * 1000) / (now - started) < 26) document.body.classList.add('lowFrames')
    return
  }
  frames++
  sampleFrame = requestAnimationFrame(sample)
}
const observer = new ResizeObserver(() => layout())
onMounted(() => {
  if (s.anim && !document.body.classList.contains('lowFrames')) sampleFrame = requestAnimationFrame(sample)
  if (rail.value) observer.observe(rail.value)
  layout()
  window.addEventListener('keydown', key)
  window.addEventListener('resize', sized)
})
onUnmounted(() => {
  cancelAnimationFrame(sampleFrame)
  observer.disconnect()
  window.removeEventListener('keydown', key)
  window.removeEventListener('resize', sized)
  clearTimeout(resize)
})
</script>
<template>
  <div class="home" :class="{ resizing }">
    <div class="stage">
      <Lights />
      <div id="feature">
        <div
          v-if="g"
          class="bill"
          :style="{ '--away': '#' + club(g.a).color, '--host': '#' + club(g.b).color }"
        >
          <div
            v-for="match in covers"
            :key="match.id"
            class="stars"
            :aria-hidden="match.id !== g.id"
            :data-left="club(match.a).abbr"
            :data-right="club(match.b).abbr"
          >
            <Portrait :team="match.AwayTeam" /><Portrait :team="match.HomeTeam" />
          </div>
          <RouterLink class="feature" :to="'/game/' + g.id">
            <div class="teams">
              <span><img class="crest" :src="`/teams/${g.a}.svg`" alt="" />{{ club(g.a).name }}</span
              ><em>VS</em
              ><span><img class="crest" :src="`/teams/${g.b}.svg`" alt="" />{{ club(g.b).name }}</span>
            </div>
            <div class="tipoff" :class="{ masked: s.prefs.privacy && g.GameStatus > 1 }">
              {{ s.score(g) }}
            </div>
            <small>{{ s.status(g) }}</small>
            <div class="open">进入比赛　›</div>
          </RouterLink>
        </div>
        <div class="empty" v-else>
          {{
            !board
              ? '同步赛程中…'
              : board.stale
                ? '赛程暂时不可用'
                : s.mine
                  ? '暂无关注球队的比赛'
                  : s.day > today()
                    ? '当天暂无已公布的比赛'
                    : '当天没有比赛'
          }}
        </div>
      </div>
      <div class="carousel" v-if="rows.length > 1">
        <button id="prevGame" aria-label="上一场" @click="step(-1)">‹</button>
        <div id="dots"><i v-for="t in rows" :key="t.id" :class="{ active: g?.id === t.id }" /></div>
        <button id="nextGame" aria-label="下一场" @click="step(1)">›</button>
      </div>
    </div>
    <section class="schedule">
      <div class="row">
        <DatePicker />
        <div class="filters">
          <label><input type="radio" v-model="s.mine" :value="false" name="filter" />全部比赛</label
          ><label
            ><input type="radio" id="favFilter" name="filter" v-model="s.mine" :value="true" />我的球队</label
          >
        </div>
        <button
          id="sync"
          :aria-label="syncText + ' · 刷新赛程'"
          :class="{ warn: board?.stale }"
          @click="s.sync"
          :title="
            board?.at
              ? (g?.Source || 'NBA') + ' · 上次获取 ' + new Date(board.at).toLocaleString() + ' · 点击刷新'
              : '重新获取赛况'
          "
        >
          <Radio v-if="board && !board.stale" :size="20" /><template v-else>{{ syncText }}</template>
        </button>
        <RevealScores />
        <RouterLink class="allTeams" to="/teams">全部球队　›</RouterLink
        ><RouterLink v-if="s.games.length >= 2" class="trackBtn" to="/dual"
          ><svg width="19" height="19" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2" fill="none">
            <rect x="2" y="4" width="8" height="16" rx="2" />
            <rect x="14" y="4" width="8" height="16" rx="2" /></svg
          >双场追踪</RouterLink
        >
      </div>
      <div class="rail" v-show="rows.length" :class="{ fits: rows.length <= cols }">
        <button id="railPrev" aria-label="上一组比赛" :disabled="!prev" @click="slide(-1)">‹</button>
        <div ref="rail" class="fixtureList" :style="{ '--count': cols }" @scroll="update">
          <article
            v-for="(t, index) in rows"
            :key="t.id"
            :style="{
              '--order': index % cols,
              '--away': '#' + club(t.a).color,
              '--host': '#' + club(t.b).color,
            }"
            class="ticket"
            :class="{ selected: g?.id === t.id, live: t.live && !s.stale(t) }"
            @pointerenter="preview(t.id)"
            @focusin="s.focus = t.id"
          >
            <RouterLink
              class="gameLink"
              :to="'/game/' + t.id"
              @click="s.focus = t.id"
              :aria-label="club(t.a).name + ' 对 ' + club(t.b).name + ' ' + s.score(t)"
              ><time>{{ t.done ? '已结束' : t.live ? s.status(t) : t.time }}</time
              ><span class="state">{{
                t.done
                  ? '图文 / 数据'
                  : t.live
                    ? s.stale(t)
                      ? ''
                      : '比赛中'
                    : t.start <= Date.now()
                      ? s.status(t)
                      : ''
              }}</span></RouterLink
            ><Book :g="t" />
            <div class="side" v-for="side in [t.AwayTeam, t.HomeTeam]" :key="side.TeamID">
              <img class="crest" :src="`/teams/${side.TeamID - 1610612700}.svg`" alt="" />{{
                club(side.TeamID - 1610612700).name
              }}<b
                v-if="!s.prefs.privacy"
                class="result"
                :class="{ behind: t.done && side.Score < Math.max(t.AwayTeam.Score, t.HomeTeam.Score) }"
                :key="side.Score"
                >{{ t.GameStatus > 1 ? side.Score : '' }}</b
              ><span v-else-if="t.GameStatus > 1" class="result"><EyeOff :size="17" /></span>
            </div>
          </article>
        </div>
        <button id="railNext" aria-label="下一组比赛" :disabled="!next" @click="slide(1)">›</button>
      </div>
    </section>
  </div>
</template>
