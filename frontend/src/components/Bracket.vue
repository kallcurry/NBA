<script setup lang="ts">
import { computed, ref } from 'vue'
import { Trophy, Medal } from '@lucide/vue'
import { useStore } from '../store'
import { useSeason } from '../season'
import { club } from '../api'
import { buildBracket, rounds } from '../bracket'
import SeriesCard from './SeriesCard.vue'
const { prefs } = useStore()
const s = useSeason(),
  playIn = ref(false),
  active = ref('')
const tree = computed(() =>
  buildBracket(s.series, (west, seed) => {
    const matches = s.conferences
      .find((c) => c.west === west)!
      .teams.filter((t) => s.get(t.id)?.Rank === seed)
    return matches.length === 1 ? matches[0].id : 0
  }),
)
const confirmed = computed(() => s.series.some((item) => item.label !== '附加赛'))
function trace(west: boolean, round: number, i: number) {
  const path = []
  for (let n = round; n < 3; n++) {
    path.push(`${west}-${n}-${i}`)
    i = Math.floor(i / 2)
  }
  active.value = path.join(',')
}
</script>
<template>
  <section class="tree" aria-label="季后赛对阵图">
    <div class="row tabs">
      <div class="mode">
        <button :aria-pressed="!playIn" @click="playIn = false">晋级图</button
        ><button :aria-pressed="playIn" @click="playIn = true">附加赛</button>
      </div>
      <div class="projection">
        {{
          s.busy
            ? '正在核对赛程'
            : confirmed
              ? '系列赛战绩'
              : s.series.length
                ? '附加赛已公布 · 首轮推演'
                : '按当前排名推演 · 非正式对阵'
        }}
      </div>
    </div>
    <div
      v-if="!playIn"
      class="court"
      :class="{ tracing: !!active }"
      @mouseleave="active = ''"
      @focusout="active = ''"
    >
      <section
        v-for="side in tree.sides"
        :key="side.title"
        class="conference"
        :class="side.west ? 'west' : 'east'"
      >
        <h2>{{ side.title }}</h2>
        <div v-for="(level, k) in side.levels" :key="k" class="round" :class="'round' + k">
          <h3>{{ rounds[k] }}</h3>
          <div
            v-for="(pair, i) in level"
            :key="i"
            class="slot"
            :class="{ lit: active.includes(`${side.west}-${k}-${i}`) }"
            @mouseenter="trace(side.west, k, i)"
            @focusin="trace(side.west, k, i)"
          >
            <SeriesCard :pair="pair" /><i class="wire" aria-hidden="true" />
          </div>
        </div>
      </section>
      <section class="finals">
        <div class="cup">
          <Trophy :stroke-width="1.35" />
          <h2>{{ tree.champ.id && !prefs.privacy ? club(tree.champ.id).name + '夺冠' : '总决赛' }}</h2>
        </div>
        <SeriesCard :pair="tree.final" />
        <div class="bestOf">七场四胜</div>
      </section>
    </div>
    <div v-else class="qualifiers">
      <section v-for="side in tree.sides" :key="side.title" :class="side.west ? 'west' : 'east'">
        <h2>{{ side.title }}</h2>
        <div class="qualifierTree">
          <div>
            <h3>7、8 名争夺</h3>
            <SeriesCard :pair="side.qualifiers[0]" />
          </div>
          <div class="seedTag"><Medal />胜者获第 7 种子</div>
          <div>
            <h3>9、10 名淘汰赛</h3>
            <SeriesCard :pair="side.qualifiers[1]" />
          </div>
          <div>
            <h3>第 8 种子争夺</h3>
            <SeriesCard :pair="side.qualifiers[2]" />
          </div>
        </div>
      </section>
    </div>
  </section>
</template>
<style scoped>
.tree {
  --gap: clamp(14px, 1.65vw, 52px);
  --heading: 48px;
  --ink: #f9cb77;
  margin: 16px 0 0;
}
.tabs {
  margin-bottom: 12px;
}
.mode {
  display: flex;
  gap: 20px;
}
.mode button {
  padding: 0 6px;
  border-radius: 0;
  color: #a6b9d0;
  font-weight: 650;
  border-bottom: 3px solid transparent;
}
.mode button[aria-pressed='true'] {
  color: #f0f9ff;
  border-color: #96d5ff;
}
.projection {
  margin: 0;
  color: #b6c9de;
  font-size: 15px;
}
.court {
  display: grid;
  grid-template-columns: minmax(0, 3fr) minmax(0, 1.02fr) minmax(0, 3fr);
  gap: var(--gap);
  position: relative;
  min-height: clamp(437px, calc(100vh - 245px), 1080px);
  background: radial-gradient(ellipse at 50% 42%, #ffd37e0d, transparent 41%);
  animation: rise 0.35s ease both;
}
.west {
  --ink: #7fd9ff;
}
.east {
  --ink: #eca47d;
}
.conference {
  display: flex;
  gap: var(--gap);
  position: relative;
  padding-top: 36px;
}
.conference.east {
  flex-direction: row-reverse;
  grid-column: 3;
}
.conference h2 {
  position: absolute;
  top: 4px;
  left: 0;
  right: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 12px;
  color: var(--ink);
}
.conference h2:before,
.conference h2:after {
  content: '';
  height: 1px;
  flex: 1;
  background: linear-gradient(90deg, transparent, color-mix(in srgb, var(--ink) 42%, transparent));
}
.conference h2:after {
  transform: rotate(180deg);
}
.round {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
}
.tree h3 {
  display: grid;
  place-items: center;
  font-size: clamp(15px, 1.18vw, 24px);
  height: var(--heading);
  margin: 0;
  font-weight: 550;
  color: #bed0e1;
}
.slot {
  flex: 1;
  min-height: 0;
  display: flex;
  align-items: center;
  position: relative;
  min-width: 0;
}
.wire {
  position: absolute;
  width: calc(var(--gap) / 2);
  height: 50%;
  left: 100%;
  color: color-mix(in srgb, var(--ink) 56%, transparent);
  border: 0 solid currentColor;
  transition: color 0.25s;
  pointer-events: none;
}
.slot:nth-of-type(odd) .wire {
  top: 50%;
  border-width: 2px 2px 0 0;
  border-top-right-radius: 8px;
}
.slot:nth-of-type(even) .wire {
  bottom: 50%;
  border-width: 0 2px 2px 0;
  border-bottom-right-radius: 8px;
}
.slot:nth-of-type(odd) .wire:after {
  content: '';
  position: absolute;
  left: 100%;
  bottom: -1px;
  width: calc(var(--gap) / 2 + 2px);
  height: 2px;
  background: currentColor;
}
.round2 .slot .wire {
  width: var(--gap);
  height: 2px;
  background: currentColor;
  border: none;
  border-radius: 0;
}
.round2 .slot .wire:after {
  display: none;
}
.east .wire {
  left: auto;
  right: 100%;
  transform: scaleX(-1);
}
.lit .wire {
  color: var(--ink);
  filter: drop-shadow(0 0 5px currentColor);
}
.lit :deep(.seriesCard) {
  border-color: var(--ink);
}
.finals {
  grid-column: 2;
  grid-row: 1;
  align-self: stretch;
  position: relative;
  display: flex;
  align-items: center;
  padding-top: calc(var(--heading) + 36px);
}
.finals :deep(.seriesCard) {
  background: linear-gradient(135deg, #40362e, #24202a);
  border-color: #e6ba6d9c;
  box-shadow: 0 6px 36px #faba4920;
}
.cup,
.bestOf {
  position: absolute;
  text-align: center;
  width: 100%;
  color: var(--ink);
}
.cup {
  bottom: calc(50% + clamp(38px, 5.4vh, 72px) - 22px);
}
.cup svg {
  width: clamp(46px, 5vw, 102px);
  height: auto;
  filter: drop-shadow(0 0 16px #ffc04355);
  margin-bottom: 5px;
}
.bestOf {
  top: calc(50% + clamp(38px, 5.4vh, 72px) + 56px);
  color: #d4b68c;
  font-size: 16px;
}
.qualifiers {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 24px;
  animation: rise 0.3s ease;
}
.qualifiers section {
  padding: clamp(14px, 2vw, 44px);
  border-radius: 24px;
  background: #16243a99;
}
.qualifiers h2,
.seedTag {
  color: var(--ink);
}
.qualifierTree {
  display: grid;
  grid-template-columns: 1fr 1fr;
  align-items: center;
  gap: 32px 15%;
  padding-top: 12px;
}
.qualifierTree > div {
  position: relative;
}
.seedTag {
  display: flex;
  gap: 8px;
  align-items: center;
  justify-content: center;
  padding-top: var(--heading);
}
.qualifierTree > div:nth-child(odd):after {
  content: '';
  position: absolute;
  top: calc(50% + 24px);
  height: 2px;
  left: 100%;
  background: var(--ink);
  width: 34%;
}
.qualifierTree > div:first-child:before {
  content: '负者';
  color: var(--ink);
  position: absolute;
  top: calc(50% + 24px);
  height: calc(100% + 32px);
  width: 17%;
  right: -17%;
  border-right: 2px solid var(--ink);
  font-size: 14px;
  text-align: center;
  writing-mode: vertical-rl;
  padding-right: 5px;
}
@media (max-width: 1160px) {
  .tree {
    --gap: 10px;
  }
  .court {
    grid-template-columns: minmax(0, 3.1fr) minmax(0, 1fr) minmax(0, 3.1fr);
  }
  .projection {
    font-size: 14px;
  }
}
</style>
