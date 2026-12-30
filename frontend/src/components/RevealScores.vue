<script setup lang="ts">
import { Eye } from '@lucide/vue'
import { useStore } from '../store'
const s = useStore()
</script>
<template>
  <button
    v-if="s.prefs.privacy"
    class="revealScores"
    title="关闭防剧透，显示所有比赛的比分"
    @click="s.prefs.privacy = false"
  >
    <Eye :size="18" />显示比分
  </button>
</template>
<style scoped>
.revealScores {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  color: #ffda9c;
  background: #53382099;
  border: 1px solid #ffce812e;
  padding: 9px 13px;
  white-space: nowrap;
}
.revealScores:hover {
  background: #634931;
}
</style>
