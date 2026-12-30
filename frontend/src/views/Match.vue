<script setup lang="ts">
import { computed, ref, defineAsyncComponent } from 'vue'
import { useRoute } from 'vue-router'
import { useStore } from '../store'
import Lights from '../components/Lights.vue'
import { openChannel, dateText, club } from '../api'
import TeamLink from '../components/TeamLink.vue'
import Book from '../components/Book.vue'
import Recent from '../components/Recent.vue'
const Report = defineAsyncComponent(() => import('../components/Report.vue'))
const id = String(useRoute().params.id),
  s = useStore(),
  g = computed(() => s.byID(id)),
  expanded = ref(false),
  dialog = ref<HTMLDialogElement>()
async function open(key: 'nba' | 'qq') {
  dialog.value?.close()
  try {
    await openChannel(key)
  } catch {
    s.notify('无法打开观赛渠道')
  }
}
function retry() {
  s.sync()
  s.loadWeek()
}
</script>
<template>
  <template v-if="g"
    ><div class="summary" :style="{ '--away': '#' + club(g.a).color, '--host': '#' + club(g.b).color }">
      <Lights />
      <div>{{ dateText(g.date) }} · {{ s.status(g) }}</div>
      <div class="duel">
        <TeamLink :id="g.a" /><strong>{{ s.score(g) }}</strong
        ><TeamLink :id="g.b" />
      </div>
      <div class="row">
        <Book :g="g" /><button
          class="pill reportBtn"
          data-report
          v-if="g.GameStatus > 1 && !s.prefs.privacy"
          @click="expanded = !expanded"
        >
          {{ expanded ? '收起图文' : '图文 / 数据' }}</button
        ><button class="pill" @click="dialog?.showModal()">观赛渠道</button>
      </div>
    </div>
    <section class="report" v-if="expanded && !s.prefs.privacy"><Report :game="g" /></section>
    <div class="twocol"><Recent v-for="n in [g.a, g.b]" :key="n" :id="n" :except="g.id" /></div>
    <dialog id="channels" ref="dialog">
      <div class="row">
        <h2>观赛渠道</h2>
        <button @click="dialog?.close()">关闭</button>
      </div>
      <button class="pill" @click="open('nba')">NBA 官方 ↗</button
      ><button class="pill" @click="open('qq')">腾讯体育 ↗</button>
    </dialog></template
  >
  <div class="loading" v-else>
    {{ s.weekBusy ? '正在查询比赛…' : '暂时无法获取比赛' }}
    <button class="pill" @click="retry">重新同步</button>
  </div>
</template>
