<script setup lang="ts">
import { computed, ref } from 'vue'
import { CalendarDays, ChevronLeft, ChevronRight, ChevronsLeft, ChevronsRight, X } from '@lucide/vue'
import { today, dateText, offsetDay } from '../api'
import { useStore } from '../store'
const s = useStore(),
  dialog = ref<HTMLDialogElement>(),
  cursor = ref(s.day),
  entry = ref(s.day)
const gameDays = computed(() => {
  const days = new Map<string, number>()
  for (const g of s.all) days.set(g.date, (days.get(g.date) || 0) + 1)
  return days
})
const month = computed(() => cursor.value.slice(0, 7))
const dates = computed(() => {
  const first = month.value + '-01',
    start = (new Date(first).getUTCDay() + 6) % 7
  return Array.from({ length: 42 }, (_, i) => offsetDay(first, i - start))
})
function move(n: number) {
  const d = new Date(month.value + '-01')
  d.setUTCMonth(d.getUTCMonth() + n)
  if (d.getUTCFullYear() >= 1 && d.getUTCFullYear() <= 9999) cursor.value = d.toISOString().slice(0, 10)
}
function open() {
  entry.value = cursor.value = s.day
  dialog.value?.showModal()
}
function pick(d: string) {
  if (!/^\d{4}-\d{2}-\d{2}$/.test(d)) return
  s.choose(d)
  dialog.value?.close()
}
</script>
<template>
  <div class="calendarNav">
    <button aria-label="前一天" title="前一天" @click="pick(offsetDay(s.day, -1))"><ChevronLeft /></button>
    <button id="dateLink" :title="s.day + ' · 选择比赛日'" @click="open">
      <CalendarDays :size="19" />{{ dateText(s.day) }}
    </button>
    <button aria-label="后一天" title="后一天" @click="pick(offsetDay(s.day, 1))"><ChevronRight /></button>
    <button v-if="s.day !== today()" class="todayQuick" @click="pick(today())">今天</button>
  </div>
  <dialog ref="dialog" id="days" @click.self="dialog?.close()">
    <div class="row">
      <h2>比赛日 · 北京时间</h2>
      <button aria-label="关闭日历" @click="dialog?.close()"><X /></button>
    </div>
    <div class="months">
      <button aria-label="上一年" @click="move(-12)"><ChevronsLeft /></button
      ><button aria-label="上一月" @click="move(-1)"><ChevronLeft /></button
      ><strong>{{ month.slice(0, 4) }} 年 {{ +month.slice(-2) }} 月</strong
      ><button aria-label="下一月" @click="move(1)"><ChevronRight /></button
      ><button aria-label="下一年" @click="move(12)"><ChevronsRight /></button>
    </div>
    <div class="monthGrid">
      <span v-for="w in '一二三四五六日'" :key="w">{{ w }}</span><button
        v-for="d in dates"
        :key="d"
        :class="{ other: !d.startsWith(month), now: d === today() }"
        :aria-pressed="s.day === d"
        :aria-label="d"
        :data-day="d"
        :title="gameDays.has(d) ? d + ' · ' + gameDays.get(d) + ' 场' : d"
        @click="pick(d)"
      >
        {{ +d.slice(-2)
        }}<i v-if="gameDays.has(d)" :style="{ width: Math.min(24, 5 + gameDays.get(d)! * 1.25) + 'px' }" />
      </button>
    </div>
    <form @submit.prevent="pick(entry)">
      <input v-model="entry" aria-label="指定日期" type="date" required /><button class="pill" type="submit">
        前往</button
      ><button type="button" @click="pick(today())">回到今天</button>
    </form>
  </dialog>
</template>
<style scoped>
.calendarNav,
.months,
form,
.calendarNav button,
dialog button {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
}
.calendarNav {
  gap: 1px;
  white-space: nowrap;
}
.calendarNav button {
  padding: 0 4px;
}
.calendarNav button:hover,
dialog button:hover {
  background: #ffffff12;
  color: #bceaff;
}
.calendarNav .todayQuick {
  background: #263b52;
  font-size: 15px;
  padding: 0 11px;
  min-height: 32px;
  margin-left: 6px;
  color: #a0dcff;
}
#days {
  width: min(480px, 95vw);
  background: linear-gradient(150deg, #1c334d, #0f1929);
  box-shadow: 0 22px 85px #0009;
  padding: 16px 22px;
}
#days h2 {
  font-size: 19px;
}
.row {
  justify-content: space-between !important;
}
.months strong {
  flex: 1;
  text-align: center;
  font-size: 20px;
}
.months button {
  width: 42px;
}
.monthGrid {
  display: grid;
  grid-template-columns: repeat(7, 1fr);
  text-align: center;
  gap: 3px;
  margin: 10px 0 16px;
}
.monthGrid span {
  color: #a3bbd2;
  margin-bottom: 5px;
}
.monthGrid button {
  font-size: 17px;
  min-height: 40px;
  border-radius: 14px;
}
.other {
  color: #8191a9;
}
.now {
  box-shadow: inset 0 0 0 1px #82ceff;
}
.monthGrid [aria-pressed='true'] {
  background: #a5ddff;
  color: #081522;
  font-weight: 700;
}
form {
  border-top: 1px solid #ffffff21;
  padding-top: 10px;
  justify-content: space-between;
}
dialog form input {
  position: static;
  opacity: 1;
  pointer-events: auto;
  background: #0c1829;
  color: white;
  font: inherit;
  padding: 8px;
  border: 1px solid #ffffff20;
  border-radius: 12px;
}
#days form .pill {
  width: auto;
  margin: 0;
  padding: 0 14px;
}
@media (max-width: 1100px) {
  #home #dateLink {
    font-size: 17px;
  }
  #dateLink svg {
    display: none;
  }
  .calendarNav svg {
    width: 18px;
  }
}
.monthGrid button {
  position: relative;
}
.monthGrid i {
  position: absolute;
  bottom: 2px;
  height: 3px;
  background: var(--mint);
  border-radius: 4px;
}
.monthGrid [aria-pressed='true'] i {
  background: var(--ink);
}
#days {
  background:
    radial-gradient(ellipse at 10% 0%, #22423f, transparent 58%),
    radial-gradient(ellipse at 96% 120%, #3a3042, transparent 50%), #0c1724;
}
</style>
