<script setup lang="ts">
import { LockKeyhole, Check } from '@lucide/vue'
import { club } from '../api'
import { useStore } from '../store'
import type { Matchup } from '../bracket'
defineProps<{ pair: Matchup }>()
const s = useStore()
</script>
<template>
  <div class="seriesCard">
    <template v-for="(t, i) in pair" :key="i">
      <RouterLink
        v-if="t.id"
        class="seed"
        :class="{ won: t.winner && !s.prefs.privacy }"
        :to="'/team/' + t.id"
        :title="club(t.id).name"
        :aria-label="club(t.id).name + (t.seed ? ' · ' + t.seed + ' 号种子' : '')"
      >
        <em v-if="t.seed">{{ t.seed }}</em><img :src="`/teams/${t.id}.svg`" alt="" /><span>{{
          club(t.id).name
        }}</span
        ><b v-if="t.score != null && !s.prefs.privacy">{{ t.score }}</b
        ><Check v-if="t.winner && !s.prefs.privacy" :size="14"
      /></RouterLink>
      <div v-else class="seed vacancy">
        <em v-if="t.seed">{{ t.seed }}</em
        ><LockKeyhole v-else :size="14" />{{ t.label || '待定' }}
      </div>
    </template>
  </div>
</template>
<style scoped>
.seriesCard {
  isolation: isolate;
  background: linear-gradient(120deg, #1c314af5, #121f32f5);
  border: 1px solid color-mix(in srgb, var(--ink) 24%, transparent);
  border-radius: 16px;
  box-shadow: 0 8px 25px #0002;
  overflow: hidden;
  transition:
    box-shadow 0.25s,
    transform 0.25s;
  min-width: 0;
  width: 100%;
}
.seriesCard:has(a):is(:hover, :focus-within) {
  transform: translateY(-2px);
  box-shadow:
    0 0 0 1px var(--ink),
    0 0 23px color-mix(in srgb, var(--ink) 17%, transparent);
}
.seed {
  display: flex;
  justify-content: start;
  gap: clamp(4px, 0.48vw, 14px);
  padding: 0 clamp(7px, 0.7vw, 20px);
  height: clamp(38px, 5.4vh, 72px);
  min-height: 0;
  align-items: center;
  font-size: clamp(15px, 1.08vw, 24px);
  white-space: nowrap;
  border-radius: 0;
}
.seed + .seed {
  border-top: 1px solid #bce1ff14;
}
.seed:hover:not(.vacancy) {
  background: #82cdff16;
}
.seed img {
  width: clamp(24px, 2.25vw, 48px);
  height: 82%;
  object-fit: contain;
}
.seed em {
  color: var(--ink);
  font: 700 1.12em Bar;
  min-width: 0.65em;
}
.seed b {
  margin-left: auto;
  font: 700 1.25em Bar;
}
.won {
  color: var(--ink);
  background: #ffffff05;
}
.vacancy {
  color: #92a6bd;
  font-weight: 500;
  font-size: clamp(14px, 1vw, 22px);
}
@media (max-width: 1340px) {
  .seed {
    gap: 4px;
    padding: 0 6px;
  }
  .seed svg:not(:only-child) {
    display: none;
  }
  .seed img {
    width: 24px;
  }
  .seed span {
    font-size: 14px;
  }
}
@media (max-width: 1160px) {
  .seed img {
    width: 22px;
  }
  .seed {
    font-size: 14px;
    gap: 3px;
  }
  .seed span {
    font-size: 13px;
  }
  .seed:has(b) em {
    display: none;
  }
}
</style>
