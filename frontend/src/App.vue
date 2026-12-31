<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted, watch, watchEffect } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useStore } from './store'
import { ChevronLeft } from '@lucide/vue'
import Reader from './components/Reader.vue'
import Intro from './components/Intro.vue'
import Arena from './components/Arena.vue'
import { motion } from 'motion-v'
const s = useStore(),
  route = useRoute(),
  router = useRouter(),
  native = window.runtime
const main = ref<HTMLElement>(),
  zoom = ref(false),
  canUp = ref(false),
  canDown = ref(false)
const tabs = [
  ['home', '首页', 'M3 10 12 3l9 7v10H15v-7H9v7H3Z'],
  ['teams', '球队', 'M4 5l8-2 8 2v7q0 5-8 9-8-4-8-9zM9 11l2 2 4-4'],
  ['leaders', '数据榜', 'M8 21h8m-4-6v6M7 4h10v6a5 5 0 0 1-10 0zM7 6H3q0 6 4 6m10-6h4q0 6-4 6'],
  ['media', '资讯', 'M3 4h18v16H3z M7 8h4v4H7z M14 8h4 M14 12h4 M7 16h11'],
  ['me', '我的', 'M8 8a4 4 0 1 0 8 0 4 4 0 1 0-8 0M4 21a8 7 0 0 1 16 0'],
]
const titles: Record<string, string> = {
  game: '比赛详情',
  dual: '双场追踪',
  team: '球队档案',
  player: '本场球员数据',
}
const page = computed(() => route.path.split('/')[1]),
  current = computed(
    () =>
      (
        ({ playoffs: 'teams', team: 'teams', game: 'home', dual: 'home', player: 'leaders' }) as Record<
          string,
          string
        >
      )[page.value] || page.value,
  )
function back() {
  if (history.state?.back) router.back()
  else
    router.replace('/' + (titles[page.value] ? current.value : page.value === 'playoffs' ? 'teams' : 'home'))
}
function scroll() {
  const el = main.value
  if (el) {
    canUp.value = el.scrollTop > 1
    canDown.value = el.scrollHeight - el.scrollTop - el.clientHeight > 2
  }
}
function checkSize() {
  scroll()
  native?.WindowIsMaximised().then((z) => (zoom.value = z))
}
const opening = ref(s.anim && !!window.go?.main?.App)
let stop: (() => void) | undefined
onUnmounted(() => stop?.())
watchEffect(() => document.body.classList.toggle('calm', !s.anim))
watch(
  () => route.path,
  () => {
    const date = String(route.query.date || '')
    s.activeDay =
      page.value === 'game' && /^\d{4}-\d{2}-\d{2}$/.test(date) && Number.isFinite(Date.parse(date))
        ? date
        : ''
    s.active = page.value === 'game' ? String(route.params.id) : ''
    if (['game', 'dual', 'team'].includes(page.value)) s.loadWeek()
    main.value?.scrollTo(0, 0)
    requestAnimationFrame(scroll)
  },
  { immediate: true },
)
onMounted(() => {
  requestAnimationFrame(() => native?.WindowSetTitle('Courtside · 场边'))
  stop = s.start()
  setInterval(s.remind, 10000)
  checkSize()
  window.addEventListener('resize', checkSize)
  window.addEventListener('focus', s.sync)
  window.addEventListener('online', s.sync)
  new ResizeObserver(scroll).observe(document.getElementById('content')!)
  window.addEventListener('keydown', (e) => {
    if (
      (e.target as HTMLElement)?.matches('input,select') ||
      document.querySelector('dialog[open]') ||
      e.ctrlKey ||
      e.metaKey ||
      e.altKey
    )
      return
    if (/^[1-5]$/.test(e.key)) router.push('/' + ['home', 'teams', 'leaders', 'me', 'media'][+e.key - 1])
    if (e.key === 'Escape' && page.value !== 'home') back()
    if (e.key.toLowerCase() === 'd' && s.games.length >= 2) router.push('/dual')
  })
})
</script>
<template>
  <div
    class="shell"
    :class="{ desktop: !!native, zoom, scrolled: canUp, opening }"
    ref="main"
    @scroll="scroll"
  >
    <Arena /><Reader />
    <Intro v-if="opening" :ready="!!s.board" @finish="opening = false" />
    <button
      v-if="page !== 'home'"
      class="gameBack"
      data-back
      aria-label="返回"
      title="返回 (Esc)"
      @click="back"
    >
      <ChevronLeft :size="23" /><span>{{ titles[page] || '返回' }}</span>
    </button>
    <div
      v-if="native"
      id="drag"
      :class="{ hasBack: page !== 'home' }"
      @dblclick="native.WindowToggleMaximise()"
    ></div>
    <div v-if="native" id="controls" role="group" aria-label="窗口操作">
      <button title="最小化" aria-label="最小化" @click="native.WindowMinimise()">
        <svg viewBox="0 0 18 18"><path d="M3 9h12" /></svg>
      </button>
      <button
        :title="zoom ? '还原' : '最大化'"
        :aria-label="zoom ? '还原' : '最大化'"
        @click="native.WindowToggleMaximise()"
      >
        <svg viewBox="0 0 18 18">
          <path v-if="zoom" d="M6 5V3h9v9h-2M3 6h9v9H3Z" />
          <rect v-else x="3" y="3" width="12" height="12" rx="2" />
        </svg>
      </button>
      <button title="关闭" aria-label="关闭" @click="native.Quit()">
        <svg viewBox="0 0 18 18"><path d="M4 4l10 10M14 4L4 14" /></svg>
      </button>
    </div>
    <div id="content">
      <motion.div
        :initial="s.anim ? { opacity: 0.25, y: 10 } : false"
        :animate="{ opacity: 1, y: 0 }"
        :transition="{ duration: s.anim ? 0.28 : 0 }"
        :id="page === 'home' ? 'home' : 'view'"
        :key="route.path"
        :class="['screen', 'page-' + page]"
      >
        <div :class="{ pad: page !== 'home' }">
          <button v-if="page !== 'home' && s.board?.stale" class="warn" @click="s.sync">
            连接中断 · 重新同步
          </button>
          <RouterView /></div
      ></motion.div>
    </div>
    <div v-if="canUp || canDown" class="paging">
      <button
        v-for="dir in [-1, 1]"
        :key="dir"
        :disabled="dir < 0 ? !canUp : !canDown"
        :aria-label="dir < 0 ? '向上翻页' : '向下翻页'"
        @click="
          main?.scrollBy({ top: dir * main.clientHeight * 0.8, behavior: s.anim ? 'smooth' : 'instant' })
        "
      >
        {{ dir < 0 ? '‹' : '›' }}
      </button>
    </div>
    <div v-if="s.alert" id="alert" role="status">{{ s.alert }}</div>
    <div class="dock" role="navigation" aria-label="底部导航">
      <RouterLink
        v-for="[key, label, path] in tabs"
        :key="key"
        :to="'/' + key"
        :aria-current="current === key ? 'page' : undefined"
        ><svg viewBox="0 0 24 24"><path :d="path" /></svg>{{ label }}</RouterLink
      >
    </div>
  </div>
</template>
