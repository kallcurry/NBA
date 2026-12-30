import { club } from './api'
export interface Series {
  key: string
  a: number
  b: number
  x: number
  y: number
  label: string
}
export interface Slot {
  id: number
  seed?: number
  score?: number
  label?: string
  winner?: boolean
}
export type Matchup = [Slot, Slot]
export const rounds = ['首轮', '分区半决赛', '分区决赛', '总决赛']
const pairings = [
  [1, 8],
  [4, 5],
  [3, 6],
  [2, 7],
]
const has = (s: Series, id: number) => !!id && (s.a === id || s.b === id)
function game(a: Slot, b: Slot, s?: Series): Matchup {
  if (!s) return [a, b]
  const reverse = s.b === a.id || s.a === b.id
  const ids = reverse ? [s.b, s.a] : [s.a, s.b],
    wins = reverse ? [s.y, s.x] : [s.x, s.y]
  const threshold = s.label === '附加赛' ? 1 : 4
  const entry = (sl: Slot, i: number) => ({
    id: ids[i],
    seed: sl.seed,
    score: wins[i],
    winner: wins[i] >= threshold,
  })
  return [entry(a, 0), entry(b, 1)]
}
function advance(pair: Matchup, label: string, loser = false): Slot {
  if (!pair.some((t) => t.winner)) return { id: 0, label }
  const winner = pair.find((t) => Boolean(t.winner) !== loser)!
  return { id: winner.id, seed: winner.seed }
}
export function buildBracket(series: Series[], getSeed: (west: boolean, n: number) => number) {
  const sides = [true, false].map((west) => {
    const seeded = (n: number): Slot => ({ id: getSeed(west, n), seed: n, label: '待定' })
    const local = series.filter((s) => club(s.a)?.west === west && club(s.b)?.west === west)
    const qualifiers = local.filter((s) => s.label === '附加赛')
    const qualifier = (a: Slot, b: Slot) =>
      game(
        a,
        b,
        qualifiers.find((s) => has(s, a.id) && has(s, b.id)),
      )
    const seven = qualifier(seeded(7), seeded(8)),
      nine = qualifier(seeded(9), seeded(10))
    const eight = qualifier(advance(seven, '7 / 8 负者', true), advance(nine, '9 / 10 胜者'))
    const qualified = (n: number): Slot =>
      n < 7 ? seeded(n) : { ...advance(n === 7 ? seven : eight, '附加赛'), seed: n }
    const first = pairings.map(([hi, lo]) => {
      const a = qualified(hi),
        b = qualified(lo)
      return game(
        a,
        b,
        local.find((s) => s.label === rounds[0] && (has(s, a.id) || has(s, b.id))),
      )
    })
    function next(pairs: Matchup[], level: number) {
      return Array.from({ length: pairs.length / 2 }, (_, i) => {
        const upper = pairs[i * 2],
          lower = pairs[i * 2 + 1]
        const result = local.find(
          (s) =>
            s.label === rounds[level] && upper.some((t) => has(s, t.id)) && lower.some((t) => has(s, t.id)),
        )
        return game(advance(upper, '待定'), advance(lower, '待定'), result)
      })
    }
    const semifinals = next(first, 1),
      finals = next(semifinals, 2)
    return {
      west,
      title: west ? '西部' : '东部',
      levels: [first, semifinals, finals],
      qualifiers: [seven, nine, eight],
      champ: advance(finals[0], west ? '西部冠军' : '东部冠军'),
    }
  })
  const last = series.find((s) => s.label === rounds[3])
  const final = last
    ? game({ ...sides[0].champ, id: club(last.a).west ? last.a : last.b }, sides[1].champ, last)
    : game(sides[0].champ, sides[1].champ)
  return { sides, final, champ: advance(final, '总决赛') }
}
