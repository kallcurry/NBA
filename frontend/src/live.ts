import { club, type Board, type Game } from './api'
import type { Recap } from './recap'
export function seconds(value: string) {
  const m = /^(?:PT)?(\d{1,2})(?:M|:)(\d{1,2}(?:\.\d+)?)S?$/.exec(value?.trim())
  return m && +m[2] < 60 ? +m[1] * 60 + +m[2] : NaN
}
export function running(prev: Game | undefined, g: Game) {
  return (
    !!prev?.live &&
    g.live &&
    prev.Period === g.Period &&
    seconds(prev.GameClock) > seconds(g.GameClock) &&
    !/timeout|break|halftime|end|delay|suspend|review/i.test(
      (g.GameBreakStatus || '') + ' ' + g.GameStatusText,
    )
  )
}
export function clockText(g: Game, anchor: number | undefined, now: number) {
  const value = seconds(g.GameClock)
  if (!Number.isFinite(value)) return ''
  const elapsed = anchor == null ? 0 : Math.floor(Math.max(0, now - anchor) / 1000)
  // Do not project past a buzzer or extrapolate through a lost connection.
  const step = value > 4 ? Math.min(elapsed, 4) : 0
  if (value > 0 && value < 1) return '00:' + value.toFixed(1).padStart(4, '0')
  const left = Math.floor(value - step)
  const pad = (v: number) => String(v).padStart(2, '0')
  return (step ? '≈' : '') + pad(Math.floor(left / 60)) + ':' + pad(left % 60)
}
export function moment(prev: Game, g: Game, leader: number) {
  const a = club(g.a).name,
    b = club(g.b).name
  if (!prev.live) return ''
  if (g.Period > 4 && g.Period > prev.Period) return a + ' · ' + b + ' 进入加时' + (g.Period - 4)
  const diff = g.AwayTeam.Score - g.HomeTeam.Score
  if (!diff || !leader || Math.sign(diff) === leader) return ''
  return (diff > 0 ? a : b) + ' 反超　' + g.AwayTeam.Score + ' – ' + g.HomeTeam.Score
}
export function winner(g: Game, r: Recap) {
  const plays = r.Events || [],
    last = plays.at(-1),
    before = plays.at(-2)
  if (!g.done || !r.Final || !last || !before || last.Period < 4 || seconds(last.Clock) !== 0) return ''
  const end = +last.ScoreAway - +last.ScoreHome
  if (
    !end ||
    (+before.ScoreAway - +before.ScoreHome) * end > 0 ||
    +last.ScoreAway !== g.AwayTeam.Score ||
    +last.ScoreHome !== g.HomeTeam.Score
  )
    return ''
  return club(end > 0 ? g.a : g.b).name + ' · ' + (last.PlayerName || '') + ' 压哨绝杀'
}
export function subscribe(receive: (b: Board) => void, disconnected: () => void) {
  let socket: WebSocket | undefined,
    retry = 0,
    watchdog = 0,
    delay = 1000,
    closed = false
  function lost() {
    clearTimeout(watchdog)
    if (closed) return
    disconnected()
    retry = window.setTimeout(connect, delay)
    delay = Math.min(delay * 2, 30000)
  }
  async function connect() {
    try {
      const url =
        (await window.go?.main?.App?.LiveURL?.()) ||
        (location.host === '127.0.0.1:45327' ? 'ws://127.0.0.1:45327/api/live' : '')
      if (!url || closed) return
      const ws = (socket = new WebSocket(url))
      function arm() {
        clearTimeout(watchdog)
        watchdog = window.setTimeout(() => ws.close(), 21000)
      }
      arm()
      ws.onmessage = (e) => {
        try {
          const data = JSON.parse(e.data)
          if (!Array.isArray(data.Games) || !data.Date) throw Error()
          receive(data)
          delay = 1000
          arm()
        } catch {
          ws.close()
        }
      }
      ws.onclose = lost
    } catch {
      lost()
    }
  }
  connect()
  return () => {
    closed = true
    clearTimeout(retry)
    clearTimeout(watchdog)
    socket?.close()
  }
}
