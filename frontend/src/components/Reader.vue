<script setup lang="ts">
import { watch, ref } from 'vue'
import { ArrowLeft, RefreshCw } from '@lucide/vue'
import { reading, read, headline, artwork, stamp, openStory } from '../media'
const desktop = !!window.go?.main?.App
const dialog = ref<HTMLDialogElement>(),
  body = ref(''),
  failed = ref(false)
let seq = 0
async function show() {
  const item = reading.value,
    token = ++seq
  if (!item) return
  body.value = ''
  failed.value = false
  if (!dialog.value?.open) dialog.value?.showModal()
  dialog.value?.scrollTo(0, 0)
  try {
    if (item.Kind !== '资讯') throw Error()
    const content = await read(item.Link)
    if (token === seq) body.value = content
  } catch {
    if (token === seq) failed.value = true
  }
}
watch(reading, show, { flush: 'post' })
function close() {
  seq++
  reading.value = undefined
  dialog.value?.close()
}
</script>
<template>
  <dialog
    class="reader"
    ref="dialog"
    aria-labelledby="story-title"
    @cancel.prevent="close"
    @click.self="close"
  >
    <article v-if="reading">
      <header>
        <button @click="close" autofocus><ArrowLeft :size="20" />返回</button
        ><span>{{ reading.Source || 'NBA' }}　·　{{ stamp(reading) }}</span>
      </header>
      <img
        v-if="reading.Image"
        :src="artwork(reading)"
        alt=""
        @error="($event.target as HTMLImageElement).hidden = true"
      />
      <section>
        <h1 id="story-title">{{ headline(reading) }}</h1>
        <div v-if="failed" role="status">
          {{ reading.Kind === '资讯' ? '正文暂时无法加载' : '这段视频暂时无法播放。' }}
          <button v-if="reading.Kind === '资讯'" @click="show"><RefreshCw :size="18" />重新加载</button>
          <button
            v-else-if="reading.Kind !== '资讯' && desktop"
            @click="
              openStory(reading).then((ok) => {
                if (ok) close()
              })
            "
          >
            重新播放
          </button>
        </div>
        <p v-else-if="body">{{ body }}</p>
        <div v-else class="loading" role="status">正在加载正文…</div>
      </section>
    </article>
  </dialog>
</template>
<style scoped>
.reader {
  margin: auto;
  width: min(840px, 87vw);
  max-height: 86vh;
  overflow: auto;
  padding: 0;
  background: linear-gradient(148deg, #192b44, #0c1525 60%);
  border: 1px solid #a7dfff26;
  box-shadow: 0 28px 120px #0009;
  scrollbar-width: thin;
  scrollbar-color: #5682a4 transparent;
  overscroll-behavior: contain;
}
.reader[open] {
  animation: enter 0.32s ease-out;
}
@keyframes enter {
  from {
    transform: translateY(18px);
    opacity: 0;
  }
}
header,
button {
  display: flex;
  align-items: center;
  gap: 9px;
}
header {
  position: sticky;
  top: 0;
  padding: 13px 24px;
  justify-content: space-between;
  background: #101d30f2;
  color: #a8c8e4;
  z-index: 1;
}
button {
  padding: 10px 16px;
  background: #bce6ff18;
  border-radius: 30px;
  color: white;
}
button:hover {
  background: #438cbd70;
}
img {
  width: 100%;
  max-height: 33vh;
  object-fit: cover;
  mask-image: linear-gradient(#000 75%, transparent);
}
section {
  padding: 24px clamp(24px, 4vw, 60px) 48px;
  white-space: normal;
  overflow-wrap: anywhere;
  user-select: text;
}
h1 {
  font-size: clamp(25px, 2.3vw, 38px);
  line-height: 1.22;
  margin: 0 0 24px;
}
p {
  white-space: pre-line;
  font: 400 19px/1.82 system-ui;
  color: #dae5f4;
}
section button {
  margin-top: 18px;
}
</style>
