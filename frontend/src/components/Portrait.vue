<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import type { Side } from '../api'
const p = defineProps<{ team: Side; leader?: boolean }>()
const id = computed(() =>
  p.leader ? p.team.TeamLeader?.PersonID : p.team.MarqueePlayer || p.team.TeamLeader?.PersonID,
)
const attempt = ref(0)
watch(id, () => (attempt.value = 0))
const valid = computed(() => /^\d{4,9}$/.test(String(id.value)) && attempt.value < 2)
</script>
<template>
  <img
    v-if="valid"
    class="face"
    :decoding="attempt ? 'async' : 'sync'"
    :src="attempt ? `https://cdn.nba.com/headshots/nba/latest/1040x760/${id}.png` : `/players/${id}.png`"
    alt=""
    @error="attempt++"
  />
  <img v-else class="crest" :src="`/teams/${team.TeamID - 1610612700}.svg`" alt="" />
</template>
