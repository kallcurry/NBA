<script setup lang="ts">
import { onMounted, onUnmounted, ref, watch } from 'vue'
const props = defineProps<{ ready: boolean }>()
const emit = defineEmits<{ finish: [] }>()
const leaving = ref(false)
let minimum = false,
  first = 0,
  deadline = 0,
  exit = 0
function finish() {
  if (leaving.value) return
  leaving.value = true
  exit = window.setTimeout(() => emit('finish'), 320)
}
watch(
  () => props.ready,
  (ready) => {
    if (ready && minimum) finish()
  },
)
onMounted(() => {
  first = window.setTimeout(() => {
    minimum = true
    if (props.ready) finish()
  }, 1100)
  deadline = window.setTimeout(finish, 2200)
  window.addEventListener('keydown', finish)
})
onUnmounted(() => {
  clearTimeout(first)
  clearTimeout(deadline)
  clearTimeout(exit)
  window.removeEventListener('keydown', finish)
})
</script>
<template>
  <button class="intro" :class="{ leaving }" aria-label="跳过开场" @click="finish">
    <svg viewBox="0 0 800 420" fill="none" aria-hidden="true">
      <g stroke="#9adfff" opacity=".21">
        <rect x="10" y="10" width="780" height="400" rx="20" />
        <circle cx="400" cy="210" r="70" />
        <path
          d="M400 10V410M10 124H156V296H10M790 124H644V296H790M10 40H84A178 178 0 0 1 84 380H10M790 40H716A178 178 0 0 0 716 380H790"
        />
      </g>
    </svg>
    <div class="mark">
      <svg viewBox="0 0 100 100" fill="none" stroke="currentColor" stroke-width="4">
        <circle cx="50" cy="50" r="46" />
        <path d="M4 50H96M50 4V96M18 17Q67 50 18 83M82 17Q33 50 82 83" />
      </svg>
    </div>
    <strong>COURTSIDE</strong>
    <div class="shine"></div>
  </button>
</template>
<style scoped>
.intro {
  position: fixed;
  inset: 0;
  z-index: 42;
  width: 100%;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 24px;
  background: radial-gradient(ellipse at 50% 44%, #16385a, #081427 47%, #060b13 90%);
  border-radius: 0;
  overflow: hidden;
  transition: opacity 0.32s ease;
}
.intro.leaving {
  opacity: 0;
  pointer-events: none;
}
.intro > svg {
  position: absolute;
  width: 105%;
  transform: rotate(-13deg);
  mask-image: radial-gradient(ellipse, #000 10%, transparent 72%);
  stroke-dasharray: 2500;
  animation: draw 1.38s ease-out both;
}
.mark {
  color: #a5e4ff;
  width: clamp(76px, 8vw, 154px);
  filter: drop-shadow(0 0 28px #6fc4ff70);
  animation: bounce 0.96s both;
}
.mark svg {
  display: block;
  width: 100%;
  animation: roll 0.98s ease-out both;
}
strong {
  font: italic 900 clamp(46px, 5vw, 100px)/1 system-ui;
  letter-spacing: -0.035em;
  animation: arriveLogo 0.65s 0.27s both;
}
.shine {
  width: 84px;
  height: 4px;
  border-radius: 5px;
  background: #9ae0ff;
  animation: line 0.88s 0.32s both;
}
@keyframes line {
  from {
    opacity: 0;
    transform: scaleX(0);
  }
}
@keyframes draw {
  from {
    stroke-dashoffset: 2500;
  }
}
@keyframes arriveLogo {
  from {
    opacity: 0;
    transform: translateY(20px);
  }
}
@keyframes roll {
  from {
    transform: rotate(-148deg);
  }
}
@keyframes bounce {
  0% {
    transform: translateY(-170px);
    opacity: 0;
    animation-timing-function: ease-in;
  }
  44% {
    transform: translateY(7px) scale(1.07, 0.91);
    opacity: 1;
    animation-timing-function: ease-out;
  }
  68% {
    transform: translateY(-24px);
    animation-timing-function: ease-in;
  }
  86% {
    transform: translateY(2px) scale(1.02, 0.98);
  }
  100% {
    transform: none;
  }
}
</style>
