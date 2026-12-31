<script setup lang="ts">
import { computed, onMounted, onUnmounted, watch } from 'vue'
import { useRoute } from 'vue-router'
import { Trophy, ListOrdered, Activity, ArrowUpRight } from '@lucide/vue'
import { useSeason, pct } from '../season'
import { club, dateText } from '../api'
import FollowStar from '../components/FollowStar.vue'
import Recent from '../components/Recent.vue'
import Bracket from '../components/Bracket.vue'
import DatePicker from '../components/DatePicker.vue'
import { useStore } from '../store'
import Roster from '../components/Roster.vue'
const route = useRoute(),
  id = Number(route.params.id),
  s = useSeason(),
  r = computed(() => s.get(id)),
  play = route.path === '/playoffs'
const schedule = useStore()
function rememberGame(game: string) {
  history.replaceState({ ...history.state, lastGame: game }, '')
}
watch(
  () => schedule.day,
  () => {
    if (club(id)) schedule.loadWeek()
  },
)
const fields = { Points: '得分', Allowed: '失分', Rebounds: '篮板', Assists: '助攻' } as const
const stat = (n: number | null | undefined) => (n == null ? '—' : n.toFixed(1))
const reload = () => s.refresh(id)
let interval: number
onMounted(() => {
  reload()
  const game = history.state?.lastGame
  if (/^\d{10}$/.test(game))
    requestAnimationFrame(() =>
      document.querySelector<HTMLAnchorElement>('.lastTen a[href*="' + game + '"]')?.focus(),
    )
  interval = window.setInterval(reload, 1800000)
})
onUnmounted(() => clearInterval(interval))
</script>
<template>
  <div class="row seasonHead">
    <h1>
      {{ club(id)?.name || '球队' }} <span>{{ s.season }}</span>
    </h1>
    <button v-if="s.failed || s.stale" class="warn" @click="reload">
      {{ s.busy ? '同步中' : s.failed ? '部分数据缺失 · 重试' : '离线缓存 · 重试' }}</button><span
      v-else-if="s.busy"
      class="pending"
      >同步中 {{ s.records.size }} / 30</span
    >
    <FollowStar v-if="club(id)" :id="id" />
    <div v-if="!club(id)" class="segments">
      <RouterLink to="/teams"><ListOrdered :size="19" />排名</RouterLink
      ><RouterLink to="/playoffs"><Trophy :size="18" />季后赛</RouterLink>
    </div>
  </div>
  <template v-if="club(id)"
    ><div class="seasonSummary box" :style="{ '--accent': '#' + club(id).color }">
      <div class="record">
        <img :src="`/teams/${id}.svg`" alt="" />
        <div>
          <h2>{{ club(id).west ? '西部' : '东部' }} · {{ r?.Rank ? '第 ' + r.Rank + ' 名' : '待定' }}</h2>
          <strong>{{ r ? `${r.Wins} 胜 ${r.Losses} 负` : '—' }}</strong>
          <p>{{ r ? pct(r) : '—' }}</p>
        </div>
      </div>
      <div class="averages">
        <div v-for="(label, k) in fields" :key="k">
          <span>场均{{ label }}</span
          ><b>{{ stat(r?.[k]) }}</b>
        </div>
        <div>
          <span>场均净胜</span
          ><b>{{ r?.Points != null && r.Allowed != null ? stat(r.Points - r.Allowed) : '—' }}</b>
        </div>
      </div>
    </div>
    <Roster :id="id" :players="r?.Roster || []" :busy="s.busy" />
    <div class="row recentHead">
      <h2>球队赛程</h2>
      <DatePicker />
      <div v-if="r?.LastTen?.length && !schedule.prefs.privacy" class="lastTen">
        <Activity :size="19" />近 {{ r.LastTen.length }} 场
        <RouterLink
          v-for="m in r.LastTen"
          :key="m.ID"
          :to="{ path: '/game/' + m.ID, query: { date: m.Date } }"
          :class="{ won: m.Won }"
          :aria-label="dateText(m.Date) + ' 对 ' + club(m.Opponent).name + ' ' + m.For + ' 比 ' + m.Against"
          @click="rememberGame(m.ID)"
          >{{ m.Won ? '胜' : '负'
          }}<span
            >{{ dateText(m.Date) }} · {{ club(m.Opponent).name }}　{{ m.For }} – {{ m.Against }}</span
          ></RouterLink
        >
      </div>
    </div>
    <Recent :id="id"
  /></template>
  <Bracket v-else-if="play" />
  <div v-else class="twocol standings">
    <section class="box" v-for="c in s.conferences" :key="c.name">
      <h2>{{ c.name }}</h2>
      <div class="rankLine labels">
        <span>#</span><span>球队</span><span>胜 / 负</span><span>胜率</span><span>关注</span>
      </div>
      <div
        class="rankLine"
        v-for="t in c.teams"
        :key="t.id"
        :class="{ cut: [6, 10].includes(s.get(t.id)?.Rank || 0) }"
      >
        <em :class="{ direct: (s.get(t.id)?.Rank || 99) <= 6, playin: (s.get(t.id)?.Rank || 99) <= 10 }">{{
          s.get(t.id)?.Rank || '–'
        }}</em>
        <RouterLink class="teamlink" :to="'/team/' + t.id"
          ><img class="crest" :src="`/teams/${t.id}.svg`" alt="" />{{ t.name }}<ArrowUpRight :size="15"
        /></RouterLink>
        <span>{{ s.get(t.id) ? `${s.get(t.id)!.Wins} / ${s.get(t.id)!.Losses}` : '—' }}</span><span
          class="pct"
          >{{ s.get(t.id) ? pct(s.get(t.id)!) : '—'
          }}<i
            v-if="s.get(t.id) && s.get(t.id)!.Wins + s.get(t.id)!.Losses > 0"
            :style="{ '--pct': (100 * s.get(t.id)!.Wins) / (s.get(t.id)!.Wins + s.get(t.id)!.Losses) + '%' }"
            aria-hidden="true"
        /></span>
        <FollowStar :id="t.id" />
      </div>
    </section>
  </div>
</template>
