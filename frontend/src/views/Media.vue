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
const china: Story = {
  Title: 'NBA 中国视频中心',
  Source: 'NBA 中国',
  Link: 'https://china.nba.cn/videos',
  Kind: '视频',
  Date: '',
  Image: '',
  Duration: '',
}
const s = useStore(),
  items = ref<Story[]>([]),
  busy = ref(false),
  failed = ref(false),
  filter = ref(history.state?.topPlayers ? '十佳球' : '推荐')
const list = computed(() =>
  filter.value === '推荐' ? items.value : items.value.filter((v) => v.Kind === filter.value),
)
const hero = computed(() => {
  if (filter.value === '推荐' || filter.value === '十佳球') {
    return (
      list.value.find((v) => v.Kind === '十佳球' && v.Tags?.length && v.PlayDate) ||
      list.value.find((v) => v.Kind === '十佳球') ||
      list.value[0]
    )
  }
  return list.value[0]
})
const rest = computed(() => list.value.filter((v) => v !== hero.value))
function select(k: string) {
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
    <div class="segments">
      <button
        v-for="k in ['推荐', '资讯', '集锦', '高光', '十佳球']"
        :key="k"
        :aria-pressed="filter === k"
        @click="select(k)"
      >
        {{ k }}
      </button>
    </div>
    <button class="pill" v-if="!s.prefs.privacy" @click="openStory(china)">
      <Play :size="16" /> NBA 中国
    </button>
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
      <button class="leadStory" :key="hero.Link" title="在场边打开" @click="openStory(hero)">
        <img
          v-if="hero.Image"
          :src="artwork(hero)"
          fetchpriority="high"
          alt=""
          referrerpolicy="no-referrer"
          @error="($event.target as HTMLImageElement).hidden = true"
        />
        <div class="copy">
          <div class="tag">{{ hero.Source || hero.Kind }}　 {{ stamp(hero) }}</div>
          <strong>{{ headline(hero) }}</strong>
          <b v-if="hero.Kind === '十佳球' && hero.Tags?.length && cover" class="featuredName"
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
      <TopPlayers
        v-if="hero.Kind === '十佳球' && hero.PlayDate && hero.Tags?.length"
        :story="hero"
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
</style>
