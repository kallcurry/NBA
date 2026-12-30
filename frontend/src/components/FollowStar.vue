<script setup lang="ts">
import { Star } from '@lucide/vue'
import { useStore } from '../store'
import { club } from '../api'
defineProps<{ id: number }>()
const { prefs } = useStore()
</script>
<template>
  <button
    class="star"
    :data-fav="id"
    :aria-pressed="!!prefs.follows[id]"
    :title="(prefs.follows[id] ? '取消关注' : '关注') + club(id).name"
    @click="prefs.follows[id] = !prefs.follows[id]"
  >
    <Star :size="20" :fill="prefs.follows[id] ? 'currentColor' : 'none'" />
  </button>
</template>
