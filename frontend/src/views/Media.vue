<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { Play, ChevronRight, RefreshCw, EyeOff } from '@lucide/vue'
import { artwork, magazine, openStory, stamp, headline, type Story } from '../media'
import { useStore } from '../store'
import { club } from '../api'
import type { Appearance } from '../topPlayers'
import TopPlayers from '../components/TopPlayers.vue'
import StoryGrid from '../components/StoryGrid.vue'
import RevealScores from '../components/RevealScores.vue'
const s = useStore(),
  items = ref<Story[]>([]),
  busy = ref(false),
  failed = ref(false),
  filter = ref(history.state?.topPlayers ? '十佳球' : '推荐')
const list = computed(() =>
  filter.value === '推荐' ? items.value : items.value.filter((v) => v.Kind === filter.value),
)
const lead = computed(() => {
  if (filter.value === '推荐' || filter.value === '十佳球') {
    return (
      list.value.find((v) => v.Kind === '十佳球' && v.Source === 'NBA 中国') ||
      list.value.find((v) => v.Kind === '十佳球' && v.Tags?.length && v.PlayDate) ||
      list.value.find((v) => v.Kind === '十佳球') ||
      list.value[0]
    )
  }
  return list.value.find((v) => v.Source === 'NBA 中国') || list.value[0]
})
const preview = ref('')
const queue = computed(() => {
  const others = list.value.filter((v) => v !== lead.value)
  if (others.length < 3) return []
  const picks: Story[] = []
  for (const kind of ['集锦', '高光', '资讯']) {
    const preferred =
      kind === '高光'
        ? others.find(
            (v) => v.Kind === kind && v.Source === 'NBA 中国' && v.Image && /vs|\d+分/i.test(v.Title),
          )
        : undefined
    const item =
      preferred ||
      others.find((v) => v.Kind === kind && (v.Source === 'NBA 中国' || kind === '资讯') && v.Image)
    if (item) picks.push(item)
  }
  return [...new Set([...picks, ...others])].slice(0, 3)
})
const hero = computed(() => queue.value.find((v) => v.Link === preview.value) || lead.value)
const rest = computed(() => list.value.filter((v) => v !== lead.value && !queue.value.includes(v)))
function showItem(v?: Story) {
  preview.value = v?.Link || ''
}
function select(k: string) {
  preview.value = ''
  filter.value = k
  history.replaceState({ ...history.state, topPlayers: k === '十佳球' }, '')
}
const cover = ref<Appearance>()
let interval: number
async function refresh() {
  if (busy.value) return
  busy.value = true
  try {
    const next = await magazine()
    const old = new Map(items.value.map((v) => [v.Link, v]))
    items.value = Array.from(new Map(next.Items.map((v) => [v.Link, v])).values(), (v) => {
      const cached = old.get(v.Link)
      return cached && JSON.stringify(v) === JSON.stringify(cached) ? cached : v
    })
    failed.value = next.Stale
  } catch {
    failed.value = true
  } finally {
    busy.value = false
  }
}
onMounted(() => {
  refresh()
  interval = window.setInterval(refresh, 120000)
})
onUnmounted(() => clearInterval(interval))
</script>
<template>
  <div class="press">
    <h1>场边资讯</h1>
    <div class="segments" :style="{ '--tab': ['推荐', '资讯', '集锦', '高光', '十佳球'].indexOf(filter) }">
      <button
        v-for="k in ['推荐', '资讯', '集锦', '高光', '十佳球']"
        :key="k"
        :aria-pressed="filter === k"
        @click="select(k)"
      >
        {{ k }}
      </button>
    </div>
    <button title="刷新资讯" aria-label="刷新资讯" :disabled="busy" @click="refresh">
      <RefreshCw :size="19" :class="{ spin: busy }" />
    </button>
  </div>
  <div class="quiet" v-if="s.prefs.privacy">
    <EyeOff :size="34" />防剧透已开启，资讯可能包含赛果<RevealScores />
  </div>
  <template v-else>
    <button v-if="failed" class="pill" @click="refresh">
      {{ items.length ? '正在显示上次的资讯 · 重试' : '资讯暂时无法获取 · 重试' }}
    </button>
    <template v-if="hero">
      <div
        class="program"
        :class="{ paired: queue.length }"
        @mouseleave="showItem()"
        @focusout="
          !($event.currentTarget as HTMLElement).contains($event.relatedTarget as Node) && showItem()
        "
      >
        <button class="leadStory" :title="headline(hero)" @click="openStory(hero)">
          <img
            v-if="hero.Image && hero.Kind !== '十佳球'"
            :key="hero.Link"
            :src="artwork(hero)"
            fetchpriority="high"
            alt=""
            referrerpolicy="no-referrer"
            @error="($event.target as HTMLImageElement).hidden = true"
          />
          <div class="tenArt" v-else-if="hero.Kind === '十佳球'" aria-hidden="true"><i>10</i></div>
          <div class="copy" :key="hero.Title">
            <div class="tag">{{ hero.Kind }}　{{ stamp(hero).slice(0, 5) }}</div>
            <strong>{{ headline(hero) }}</strong>
            <b
              v-if="hero === lead && hero.Kind === '十佳球' && hero.Tags?.length && cover"
              class="featuredName"
              >{{ cover.name }} · {{ club(cover.team).name }}</b
            >
            <span
              ><Play v-if="hero.Kind !== '资讯'" :size="18" fill="currentColor" />{{
                hero.Kind === '资讯' ? '阅读全文' : '观看视频'
              }}
              {{ hero.Duration }} <ChevronRight :size="18"
            /></span>
          </div>
        </button>
        <div v-if="queue.length" class="queue">
          <button
            v-for="entry in queue"
            :key="entry.Link"
            :class="{ peek: entry === hero }"
            @pointerenter="showItem(entry)"
            @focus="showItem(entry)"
            @click="openStory(entry)"
            :title="headline(entry)"
          >
            <div class="queueThumb">
              <img
                v-if="entry.Image"
                :src="artwork(entry)"
                alt=""
                referrerpolicy="no-referrer"
                @error="($event.target as HTMLImageElement).hidden = true"
              /><Play v-if="entry.Kind !== '资讯'" fill="currentColor" :size="14" />
            </div>
            <div>
              <time>{{ entry.Kind }}　{{ entry.Duration || stamp(entry).slice(0, 5) }}</time
              ><strong>{{ headline(entry) }}</strong>
            </div>
          </button>
        </div>
      </div>
      <TopPlayers
        v-if="lead?.Kind === '十佳球' && lead.PlayDate && lead.Tags?.length"
        :story="lead"
        :full="filter === '十佳球'"
        @more="select('十佳球')"
        @cover="cover = $event"
      />
      <StoryGrid :items="rest" />
    </template>
    <div class="quiet" v-else-if="!failed">{{ busy ? '正在同步 NBA 资讯…' : 'NBA 暂未发布这类内容' }}</div>
  </template>
</template>
<style scoped>
.press,
.press button,
.press .segments,
.copy span,
.quiet {
  display: flex;
  align-items: center;
  justify-content: center;
}
.press {
  justify-content: space-between;
  gap: 18px;
  margin: 6px 0 22px;
}
.press h1 {
  margin: 0 !important;
}
.press button {
  padding: 10px 18px;
  font-weight: 650;
  color: #c4d7ee;
}
.press .segments {
  background: #192841;
  border-radius: 32px;
  padding: 4px;
}
.press button:is(:hover, [aria-pressed='true']) {
  background: #b3e6ff;
  color: #08213b;
}
.leadStory {
  display: block;
  position: relative;
  overflow: hidden;
  text-align: left;
  width: 100%;
  height: clamp(270px, 36vh, 580px);
  border-radius: 28px;
  margin-bottom: var(--space);
  background: #10213d url(/court.png) center/cover;
  animation: rise 0.24s ease-out;
}
.leadStory img {
  position: absolute;
  right: 0;
  top: 0;
  width: 65%;
  height: 100%;
  object-fit: cover;
  object-position: 50% 35%;
  transition: transform 0.52s;
}
.leadStory:hover img {
  transform: scale(1.025);
}
.copy {
  position: absolute;
  inset: 0;
  display: flex;
  align-items: flex-start;
  justify-content: center;
  gap: clamp(12px, 2vh, 30px);
  padding-left: 4%;
  background: linear-gradient(100deg, #132b4b 0%, #102139 35%, #11233ac9 44%, transparent 73%);
  flex-direction: column;
}
.tag {
  color: #92daff;
  font-weight: 600;
  letter-spacing: 1px;
}
.featuredName {
  font-size: clamp(18px, 1.4vw, 30px);
  color: #cdeaff;
}
.copy strong {
  font-size: clamp(26px, min(2.85vw, 4.2vh), 64px);
  line-height: 1.16;
  max-width: 53%;
  white-space: normal;
  display: -webkit-box;
  -webkit-line-clamp: 3;
  -webkit-box-orient: vertical;
  overflow: hidden;
}
.copy span {
  gap: 10px;
  color: #10233a;
  background: #e5f5ff;
  border-radius: 30px;
  padding: 12px 20px;
  font-weight: 700;
}
.quiet {
  flex-direction: column;
  gap: 22px;
  min-height: 42vh;
  background: #11213aba;
  border-radius: 28px;
}
.spin {
  animation: rotate 1.2s linear infinite;
}
@keyframes rotate {
  to {
    transform: rotate(360deg);
  }
}
.press {
  display: grid;
  grid-template-columns: 1fr auto 1fr;
}
.press > button {
  justify-self: end;
}
.press .segments {
  position: relative;
  display: grid;
  grid-template-columns: repeat(5, 1fr);
  background: #121c29;
  isolation: isolate;
  border: 1px solid #ffffff0f;
}
.segments::before {
  content: '';
  position: absolute;
  inset: 4px auto 4px 4px;
  width: calc((100% - 8px) / 5);
  border-radius: 40px;
  transform: translateX(calc(var(--tab) * 100%));
  background: var(--mint);
  transition: transform 0.32s var(--ease);
  z-index: -1;
}
.press .segments button {
  padding-inline: clamp(10px, 1.3vw, 26px);
  background: none;
  transition: color 0.18s;
}
.segments button:hover:not([aria-pressed='true']) {
  color: white;
}
.program {
  display: grid;
  gap: var(--space);
  margin-bottom: var(--space);
  --height: clamp(310px, 38vh, 570px);
}
.program.paired {
  grid-template-columns: minmax(0, 2fr) minmax(310px, 1fr);
}
.program .leadStory {
  height: var(--height);
  margin: 0;
  border-radius: var(--curve);
  isolation: isolate;
  box-shadow: inset 0 0 0 1px #ffffff18;
}
.leadStory img {
  width: 85%;
  animation: reveal 0.38s var(--ease);
}
.copy {
  background:
    linear-gradient(90deg, #0d192afa, #101e30d6 34%, #0d213833 76%, transparent),
    linear-gradient(0deg, #08101e9c, transparent 58%);
  padding: 4.7%;
  animation: reveal 0.25s var(--ease);
}
.copy strong {
  max-width: 68%;
  font-size: clamp(24px, 2.4vw, 48px);
  line-height: 1.28;
  -webkit-line-clamp: 2;
  letter-spacing: -0.03em;
  text-wrap: balance;
}
.copy span {
  background: var(--mint);
  color: #08241c;
  padding: 12px 19px;
  transition: transform 0.25s var(--ease);
}
.leadStory:hover .copy span {
  transform: translateX(5px);
}
.tag {
  color: #cef8ec;
  letter-spacing: 0.03em;
}
.tenArt {
  position: absolute;
  inset: 0;
  display: grid;
  align-items: center;
  justify-items: end;
  background:
    radial-gradient(ellipse at 86% 60%, #ef683a, var(--ember) 11%, #92433280 45%, transparent 73%),
    linear-gradient(115deg, #11273b, #27303a80);
  overflow: hidden;
}
.tenArt:before {
  content: '';
  position: absolute;
  inset: -40% -7% -40% 43%;
  background: repeating-radial-gradient(ellipse at center, transparent 0 16px, #fff3 17px 18px);
  transform: rotate(-30deg) skew(-16deg);
  mask-image: linear-gradient(90deg, transparent, black);
}
.tenArt i {
  font:
    italic 900 min(22vw, calc(var(--height) * 0.8))/0.96 Bar,
    system-ui;
  color: #fff4d8;
  letter-spacing: -0.115em;
  transform: translateX(-11%);
  text-shadow: 0 12px 50px #572f1280;
  animation: ink 0.55s var(--ease);
}
.queue {
  display: grid;
  grid-template-rows: repeat(3, minmax(0, 1fr));
  height: var(--height);
  gap: clamp(8px, 1.2vh, 18px);
  min-width: 0;
}
.queue button {
  display: grid;
  grid-template-columns: 34% 1fr;
  gap: 4%;
  text-align: left;
  align-items: center;
  border-radius: 20px;
  min-height: 0;
  padding: 10px 14px 10px 10px;
  overflow: hidden;
  background: var(--panel);
  box-shadow: inset 0 0 0 1px #ffffff10;
  transition:
    background 0.22s,
    transform 0.28s var(--ease);
}
.queue .peek {
  background: #21403f;
  transform: translateX(-4px);
  box-shadow: inset 0 0 0 1px #89f0d969;
}
.queueThumb {
  position: relative;
  width: 100%;
  height: 100%;
  min-height: 0;
  border-radius: 13px;
  background: #1a293b url(/court.png) center/cover;
  overflow: hidden;
}
.queueThumb img {
  position: absolute;
  inset: 0;
  width: 100%;
  height: 100%;
  object-fit: cover;
}
.queueThumb svg {
  position: absolute;
  bottom: 7px;
  left: 8px;
  filter: drop-shadow(0 1px 3px #000);
}
.queue time {
  display: block;
  color: var(--mint);
  font-size: clamp(14px, 1vw, 20px);
  margin-bottom: 4px;
}
.queue strong {
  font-size: clamp(16px, 1.24vw, 25px);
  display: -webkit-box;
  overflow: hidden;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  line-height: 1.35;
  white-space: normal;
}
@keyframes reveal {
  from {
    opacity: 0.6;
    translate: 0 5px;
  }
}
@keyframes ink {
  from {
    opacity: 0.5;
    translate: 25px 0;
  }
}
@media (max-width: 1100px) {
  .program.paired {
    grid-template-columns: minmax(0, 1.85fr) minmax(279px, 1fr);
  }
  .copy strong {
    max-width: 81%;
  }
  .queue button {
    padding: 9px;
    grid-template-columns: 29% 1fr;
  }
  .press .segments button {
    font-size: 16px;
    padding-inline: 9px;
  }
}
</style>
