<script setup lang="ts">
import { computed } from 'vue'
import type { Game } from '../api'
import type { Recap, Team } from '../recap'
import TeamLink from './TeamLink.vue'
const props = defineProps<{ game: Game; detail?: Recap; busy: boolean }>()
defineEmits<{ retry: [] }>()
const fields = [
  ['得分', 'Score'],
  ['投篮', 'FieldGoalsMade', 'FieldGoalsAttempted'],
  ['三分', 'ThreePointersMade', 'ThreePointersAttempted'],
  ['罚球', 'FreeThrowsMade', 'FreeThrowsAttempted'],
  ['篮板', 'ReboundsTotal'],
  ['前场篮板', 'ReboundsOffensive'],
  ['助攻', 'Assists'],
  ['抢断', 'Steals'],
  ['盖帽', 'Blocks'],
  ['失误', 'Turnovers'],
  ['犯规', 'FoulsPersonal'],
]
function read(side: Team | undefined, points: number, key: string, total?: string) {
  const stat = side?.Statistics
  const value = key === 'Score' ? points : stat?.[key]
  if (value == null || value < 0) return { text: '—', amount: 0 }
  if (!total) return { text: String(value), amount: value }
  const shots = stat?.[total]
  if (shots == null) return { text: '—', amount: 0 }
  const rate = shots ? value / shots : 0
  return { text: `${value}/${shots}` + (shots ? ` · ${(rate * 100).toFixed(1)}%` : ''), amount: rate }
}
const rows = computed(() =>
  fields.map(([label, key, total]) => {
    const left = read(props.detail?.Away, props.game.AwayTeam.Score, key, total)
    const right = read(props.detail?.Home, props.game.HomeTeam.Score, key, total)
    const max = Math.max(left.amount, right.amount) || 1
    return { label, left, right, max }
  }),
)
const complete = computed(() => props.detail?.Away.Statistics && props.detail?.Home.Statistics)
</script>
<template>
  <section class="box compare" aria-labelledby="comparison-title">
    <div class="row">
      <TeamLink :id="game.a" />
      <h2 id="comparison-title">球队对比</h2>
      <TeamLink :id="game.b" />
    </div>
    <div v-for="r in complete ? rows : rows.slice(0, 1)" :key="r.label" class="boxRow">
      <b>{{ r.left.text }}</b>
      <div><i :style="{ width: (100 * r.left.amount) / r.max + '%' }" /></div>
      <span>{{ r.label }}</span>
      <div><i :style="{ width: (100 * r.right.amount) / r.max + '%' }" /></div>
      <b>{{ r.right.text }}</b>
    </div>
    <div v-if="!complete" class="unavailable">
      {{ busy ? '正在同步技术统计…' : '技术统计暂时不可用'
      }}<button v-if="!busy" class="pill" @click="$emit('retry')">重试</button>
    </div>
  </section>
</template>
<style scoped>
#view .box.compare {
  margin-bottom: var(--space);
}
.row {
  margin-bottom: 10px;
}
.row h2 {
  margin: 0 !important;
}
.row :deep(a) {
  flex: 1;
  justify-content: start;
}
.row :deep(a:last-child) {
  justify-content: flex-start;
  flex-direction: row-reverse;
}
.boxRow {
  display: grid;
  align-items: center;
  grid-template-columns: clamp(148px, 14vw, 242px) 1fr clamp(92px, 9vw, 152px) 1fr clamp(148px, 14vw, 242px);
  min-height: clamp(44px, 5.3vh, 74px);
  border-top: 1px solid #ffffff10;
  font-size: clamp(16px, 1.15vw, 24px);
}
.boxRow b {
  color: #8bdfff;
  white-space: nowrap;
}
.boxRow b:last-child {
  text-align: right;
  color: #ffc780;
}
.boxRow div {
  height: 7px;
  background: #7897b824;
  border-radius: 8px;
}
.boxRow i {
  display: block;
  height: 100%;
  border-radius: 8px;
  background: linear-gradient(90deg, #66c4ff8c, #8dddff);
  margin-left: auto;
  transition: width 0.38s;
}
.boxRow span + div i {
  margin: 0;
  background: linear-gradient(90deg, #ffc679, #ef994d88);
}
.boxRow span {
  text-align: center;
}
.unavailable {
  display: flex;
  gap: 12px;
  align-items: center;
  justify-content: center;
  color: #bbd1eb;
}
</style>
