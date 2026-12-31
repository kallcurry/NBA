import { ref, reactive, computed, watch } from 'vue'
import { clockText, moment, running, subscribe, winner } from './live'
import { recap } from './recap'
import { defineStore } from 'pinia'
import {
  club,
  dateText,
  offsetDay,
  normalize,
  today,
  fetchBoard,
  type Game,
  type Board,
  type Metric,
} from './api'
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
  const tick = ref(Date.now())
  const anchors = new Map<string, number>(),
    leaders = new Map<string, number>()
  let streamAt = 0
  function status(g: Game) {
    if (g.done) return '已结束'
    if (stale(g)) return '缓存'
    if (!g.live) return /postpon|delay|cancel/i.test(g.GameStatusText) ? '赛程调整' : '未开赛'
    if (!g.Period) return g.GameStatusText || '比赛中'
    if (/halftime/i.test(g.GameStatusText)) return '中场休息'
    const time = clockText(g, anchors.get(g.id), tick.value)
    return (g.Period > 4 ? '加时' + (g.Period - 4) : '第' + g.Period + '节') + (time ? ' ' + time : '')
  }
  function accept(b: Board) {
    const d = b.Date,
      previous = boards.get(d),
      old = new Map(previous?.games.map((g) => [g.id, g]))
    const games = b.Games.map((raw) => {
      const g = normalize(raw, d),
        p = old.get(g.id)
      if (
        p &&
        ((p.ObservedAt || 0) > (g.ObservedAt || 0) ||
          (p.ObservedAt && p.GameStatus > g.GameStatus) ||
          (p.live && g.live && p.Period > g.Period))
      )
        return p
      if (p && p.ObservedAt && p.ObservedAt === g.ObservedAt && !previous?.stale && !b.Stale) return p
      if (!b.Stale && !previous?.stale && running(p, g)) anchors.set(g.id, Date.now())
      else anchors.delete(g.id)
      if (
        p?.live &&
        !b.Stale &&
        !previous?.stale &&
        !prefs.privacy &&
        (d === day.value || fav(g) || g.id === active.value)
      ) {
        const message = moment(p, g, leaders.get(g.id) || 0)
        if (message) notify(message)
        if (g.done && g.Period >= 4 && Math.abs(g.AwayTeam.Score - g.HomeTeam.Score) <= 3) {
          recap(g)
            .then((r) => {
              const note = winner(g, r)
              if (note && !prefs.privacy) notify(note)
            })
            .catch(() => {})
        }
      }
      const diff = g.AwayTeam.Score - g.HomeTeam.Score
      if (diff) leaders.set(g.id, Math.sign(diff))
      if (g.done) leaders.delete(g.id)
      return g
    })
    if (b.Stale && previous) {
      const seen = new Set(games.map((g) => g.id))
      games.push(...previous.games.filter((g) => !seen.has(g.id)))
    }
    boards.set(d, { games, at: b.Stale && !b.Games.length ? previous?.at : b.At, stale: b.Stale })
  }
  function start() {
    const native = window.go?.main?.App
    native
      ?.CachedToday?.()
      .then((b) => {
        if (b.Date === today() && b.Games.length && !boards.has(b.Date)) accept(b)
      })
      .catch(() => {})
    sync()
    const stop = subscribe(
      (b) => {
        if (b.Date !== today()) return
        streamAt = Date.now()
        accept(b)
      },
      () => {
        streamAt = 0
        sync()
      },
    )
    const clock = window.setInterval(() => {
      tick.value = Date.now()
    }, 1000)
    return () => {
      stop()
      clearInterval(clock)
      clearTimeout(timer)
      serial++
    }
  }
  function load(d: string) {
    const inFlight = pending.get(d)
    if (inFlight) return inFlight
    const job = fetchBoard(d)
      .then((b) => {
        if (b.Date !== d) throw Error('date')
        accept(b)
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
    const began = Date.now(),
      seq = ++serial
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
      const hot = boards
        .get(today())
        ?.games.some(
          (g) => g.live || (!g.done && g.start - Date.now() < 120000 && g.start - Date.now() > -5400000),
        )
      const delay =
        streamAt && Date.now() - streamAt < 16000
          ? 30000
          : hot
            ? Math.max(400, 2500 - (Date.now() - began))
            : 10000
      timer = window.setTimeout(sync, delay)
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
    start,
    sync,
    choose,
    notify,
    book,
    remind,
  }
})
