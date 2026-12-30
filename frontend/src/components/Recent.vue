<script setup lang="ts">
import { computed } from 'vue'
import TeamLink from './TeamLink.vue'
import { useStore } from '../store'
import { club, dateText } from '../api'
const p = defineProps<{ id: number; except?: string }>(),
  s = useStore()
const games = computed(() =>
  s.all.filter((g) => g.id !== p.except && (g.a === p.id || g.b === p.id) && s.week.includes(g.date)),
)
</script>
<template>
  <div class="box">
    <div class="statrow"><TeamLink :id="id" follow /></div>
    <template v-for="g in games" :key="g.id"
      ><h3>{{ dateText(g.date) }}</h3>
      <RouterLink class="fixture" :to="'/game/' + g.id"
        ><span class="pair"
          ><span class="club" v-for="n in [g.a, g.b]" :key="n"
            ><img :src="`/teams/${n}.svg`" alt="" />{{ club(n).name }}</span
          ></span
        ><span class="clock"
          >{{ g.live ? s.status(g) : '' }}<b>{{ s.score(g) }}</b></span
        ></RouterLink
      ></template
    >
    <p v-if="!games.length">{{ s.weekBusy ? '查询中…' : '所选日期前后三天暂无其他比赛' }}</p>
  </div>
</template>
