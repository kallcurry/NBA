<script setup lang="ts">
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import { metrics } from '../api'
import { useStore } from '../store'
import DatePicker from '../components/DatePicker.vue'
import TeamLink from '../components/TeamLink.vue'
import Portrait from '../components/Portrait.vue'
const id = Number(useRoute().params.id),
  s = useStore()
const rows = computed(() =>
  s.games
    .filter((g) => g.GameStatus > 1)
    .flatMap((g) => [g.AwayTeam, g.HomeTeam])
    .flatMap((t) =>
      t.TeamLeader?.PersonID && t.TeamLeader.Name ? [{ t, p: t.TeamLeader, n: t.TeamID - 1610612700 }] : [],
    )
    .sort((a, b) => Number(b.p[s.metric]) - Number(a.p[s.metric])),
)
const row = computed(() => rows.value.find((v) => v.p.PersonID === id))
</script>
<template>
  <template v-if="row"
    ><div class="profile">
      <Portrait :team="row.t" leader />
      <h1>{{ row.p.Name }}</h1>
      <TeamLink :id="row.n" /><button
        class="pill"
        @click="s.prefs.stars[id] ? delete s.prefs.stars[id] : (s.prefs.stars[id] = row.p.Name)"
      >
        {{ s.prefs.stars[id] ? '已收藏' : '收藏' }}
      </button>
    </div>
    <div class="box">
      <div class="statrow" v-for="(label, key) in metrics" :key="key">
        {{ label }}<b>{{ row.p[key] || '—' }}</b>
      </div>
    </div></template
  >
  <template v-else
    ><div class="row">
      <h1>各队本场代表球员</h1>
      <DatePicker />
    </div>
    <div class="chips">
      <button
        v-for="(label, key) in metrics"
        :key="key"
        :class="{ on: s.metric === key }"
        @click="s.metric = key"
      >
        {{ label }}
      </button>
    </div>
    <div class="box">
      <RouterLink
        class="statrow"
        v-for="({ t, p, n }, i) in rows"
        :key="p.PersonID"
        :to="'/player/' + p.PersonID"
        ><span
          >{{ i + 1 }}<Portrait :team="t" leader />{{ p.Name
          }}<img class="crest" :src="`/teams/${n}.svg`" alt="" /></span
        ><b>{{ p[s.metric] || '—' }}</b></RouterLink
      ><template v-if="!rows.length">本日暂无球员数据</template>
    </div></template
  >
</template>
