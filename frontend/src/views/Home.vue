<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted, watch, nextTick } from 'vue'
import { storeToRefs } from 'pinia'
import { useStore } from '../store'
import Lights from '../components/Lights.vue'
import { club, today } from '../api'
import DatePicker from '../components/DatePicker.vue'
import Portrait from '../components/Portrait.vue'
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
let hover = 0,
  resize = 0
function cancelPreview() {
  clearTimeout(hover)
}
function preview(id: string) {
  clearTimeout(hover)
  if (!resizing.value) hover = window.setTimeout(() => (s.focus = id), 110)
}
function update() {
  const el = rail.value
  if (el) {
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
  clearTimeout(hover)
  clearTimeout(resize)
  resizing.value = true
  layout()
  resize = window.setTimeout(() => (resizing.value = false), 180)
}
function step(n: number) {
  clearTimeout(hover)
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
    clearTimeout(hover)
    if (!rows.value.some((t) => t.id === s.focus)) s.focus = ''
    nextTick(() => layout())
  },
  { flush: 'post' },
)
const observer = new ResizeObserver(() => layout())
onMounted(() => {
  if (rail.value) observer.observe(rail.value)
  layout()
  window.addEventListener('keydown', key)
  window.addEventListener('resize', sized)
})
onUnmounted(() => {
  observer.disconnect()
  window.removeEventListener('keydown', key)
  window.removeEventListener('resize', sized)
  clearTimeout(hover)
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
          :key="g.id"
          class="bill"
          :style="{ '--away': '#' + club(g.a).color, '--host': '#' + club(g.b).color }"
        >
          <div class="stars" :data-left="club(g.a).abbr" :data-right="club(g.b).abbr">
            <Portrait :team="g.AwayTeam" /><Portrait :team="g.HomeTeam" />
          </div>
          <RouterLink class="feature" :to="'/game/' + g.id">
            <div class="teams">
              <span><img class="crest" :src="`/teams/${g.a}.svg`" alt="" />{{ club(g.a).name }}</span
              ><em>VS</em
              ><span><img class="crest" :src="`/teams/${g.b}.svg`" alt="" />{{ club(g.b).name }}</span>
            </div>
            <div class="tipoff" :key="s.score(g)">{{ s.score(g) }}</div>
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
          :class="{ warn: board?.stale }"
          @click="s.sync"
          :title="
            board?.at ? '上次获取 ' + new Date(board.at).toLocaleString() + ' · 点击刷新' : '重新获取赛况'
          "
        >
          {{ syncText }}
        </button>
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
            :style="{ '--order': index % cols }"
            class="ticket"
            :class="{ selected: g?.id === t.id, live: t.live && !s.stale(t) }"
            @pointerenter="preview(t.id)"
            @mouseleave="cancelPreview"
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
              }}<b class="result" :key="side.Score">{{
                t.GameStatus > 1 && !s.prefs.privacy ? side.Score : ''
              }}</b>
            </div>
          </article>
        </div>
        <button id="railNext" aria-label="下一组比赛" :disabled="!next" @click="slide(1)">›</button>
      </div>
    </section>
  </div>
</template>
