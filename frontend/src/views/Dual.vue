<script setup lang="ts">
import { computed, watch, ref } from 'vue'
import { ArrowLeftRight, ChevronLeft, ChevronRight } from '@lucide/vue'
import { useStore } from '../store'
import { club } from '../api'
import RevealScores from '../components/RevealScores.vue'
import Recent from '../components/Recent.vue'
const s = useStore()
watch(
  () => s.games.map((g) => g.id).join(','),
  () => {
    const ids = s.games.map((g) => g.id)
    s.tracked = [...new Set([...s.tracked, s.hero?.id || '', ...ids].filter((id) => ids.includes(id)))].slice(
      0,
      2,
    )
  },
  { immediate: true },
)
const games = computed(() => s.tracked.flatMap((id) => s.games.filter((g) => g.id === id)))
const target = ref(history.state?.dualSide === 1 ? 1 : 0)
watch(target, (side) => history.replaceState({ ...history.state, dualSide: side }, ''))
const sides = ['左', '右']
function choose(id: string) {
  const active = s.tracked.indexOf(id)
  if (active >= 0) {
    target.value = active
    return
  }
  s.tracked[target.value] = id
}
function cycle(side: number, direction: number) {
  target.value = side
  const list = s.games.filter((g) => g.id !== s.tracked[1 - side])
  const current = list.findIndex((g) => g.id === s.tracked[side])
  if (current >= 0) choose(list[(current + direction + list.length) % list.length].id)
}
function exchange() {
  if (s.tracked.length === 2) s.tracked = [s.tracked[1], s.tracked[0]]
}
</script>
<template>
  <div class="dualBar">
    <div class="targets" role="group" aria-label="选择要替换的比赛" v-if="games.length === 2">
      <button :aria-pressed="target === 0" @click="target = 0">换左场</button>
      <button class="exchange" title="左右互换" aria-label="左右互换" @click="exchange">
        <ArrowLeftRight :size="19" />
      </button>
      <button :aria-pressed="target === 1" @click="target = 1">换右场</button>
    </div>
    <RevealScores />
    <div class="swap" role="group" :aria-label="'选择' + sides[target] + '侧比赛'">
      <button
        v-for="t in s.games"
        :key="t.id"
        :title="
          (s.tracked.includes(t.id)
            ? '选中' + sides[s.tracked.indexOf(t.id)] + '场'
            : '换到' + sides[target] + '侧') +
          ' · ' +
          club(t.a).name +
          ' vs ' +
          club(t.b).name
        "
        :aria-pressed="s.tracked.includes(t.id)"
        :class="{ chosen: t.id === s.tracked[target] }"
        @click="choose(t.id)"
      >
        <img
          class="crest"
          v-for="n in [t.a, t.b]"
          :key="n"
          :src="'/teams/' + n + '.svg'"
          :alt="club(n).name"
        />
        <b v-if="s.tracked.includes(t.id)">{{ sides[s.tracked.indexOf(t.id)] }}</b>
      </button>
    </div>
  </div>
  <div class="watchgrid">
    <section
      class="watch"
      v-for="(g, index) in games"
      :key="g.id"
      :class="{ editing: target === index }"
      :aria-label="sides[index] + '侧比赛'"
    >
      <template v-if="s.games.length > 2">
        <button
          class="cycle previous"
          :aria-label="sides[index] + '侧上一场'"
          :title="sides[index] + '侧上一场'"
          @click="cycle(index, -1)"
        >
          <ChevronLeft :size="20" />
        </button>
        <button
          class="cycle next"
          :aria-label="sides[index] + '侧下一场'"
          :title="sides[index] + '侧下一场'"
          @click="cycle(index, 1)"
        >
          <ChevronRight :size="20" />
        </button>
      </template>
      <RouterLink class="watchtop" :to="'/game/' + g.id"
        >{{ s.status(g) }}
        <div class="duel">
          <span><img class="crest" :src="`/teams/${g.a}.svg`" alt="" />{{ club(g.a).name }}</span
          ><strong :class="{ masked: s.prefs.privacy && g.GameStatus > 1 }">{{ s.score(g) }}</strong
          ><span><img class="crest" :src="`/teams/${g.b}.svg`" alt="" />{{ club(g.b).name }}</span>
        </div></RouterLink
      >
      <div class="watchbody"><Recent v-for="n in [g.a, g.b]" :key="n" :id="n" :except="g.id" /></div>
    </section>
  </div>
</template>

<style scoped>
.dualBar,
.targets,
.targets button,
.cycle {
  display: flex;
  align-items: center;
}
.dualBar {
  gap: 14px;
  justify-content: space-between;
}
.targets {
  background: #1a2b43;
  flex-shrink: 0;
  padding: 4px;
  border-radius: 26px;
}
.targets button {
  padding: 0 15px;
  height: 36px;
  border-radius: 23px;
  font-size: 16px;
  color: #c4d7ed;
}
.targets .exchange {
  padding: 0 10px;
  color: #a8c8df;
}
.targets button:hover,
.cycle:hover {
  background: #355475;
  color: white;
}
.targets button[aria-pressed='true'] {
  color: #09203a;
  background: #abe1ff;
}
#view.page-dual .dualBar .swap {
  max-width: none;
  min-width: 0;
  gap: 7px;
}
#view.page-dual .swap button {
  position: relative;
  height: 44px;
  gap: 0;
}
.swap button b {
  position: absolute;
  bottom: -3px;
  right: -2px;
  background: #506888;
  color: white;
  font-size: 13px;
  line-height: 21px;
  width: 21px;
  border-radius: 50%;
}
#view.page-dual .swap button.chosen {
  background: #314e6b;
  box-shadow: inset 0 0 0 2px #9cdeff;
}
.swap .chosen b {
  background: #abe1ff;
  color: #102338;
}
#view .watch {
  position: relative;
  min-width: 0;
  transition: border-color 0.22s;
}
#view .watch.editing {
  border-color: #8edaff99;
}
.cycle {
  position: absolute;
  z-index: 1;
  top: 16px;
  width: 38px;
  height: 38px;
  border-radius: 50%;
  justify-content: center;
  background: #0b172caa;
  color: #d1e8ff;
}
.previous {
  left: 16px;
}
.next {
  right: 16px;
}
@media (max-width: 1100px) {
  #view .dualBar .swap img {
    width: 27px;
    height: 27px;
  }
  .targets button {
    padding: 0 11px;
  }
}
</style>
