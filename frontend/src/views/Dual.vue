<script setup lang="ts">
import { computed, watch } from 'vue'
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
function swap(id: string) {
  const k = s.tracked.indexOf(id),
    other = s.games.find((t) => !s.tracked.includes(t.id))
  if (k < 0) s.tracked[1] = id
  else if (other) s.tracked[k] = other.id
}
</script>
<template>
  <div class="swap">
    <RevealScores />
    <button
      v-for="t in s.games"
      :key="t.id"
      :title="club(t.a).name + ' vs ' + club(t.b).name"
      :aria-pressed="s.tracked.includes(t.id)"
      @click="swap(t.id)"
    >
      <img class="crest" v-for="n in [t.a, t.b]" :key="n" :src="`/teams/${n}.svg`" :alt="club(n).name" />
    </button>
  </div>
  <div class="watchgrid">
    <section class="watch" v-for="g in games" :key="g.id">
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
