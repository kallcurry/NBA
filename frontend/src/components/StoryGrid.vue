<script setup lang="ts">
import { ArrowUpRight, Play } from '@lucide/vue'
import { artwork, openStory, stamp, headline, type Story } from '../media'
defineProps<{ items: Story[] }>()
</script>
<template>
  <div class="stories">
    <button
      v-for="v of items"
      :key="v.Link"
      :title="v.Title + ' · 在浏览器打开 NBA 官网'"
      @click="openStory(v)"
    >
      <div class="still">
        <em>{{
          v.Kind === '十佳球' ? 'TOP 10' : v.Kind === '资讯' ? 'NEWS' : v.Kind === '集锦' ? 'RECAP' : 'PLAYS'
        }}</em>
        <img
          v-if="v.Image"
          :src="artwork(v)"
          decoding="async"
          alt=""
          loading="lazy"
          referrerpolicy="no-referrer"
          @error="($event.target as HTMLImageElement).hidden = true"
        />
        <span v-if="v.Kind !== '资讯'"
          ><Play fill="currentColor" :size="14" />{{ v.Duration || '播放' }}</span
        >
        <ArrowUpRight class="out" :size="20" />
      </div>
      <div class="meta">
        {{ v.Kind }} <time>{{ stamp(v) }}</time>
      </div>
      <strong>{{ headline(v) }}</strong>
    </button>
  </div>
</template>
<style scoped>
.stories {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(clamp(245px, 21vw, 430px), 1fr));
  gap: var(--space);
  margin-bottom: var(--space);
}
.stories button {
  display: block;
  align-self: stretch;
  text-align: left;
  min-width: 0;
  border-radius: 21px;
  background: linear-gradient(125deg, #203350, #111c30);
  overflow: hidden;
  padding: 0 0 18px;
  transition:
    transform 0.2s,
    box-shadow 0.2s;
}
.stories button:is(:hover, :focus-visible) {
  transform: translateY(-4px);
  box-shadow:
    0 12px 28px #03081175,
    inset 0 0 0 1px #8bcbff70;
}
.stories button:nth-child(3n + 2) {
  --tone: #813636b0;
}
.stories button:nth-child(3n) {
  --tone: #116f67ba;
}
.still {
  position: relative;
  aspect-ratio: 16/9;
  background:
    linear-gradient(50deg, var(--tone, #4b3785bd), transparent),
    url(/court.png) center/cover;
  overflow: hidden;
}
.still em {
  position: absolute;
  left: 7%;
  bottom: 11%;
  font-size: clamp(30px, 3vw, 64px);
  letter-spacing: -0.06em;
  color: #fff9;
  font-weight: 900;
}
.still img {
  position: relative;
  width: 100%;
  height: 100%;
  object-fit: cover;
  transition: transform 0.36s;
}
button:hover img {
  transform: scale(1.045);
}
.still span,
.out {
  position: absolute;
  right: 12px;
  background: #07111ede;
  border-radius: 26px;
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 6px 11px;
  bottom: 10px;
  font-size: 15px;
}
.out {
  top: 12px;
  bottom: auto;
  width: 30px;
  height: 30px;
  padding: 5px;
}
.meta {
  margin: 15px 17px 8px;
  font-size: 15px;
  color: #87dbff;
  display: flex;
  justify-content: space-between;
}
time {
  color: #bbcade;
}
strong {
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
  line-height: 1.36;
  height: 2.72em;
  margin: 0 17px;
  font-size: clamp(17px, 1.22vw, 24px);
  white-space: normal;
}
</style>
