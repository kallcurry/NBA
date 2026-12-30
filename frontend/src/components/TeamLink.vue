<script setup lang="ts">
import { club } from '../api'
import { useStore } from '../store'
defineProps<{ id: number; follow?: boolean }>()
const { prefs } = useStore()
</script>
<template>
  <RouterLink class="teamlink" :to="'/team/' + id"
    ><img class="crest" :src="`/teams/${id}.svg`" alt="" />{{ club(id).name }}</RouterLink
  >
  <button
    v-if="follow"
    class="toggle"
    :data-fav="id"
    :aria-pressed="!!prefs.follows[id]"
    @click="prefs.follows[id] = !prefs.follows[id]"
  >
    {{ prefs.follows[id] ? '已关注' : '＋ 关注' }}
  </button>
</template>
