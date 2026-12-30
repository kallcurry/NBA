<script setup lang="ts">
import { useSeason } from '../season'
import { club } from '../api'
import TeamLink from './TeamLink.vue'
const s = useSeason()
function team(west: boolean, rank: number) {
  const entries =
    s.conferences.find((c) => c.west === west)?.teams.filter((t) => s.get(t.id)?.Rank === rank) || []
  return entries.length === 1 ? entries[0].id : 0
}
const groups = [
  {
    title: '附加赛',
    pairs: [
      [7, 8],
      [9, 10],
    ],
  },
  {
    title: '首轮',
    pairs: [
      [1, -8],
      [4, 5],
      [3, 6],
      [2, -7],
    ],
  },
]
</script>
<template>
  <template v-if="s.series.length"
    ><h2>季后赛 · 系列赛战绩</h2>
    <div class="twocol">
      <div v-for="item in s.series" :key="item.key" class="box">
        <h3>{{ item.label }}</h3>
        <div class="row">
          <TeamLink :id="item.a" /><strong>{{ item.x }} – {{ item.y }}</strong
          ><TeamLink :id="item.b" />
        </div>
      </div></div
  ></template>
  <template v-else
    ><div class="projection">{{ s.busy ? '正在核对赛程' : '按当前排名推演 · 非正式对阵' }}</div>
    <div class="twocol">
      <div v-for="c in s.conferences" class="box bracket" :key="c.name">
        <h2>{{ c.name }}</h2>
        <template v-for="group in groups" :key="group.title"
          ><h3>{{ group.title }}</h3>
          <div class="matchup" v-for="pair in group.pairs" :key="pair[0]">
            <template v-for="(n, i) in pair" :key="n"
              ><em v-if="i">VS</em
              ><RouterLink v-if="team(c.west, n)" :to="'/team/' + team(c.west, n)"
                >{{ n }} <img class="crest" :src="`/teams/${team(c.west, n)}.svg`" alt="" />{{
                  club(team(c.west, n)).name
                }}</RouterLink
              ><span v-else>{{ n < 0 ? `附加赛第 ${-n} 种子` : '待定' }}</span></template
            >
          </div></template
        >
      </div>
    </div>
    <details class="rules">
      <summary>附加赛如何决定第 7、8 种子？</summary>
      第 7、8 名的胜者获得第 7 种子。负者与第 9、10 名的胜者争夺第 8 种子。
    </details></template
  >
</template>
