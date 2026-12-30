<script setup lang="ts">
import type { Game } from '../api'
import { useStore } from '../store'
defineProps<{ g: Game }>()
const s = useStore()
</script>
<template>
  <button
    v-if="g.GameStatus === 1 && g.start > Date.now()"
    class="book pill"
    :data-book="g.id"
    @click.stop="s.book(g)"
  >
    {{ s.prefs.alarms[g.id] ? '已预约' : '预约' }}
  </button>
</template>
