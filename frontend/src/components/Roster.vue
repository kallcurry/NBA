<script setup lang="ts">
import { computed, ref } from 'vue'
import { Star, X } from '@lucide/vue'
import type { Member } from '../season'
import { club } from '../api'
import { useStore } from '../store'
import PlayerPhoto from './PlayerPhoto.vue'
const props = defineProps<{ id: number; players: Member[]; busy: boolean }>()
const selected = ref<Member>(),
  dialog = ref<HTMLDialogElement>(),
  kind = ref(''),
  { prefs } = useStore()
const groups: Record<string, string> = { '': '全部', G: '后卫', F: '前锋', C: '中锋' }
const list = computed(() => props.players.filter((p) => !kind.value || p.Position.includes(kind.value)))
function position(code: string) {
  return (
    code
      ?.split('-')
      .map((n) => groups[n] || n)
      .join(' / ') || '—'
  )
}
function show(player: Member) {
  selected.value = player
  dialog.value?.showModal()
}
function height(v: string) {
  const [ft, inch] = v.split('-').map(Number)
  return ft && Number.isFinite(inch) ? Math.round((ft * 12 + inch) * 2.54) + ' cm' : '—'
}
function favorite(p: Member) {
  if (prefs.stars[p.PLAYER_ID]) delete prefs.stars[p.PLAYER_ID]
  else prefs.stars[p.PLAYER_ID] = p.PLAYER
}
</script>
<template>
  <section class="roster">
    <div class="row">
      <h2>
        当前阵容 <span v-if="players.length">{{ players.length }}</span>
      </h2>
      <div class="group">
        <button
          v-for="(label, key) in groups"
          :key="key"
          :aria-pressed="kind === key"
          @click="kind = String(key)"
        >
          {{ label }}
        </button>
      </div>
    </div>
    <div class="squad">
      <button v-for="p in list" :key="p.PLAYER_ID" class="person" @click="show(p)">
        <PlayerPhoto :id="p.PLAYER_ID" :name="p.PLAYER" />
        <div>
          <strong>{{ p.PLAYER }}</strong
          ><span>{{ p.NUM ? '#' + p.NUM + ' · ' : '' }}{{ position(p.Position) }}</span>
        </div>
        <Star v-if="prefs.stars[p.PLAYER_ID]" :size="16" fill="#ffd493" color="#ffd493" />
      </button>
    </div>
    <p v-if="!players.length">{{ busy ? '正在加载阵容…' : '球队暂未提供阵容' }}</p>
    <dialog ref="dialog" @click.self="dialog?.close()">
      <template v-if="selected"
        ><div class="row">
          <img class="crest" :src="`/teams/${id}.svg`" :alt="club(id).name" /><button
            aria-label="关闭球员资料"
            @click="dialog?.close()"
          >
            <X />
          </button>
        </div>
        <PlayerPhoto :key="selected.PLAYER_ID" :id="selected.PLAYER_ID" :name="selected.PLAYER" />
        <h2>{{ selected.PLAYER }}</h2>
        <p>
          {{ club(id).name }} · {{ selected.NUM ? '#' + selected.NUM + ' · ' : ''
          }}{{ position(selected.Position) }}
        </p>
        <div class="bio">
          <div
            v-for="(value, label) in {
              年龄: selected.Age ? selected.Age + ' 岁' : '—',
              身高: height(selected.Height || ''),
              体重: +selected.Weight ? Math.round(+selected.Weight * 0.453592) + ' kg' : '—',
              球龄: selected.EXP === 'R' ? '新秀' : selected.EXP ? selected.EXP + ' 年' : '—',
            }"
            :key="label"
          >
            <span>{{ label }}</span
            ><b>{{ value }}</b>
          </div>
        </div>
        <button class="pill" @click="favorite(selected)">
          {{ prefs.stars[selected.PLAYER_ID] ? '取消收藏' : '收藏球员' }}
        </button></template
      >
    </dialog>
  </section>
</template>
<style scoped>
.roster {
  margin: 24px 0 36px;
}
.roster h2 span {
  color: #93d4fc;
  margin-left: 8px;
}
.group {
  display: flex;
  background: #112139;
  border-radius: 30px;
  padding: 4px;
}
.group button {
  min-height: 34px;
  padding: 0 16px;
  color: #becfe5;
}
.group [aria-pressed='true'] {
  background: #345370;
  color: white;
}
.squad {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(min(274px, 100%), 1fr));
  gap: 12px;
  margin-top: 16px;
}
.person {
  display: flex;
  align-items: center;
  text-align: left;
  gap: 13px;
  background: linear-gradient(120deg, #233751dd, #152339cf);
  border: 1px solid #cce8ff10;
  border-radius: 20px;
  padding: 14px;
  transition:
    background 0.2s,
    transform 0.2s;
}
.person:hover {
  background: #2a4661;
  transform: translateY(-2px);
}
.person strong {
  font-size: 17px;
}
.person span,
.bio span,
dialog p {
  display: block;
  color: #b2c7dd;
}
.person svg {
  margin-left: auto;
}
dialog {
  text-align: center;
  max-width: 480px;
}
dialog .avatar {
  width: 110px;
  margin: 0 auto 16px;
  font-size: 28px;
}
.bio {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 8px;
  padding: 14px 0;
}
.bio b {
  display: block;
  margin-top: 6px;
  font-size: 18px;
}
</style>
