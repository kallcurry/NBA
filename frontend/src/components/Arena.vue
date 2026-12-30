<script setup lang="ts">
import { useStore } from '../store'
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { club } from '../api'
import { useRoute } from 'vue-router'
const s = useStore(),
  route = useRoute(),
  visible = ref(!document.hidden)
const tint = computed(() => {
  const game = route.path.startsWith('/game/')
    ? s.byID(String(route.params.id))
    : route.path === '/home'
      ? s.hero
      : undefined
  return {
    '--left': '#' + (club(game?.a || Number(route.params.id))?.color || '1968ba'),
    '--right': '#' + (club(game?.b || 0)?.color || '7551c9'),
  }
})
function update() {
  visible.value = !document.hidden
}
onMounted(() => document.addEventListener('visibilitychange', update))
onUnmounted(() => document.removeEventListener('visibilitychange', update))
</script>
<template>
  <div class="arena" :style="tint" aria-hidden="true" :class="{ paused: !visible }">
    <div class="glow"></div>
    <div class="glow right"></div>
    <svg viewBox="0 0 1400 820" preserveAspectRatio="xMidYMid slice" fill="none">
      <g stroke="currentColor" stroke-width="1.5" transform="rotate(-19 700 410)">
        <circle cx="160" cy="180" r="490" />
        <circle cx="160" cy="180" r="438" />
        <path d="M-300 175 H1850 M1050 -300 V1250 M1560 580 A325 325 0 1 1 1560 -70" />
        <circle cx="1050" cy="175" r="130" />
      </g>
    </svg>
    <i
      v-for="n in 30"
      :key="n"
      :style="{
        left: ((n * 73) % 100) + '%',
        top: ((n * n * 41) % 100) + '%',
        animationDelay: -n * 0.82 + 's',
        animationDuration: 7 + (n % 8) + 's',
      }"
    ></i>
  </div>
</template>
