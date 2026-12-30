import { computed, reactive, ref } from 'vue'
import { defineStore } from 'pinia'
import { teams } from './teams'
export interface SeriesGame {
  ID: string
  A: number
  B: number
  AScore: number
  BScore: number
  Status: number
  Text: string
  Label: string
}
export interface Member {
  PLAYER_ID: number
  PLAYER: string
  NUM: string
  Position: string
  Height: string
  Weight: string
  Age: number
  EXP: string
}
export interface Standing {
  Roster?: Member[] | null
  ID: number
  Season: string
  Rank: number
  Wins: number
  Losses: number
  Points: number | null
  Allowed: number | null
  Rebounds: number | null
  Assists: number | null
  LastTen: { ID: string; Date: string; Opponent: number; For: number; Against: number; Won: boolean }[] | null
  At: string
  Stale: boolean
  Playoffs: SeriesGame[] | null
}
export function pct(t: Standing) {
  return t.Wins + t.Losses ? ((100 * t.Wins) / (t.Wins + t.Losses)).toFixed(1) + '%' : '—'
}
export const useSeason = defineStore('season', () => {
  const records = reactive(new Map<number, Standing>()),
    busy = ref(false),
    failed = ref(0)
  const season = computed(() =>
    [...records.values()]
      .map((r) => r.Season)
      .sort()
      .at(-1),
  )
  const get = (id: number) => {
    const r = records.get(id)
    return r?.Season === season.value ? r : undefined
  }
  const stale = computed(() => [...records.values()].some((t) => t.Stale || t.Season !== season.value))
  const rank = (id: number) => get(id)?.Rank || 99
  const conferences = computed(() =>
    [true, false].map((west) => ({
      name: west ? '西部' : '东部',
      west,
      teams: teams.filter((t) => t.west === west).sort((a, b) => rank(a.id) - rank(b.id)),
    })),
  )
  const games = computed(() => {
    const items = new Map<string, SeriesGame>()
    for (const r of records.values())
      if (r.Season === season.value)
        for (const g of r.Playoffs || []) {
          if ((items.get(g.ID)?.Status || 0) < g.Status) items.set(g.ID, g)
        }
    return [...items.values()].sort((a, b) => a.ID.localeCompare(b.ID))
  })
  const series = computed(() => {
    const m = new Map<string, { key: string; a: number; b: number; x: number; y: number; label: string }>()
    for (const g of games.value) {
      const key = g.ID.startsWith('005') ? g.ID : g.ID.slice(0, 9),
        item = m.get(key) || {
          key,
          a: g.A,
          b: g.B,
          x: 0,
          y: 0,
          label: g.ID.startsWith('005')
            ? '附加赛'
            : ['', '首轮', '分区半决赛', '分区决赛', '总决赛'][+g.ID[7]] || g.Label,
        }
      if (g.Status === 3 && g.AScore !== g.BScore) {
        if ((g.AScore > g.BScore ? g.A : g.B) === item.a) item.x++
        else item.y++
      }
      m.set(key, item)
    }
    return [...m.values()]
  })
  async function refresh(first?: number) {
    if (busy.value) return
    busy.value = true
    failed.value = 0
    const queue = teams
      .map((t) => t.id)
      .filter((n) => {
        const r = records.get(n)
        return !r || r.Stale || Date.now() - Date.parse(r.At) > 1800000
      })
      .sort((a, b) => Number(b === first) - Number(a === first))
    async function worker() {
      while (queue.length) {
        const n = queue.shift()!
        try {
          const api = window.go?.main?.App
          const row: Standing = api
            ? await api.Profile(n)
            : await (await fetch('/api/team/' + n, { signal: AbortSignal.timeout(13000) })).json()
          if (row.ID !== n) throw Error()
          records.set(n, row)
        } catch {
          failed.value++
          const old = records.get(n)
          if (old) old.Stale = true
        }
      }
    }
    try {
      await Promise.all(Array.from({ length: 4 }, worker))
    } finally {
      busy.value = false
    }
  }
  return { busy, failed, stale, season, records, get, conferences, series, refresh }
})
