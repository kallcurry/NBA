import { ref, reactive, computed, watch } from 'vue'
import { defineStore } from 'pinia'
import { club, dateText, offsetDay, normalize, today, fetchBoard, type Game, type Metric } from './api'
interface Alarm {
  name: string
  start: number
  time: string
  sent?: boolean
}
interface Preferences {
  privacy: boolean
  calm: boolean
  lead: number
  follows: Record<number, boolean>
  stars: Record<number, string>
  alarms: Record<string, Alarm>
}
interface Daily {
  games: Game[]
  at?: string
  stale: boolean
}
export const useStore = defineStore('courtside', () => {
  const prefs = reactive<Preferences>({
    privacy: false,
    calm: false,
    lead: 15,
    follows: {},
    stars: {},
    alarms: {},
  })
  try {
    const saved = JSON.parse(localStorage.getItem('court.v3') || '{}')
    Object.assign(prefs, saved, { privacy: saved?.privacy === true })
  } catch {}
  const alert = ref(''),
    day = ref(today()),
    focus = ref(''),
    mine = ref(false),
    tracked = ref<string[]>([])
  const metric = ref<Metric>('Points'),
    weekBusy = ref(false)
  const boards = reactive(new Map<string, Daily>()),
    pending = new Map<string, Promise<void>>()
  const board = computed(() => boards.get(day.value)),
    games = computed(() =>
      [...(board.value?.games || [])].sort(
        (a, b) => Number(b.live) - Number(a.live) || a.start - b.start || a.id.localeCompare(b.id),
      ),
    )
  const active = ref(''),
    activeDay = ref('')
  const week = computed(() => {
    const center = byID(active.value)?.date || activeDay.value || day.value
    return Array.from({ length: 7 }, (_, i) => offsetDay(center, i - 3))
  })
  const all = computed(() => [...boards.values()].flatMap((b) => b.games).sort((a, b) => a.start - b.start))
  const byID = (id: string) => all.value.find((g) => g.id === id)
  const fav = (g: Game) => !!(prefs.follows[g.a] || prefs.follows[g.b])
  const rows = computed(() => games.value.filter((g) => !mine.value || fav(g)))
  // Manual selection survives live refreshes and list reordering.
  const hero = computed(() => rows.value.find((g) => g.id === focus.value) ?? rows.value[0])
  const anim = computed(() => !prefs.calm && !matchMedia('(prefers-reduced-motion: reduce)').matches)
  watch(prefs, () => {
    try {
      localStorage.setItem('court.v3', JSON.stringify(prefs))
    } catch {
      notify('本机设置未能保存')
    }
  })
  function score(g: Game) {
    return g.GameStatus === 1
      ? g.time
      : prefs.privacy
        ? '比分已隐藏'
        : g.AwayTeam.Score + ' – ' + g.HomeTeam.Score
  }
  function stale(g: Game) {
    return boards.get(g.date)?.stale
  }
  function status(g: Game) {
    if (g.done) return '已结束'
    if (stale(g)) return '缓存'
    if (!g.live) return /postpon|delay|cancel/i.test(g.GameStatusText) ? '赛程调整' : '未开赛'
    const m = g.GameClock.match(/PT(\d+)M(\d+)/)
    return (
      (g.Period > 4 ? '加时' + (g.Period - 4) : '第' + g.Period + '节') +
      (m ? ' ' + m[1].padStart(2, '0') + ':' + m[2].padStart(2, '0') : '')
    )
  }
  function load(d: string) {
    const inFlight = pending.get(d)
    if (inFlight) return inFlight
    const job = fetchBoard(d)
      .then((b) => {
        if (b.Date !== d) throw Error('date')
        const games = b.Games.map((g) => normalize(g, d))
        const previous = boards.get(d)
        if (b.Stale && previous) {
          const seen = new Set(games.map((g) => g.id))
          games.push(...previous.games.filter((g) => !seen.has(g.id)))
        }
        boards.set(d, { games, at: b.Stale && !b.Games.length ? previous?.at : b.At, stale: b.Stale })
      })
      .catch(() => {
        boards.set(d, { ...(boards.get(d) || { games: [] }), stale: true })
      })
      .finally(() => pending.delete(d))
    pending.set(d, job)
    return job
  }
  async function loadWeek() {
    weekBusy.value = true
    if (active.value && !byID(active.value)) await load(activeDay.value || day.value)
    await Promise.all(week.value.filter((d) => !boards.has(d) || boards.get(d)?.stale).map(load))
    weekBusy.value = false
  }
  let timer = 0,
    serial = 0,
    lastDay = today(),
    toast = 0
  async function sync() {
    const seq = ++serial
    clearTimeout(timer)
    if (lastDay !== today()) {
      if (day.value === lastDay) day.value = today()
      lastDay = today()

      focus.value = ''
      tracked.value = []
    }
    const targets = new Set([day.value, today(), byID(active.value)?.date || activeDay.value || day.value])
    await Promise.all([...targets].map(load))
    if (seq === serial) {
      remind()
      timer = window.setTimeout(sync, 10000)
    }
  }
  function choose(d: string) {
    if (!/^\d{4}-\d{2}-\d{2}$/.test(d) || !Number.isFinite(Date.parse(d)) || offsetDay(d, 0) !== d) return
    day.value = d
    focus.value = ''
    tracked.value = []
    sync()
  }
  function notify(text: string) {
    alert.value = text
    clearTimeout(toast)
    toast = window.setTimeout(() => (alert.value = ''), 12000)
  }
  function book(g: Game) {
    if (prefs.alarms[g.id]) delete prefs.alarms[g.id]
    else
      prefs.alarms[g.id] = {
        name: club(g.a).name + ' vs ' + club(g.b).name,
        start: g.start,
        time: dateText(g.date) + ' ' + g.time,
      }
  }
  function remind() {
    const ready = []
    for (const [key, v] of Object.entries(prefs.alarms)) {
      const g = byID(key)
      if (g) {
        v.start = g.start
        v.time = dateText(g.date) + ' ' + g.time
      }
      if (v.start <= Date.now()) delete prefs.alarms[key]
      else if (!v.sent && v.start - Date.now() <= prefs.lead * 60000) {
        ready.push(v.name)
        v.sent = true
      }
    }
    if (ready.length) notify(ready.join('、') + ' 即将开赛')
  }
  return {
    prefs,
    alert,
    day,
    focus,
    mine,
    tracked,
    metric,
    board,
    games,
    week,
    all,
    byID,
    rows,
    hero,
    anim,
    score,
    status,
    stale,
    loadWeek,
    weekBusy,
    active,
    activeDay,
    sync,
    choose,
    notify,
    book,
    remind,
  }
})
