<script setup lang="ts">
import { computed, ref } from 'vue'
const p = defineProps<{ id: number; name: string }>()
const attempt = ref(0)
const source = computed(() => (attempt.value === 0 ? `/players/${p.id}.png` : `/headshots/${p.id}.png`))
</script>
<template>
  <div class="avatar">
    <img
      v-if="id > 0 && attempt < 2"
      :src="source"
      loading="lazy"
      referrerpolicy="no-referrer"
      alt=""
      @error="attempt++"
    /><span v-else>{{
      name
        .split(' ')
        .slice(0, 2)
        .map((v) => v[0])
        .join('')
    }}</span>
  </div>
</template>
<style scoped>
.avatar {
  width: 46px;
  aspect-ratio: 1;
  display: grid;
  place-items: center;
  background: linear-gradient(145deg, #405779, #1a293c);
  border-radius: 50%;
  overflow: hidden;
  flex: none;
  color: #d9ecff;
  font-weight: 650;
}
.avatar img {
  width: 100%;
  height: 100%;
  object-fit: cover;
  display: block;
}
</style>
