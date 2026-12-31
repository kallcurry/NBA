import { teams } from './teams'
export const club = (n: number) => teams[n - 37]
export const metrics = { Points: '得分', Rebounds: '篮板', Assists: '助攻', Steals: '抢断', Blocks: '盖帽' }
export type Metric = keyof typeof metrics
export type Player = { PersonID: number; Name: string } & Record<Metric, string>
export interface Side {
  TeamID: number
  Score: number
  Periods: { Score: number }[] | null
  TeamLeader?: Player | null
  MarqueePlayer: string
}
interface WireGame {
  Source?: string
  GameBreakStatus?: string
  ObservedAt?: number
  GameID: string
  GameTimeUTC: string
  GameClock: string
  GameStatus: number
  GameStatusText: string
  Period: number
  AwayTeam: Side
  HomeTeam: Side
}
export interface Game extends WireGame {
  id: string
  a: number
  b: number
  date: string
  time: string
  start: number
  live: boolean
  done: boolean
}
export interface Board {
  Date: string
  At: string
  Stale: boolean
  Games: WireGame[]
}
interface Native {
  CachedToday(): Promise<Board>
  LiveURL(): Promise<string>
  Magazine(): Promise<import('./media').Magazine>
  ReadStory(link: string): Promise<string>
  OpenStory(link: string): Promise<void>
  Recap(slug: string): Promise<import('./recap').Recap>
  Profile(id: number): Promise<import('./season').Standing>
  Board(day: string): Promise<Board>
  OpenChannel(name: string): Promise<void>
}
declare global {
  interface Window {
    go?: { main?: { App?: Native } }
    runtime?: {
      WindowSetTitle(title: string): void
      WindowMinimise(): void
      WindowToggleMaximise(): void
      WindowIsMaximised(): Promise<boolean>
      Quit(): void
    }
  }
}
export const bj = (ms: number) => new Date(ms + 28800000).toISOString()
export const today = (i = 0) => bj(Date.now() + 86400000 * i).slice(0, 10)
export const offsetDay = (d: string, n: number) =>
  new Date(Date.parse(d) + 86400000 * n).toISOString().slice(0, 10)
export const dateText = (d: string) =>
  (d.slice(0, 4) === today().slice(0, 4) ? '' : d.slice(0, 4) + ' 年 ') +
  Number(d.slice(5, 7)) +
  ' 月 ' +
  Number(d.slice(-2)) +
  ' 日'
export function normalize(g: WireGame, date: string): Game {
  const start = Date.parse(g.GameTimeUTC)
  return {
    ...g,
    id: g.GameID,
    a: g.AwayTeam.TeamID - 1610612700,
    b: g.HomeTeam.TeamID - 1610612700,
    date,
    start,
    time: bj(start).slice(11, 16),
    live: g.GameStatus === 2,
    done: g.GameStatus === 3,
  }
}
export async function fetchBoard(day: string): Promise<Board> {
  const api = window.go?.main?.App
  if (api) return api.Board(day)
  const res = await fetch('/api/board?date=' + day, { signal: AbortSignal.timeout(14000) })
  if (!res.ok) throw Error('board')
  return res.json()
}
export function openChannel(id: 'nba' | 'qq') {
  if (window.go?.main?.App) return window.go.main.App.OpenChannel(id)
  window.open(
    id === 'nba' ? 'https://www.nba.com/watch/' : 'https://sports.qq.com/nba/',
    '_blank',
    'noopener',
  )
}
