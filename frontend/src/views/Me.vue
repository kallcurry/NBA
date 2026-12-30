<script setup lang="ts">
import { SwitchRoot, SwitchThumb } from 'reka-ui'
import { teams } from '../teams'
import { useStore } from '../store'
import TeamLink from '../components/TeamLink.vue'
const { prefs: p } = useStore()
const toggles = { privacy: '防剧透', calm: '减少动效' }
</script>
<template>
  <h1>我的</h1>
  <div class="twocol">
    <div class="box">
      <div class="row">
        <h2>我的球队</h2>
        <RouterLink to="/teams">管理 ›</RouterLink>
      </div>
      <div v-for="t in teams.filter((t) => p.follows[t.id])" class="statrow" :key="t.id">
        <TeamLink :id="t.id" follow />
      </div>
      <h3>收藏球员</h3>
      <div class="statrow" v-for="(name, id) in p.stars" :key="id">
        {{ name }}<button @click="delete p.stars[id]">取消收藏</button>
      </div>
    </div>
    <div class="box">
      <h2>观赛设置</h2>
      <div class="statrow" v-for="(label, key) in toggles" :key="key">
        {{ label
        }}<SwitchRoot class="switch" :aria-label="label" :data-pref="key" v-model="p[key]"
          ><SwitchThumb
        /></SwitchRoot>
      </div>
      <h3>应用内开赛提醒</h3>
      <select v-model.number="p.lead" id="lead" aria-label="提醒时间">
        <option v-for="n in [5, 15, 30]" :key="n" :value="n">提前 {{ n }} 分钟</option>
      </select>
      <div class="statrow" v-for="(v, k) in p.alarms" :key="k">
        {{ v.name }} {{ v.time }}<button :data-book="k" @click="delete p.alarms[k]">取消</button>
      </div>
    </div>
  </div>
</template>
