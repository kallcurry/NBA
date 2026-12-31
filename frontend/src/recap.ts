import { club, type Game } from './api'
interface Event {
  Period: number
  Clock: string
  PlayerName: string
  ScoreAway: string
  ScoreHome: string
}
export interface PlayerLine {
  PersonID: number
  FirstName: string
  FamilyName: string
  NameI: string
  Status?: string
  Position: string
  JerseyNum: string
  Comment: string
  Statistics:
    | ({ Minutes: string } & Partial<
        Record<
          | 'Points'
          | 'Assists'
          | 'Steals'
          | 'Blocks'
          | 'Turnovers'
          | 'ReboundsTotal'
          | 'FoulsPersonal'
          | 'PlusMinusPoints'
          | 'FieldGoalsMade'
          | 'FieldGoalsAttempted'
          | 'ThreePointersMade'
          | 'ThreePointersAttempted'
          | 'FreeThrowsMade'
          | 'FreeThrowsAttempted',
          number | null
        >
      >)
    | null
}
export interface Team {
  Players?: PlayerLine[] | null
  Inactives?: PlayerLine[] | null
  TeamID: number
  Score: number
  Statistics: Record<string, number> | null
}
export interface Recap {
  Stale?: boolean
  Source?: string
  Splits?: number[][] | null
  Clips?: import('./media').Story[] | null
  Away: Team
  Home: Team
  Events: Event[] | null
  Final: boolean
}
export async function recap(g: Game): Promise<Recap> {
  const slug = [club(g.a).abbr, 'vs', club(g.b).abbr, g.id].join('-').toLowerCase()
  const native = window.go?.main?.App
  const r: Recap = native
    ? await native.Recap(slug)
    : await (await fetch('/api/recap/' + slug, { signal: AbortSignal.timeout(12500) })).json()
  if (r.Away.TeamID !== g.AwayTeam.TeamID || r.Home.TeamID !== g.HomeTeam.TeamID) throw Error('team mismatch')
  return r
}
export const duration = (p: number) => Math.min(p, 4) * 720 + Math.max(0, p - 4) * 300
export const quarter = (p: number) => (p <= 4 ? '第' + p + '节' : '加时' + (p - 3))
export function analyze(events: Event[]) {
  let x = 0,
    y = 0,
    last = 0,
    changes = 0,
    ties = 0,
    leadA = 0,
    leadB = 0,
    run = 0,
    best = 0
  const plays = events.map((e) => {
    const a = +e.ScoreAway,
      b = +e.ScoreHome,
      margin = a - b,
      who = Math.sign(margin),
      pts = a - x + b - y,
      away = a > x
    const flip = !!(last && who && last !== who)
    if (flip) changes++
    if (!who) ties++
    if (who) last = who
    leadA = Math.max(leadA, margin)
    leadB = Math.max(leadB, -margin)
    run = away ? Math.max(0, run) + pts : Math.min(0, run) - pts
    if (Math.abs(run) > Math.abs(best)) best = run
    x = a
    y = b
    const [m, s] = e.Clock.slice(2, -1).split('M'),
      left = Number(m) * 60 + Number(s)
    return {
      a,
      b,
      margin,
      away,
      pts,
      flip,
      period: e.Period,
      seconds: duration(e.Period) - left,
      clock: m.padStart(2, '0') + ':' + Number(s).toFixed(1).padStart(4, '0').replace(/\.0$/, ''),
      player: e.PlayerName,
    }
  })
  return { plays, leadA, leadB, ties, changes, best }
}
