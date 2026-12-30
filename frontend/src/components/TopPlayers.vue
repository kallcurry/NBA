<script setup lang="ts">
import { ref, watch, onUnmounted } from 'vue'
import { club } from '../api'
import { coverPlayer, loadPlayers, type Appearance } from '../topPlayers'
import type { Story } from '../media'
import PlayerPhoto from './PlayerPhoto.vue'
const props = defineProps<{ story: Story; full: boolean }>()
const emit = defineEmits<{ more: []; cover: [player: Appearance | undefined] }>()
const rows = ref<Appearance[]>([]),
  busy = ref(false),
  failed = ref(false)
watch(rows, (v) => emit('cover', coverPlayer(v, props.story.Image || '')))
let version = 0
async function refresh() {
  const request = ++version
  busy.value = true
  const active = () => version === request
  const ok = await loadPlayers(props.story, active, (v) => (rows.value = v)).catch(() => false)
  if (active()) {
    busy.value = false
    failed.value = !ok
  }
}
watch(
  () => props.story.Link,
  () => {
    rows.value = []
    refresh()
  },
  { immediate: true },
)
onUnmounted(() => version++)
</script>
<template>
  <section class="cast">
    <div class="row">
      <h2>本期相关球员</h2>
      <button v-if="!full" @click="$emit('more')">查看全部 ›</button>
      <button v-else-if="failed && !busy" @click="refresh">重新同步</button>
    </div>
    <div class="castList" :class="{ preview: !full }">
      <RouterLink
        v-for="p in rows"
        :key="p.id"
        :style="{ '--team': '#' + club(p.team).color }"
        :to="{ path: '/game/' + p.game, query: { date: p.date, player: p.id } }"
        :title="p.name + ' · 查看本场数据'"
      >
        <PlayerPhoto :id="p.id" :name="p.name" />
        <div class="bioLine">
          <strong>{{ p.name }}</strong>
          <div>
            <img :src="'/teams/' + p.team + '.svg'" alt="" />{{ club(p.team).name
            }}<span>对 {{ club(p.opponent).name }}</span>
          </div>
        </div>
        <div class="numbers">
          {{ p.points ?? '—' }} 分 <span>{{ p.rebounds ?? '—' }} 板 · {{ p.assists ?? '—' }} 助</span>
        </div>
      </RouterLink>
    </div>
    <div v-if="!rows.length" class="wait">
      {{ busy ? '正在核对本期出场名单…' : '本期暂无可核实的球员资料' }}
    </div>
  </section>
</template>
<style scoped>
.cast {
  margin-bottom: var(--space);
}
.cast h2 {
  margin: 0 !important;
}
.row {
  margin-bottom: 14px;
}
.row button {
  color: #a7dfff;
  font-weight: 600;
}
.castList {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 12px;
}
.castList a {
  display: flex;
  align-items: center;
  gap: 12px;
  border-radius: 20px;
  padding: 14px 16px;
  background: linear-gradient(110deg, color-mix(in srgb, var(--team) 32%, #132337), #141f32 68%);
  border: 1px solid #ffffff13;
  transition:
    transform 0.2s,
    border-color 0.2s;
  text-align: left;
}
.castList a:hover {
  transform: translateY(-3px);
  border-color: #88cdff;
}
.bioLine {
  min-width: 0;
  flex: 1;
}
.bioLine strong {
  display: block;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  font-size: clamp(16px, 1.22vw, 24px);
}
.bioLine div {
  display: flex;
  align-items: center;
  gap: 6px;
  margin-top: 6px;
  white-space: nowrap;
  font-size: 15px;
}
.bioLine img {
  width: 24px;
  height: 24px;
}
.numbers {
  font-weight: 700;
  text-align: right;
  white-space: nowrap;
  color: #bceaff;
}
.numbers span,
.bioLine span {
  color: #c4d1e4;
  font-weight: 400;
  font-size: 15px;
}
.numbers span {
  display: block;
  margin-top: 6px;
}
.castList :deep(.avatar) {
  width: clamp(48px, 4vw, 84px);
}
.wait {
  padding: 20px;
  background: #172438;
  border-radius: 20px;
  color: #cbdbec;
}
@media (min-width: 1181px) {
  .preview a:nth-child(n + 4) {
    display: none;
  }
}
@media (max-width: 1180px) {
  .castList {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
  .preview a:nth-child(n + 3) {
    display: none;
  }
}
</style>
