<script setup lang="ts">
import { ref } from 'vue'
import { today, dateText } from '../api'
import { useStore } from '../store'
const s = useStore(),
  dialog = ref<HTMLDialogElement>()
function pick(d: string) {
  s.choose(d)
  dialog.value?.close()
}
</script>
<template>
  <button id="dateLink" @click="dialog?.showModal()">{{ dateText(s.day) }}　⌄</button>
  <dialog ref="dialog" id="days" @click.self="dialog?.close()">
    <h2>比赛日 · 北京时间</h2>
    <div class="dates">
      <button v-for="d in s.week" :key="d" :class="{ on: s.day === d }" :data-day="d" @click="pick(d)">
        {{ d === today() ? '今天' : '日一二三四五六'[new Date(d).getUTCDay()] }}<b>{{ +d.slice(-2) }}</b>
      </button>
    </div>
  </dialog>
</template>
