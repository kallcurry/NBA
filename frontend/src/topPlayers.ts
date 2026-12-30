import { fetchBoard, normalize, offsetDay, type Game } from './api'
import { recap, type Recap } from './recap'
import type { Story } from './media'

export type Appearance = {
  id: number
  name: string
  team: number
  opponent: number
  game: string
  date: string
  points: number | null
  assists: number | null
  rebounds: number | null
}
const key = (s: string) =>
  s
    .normalize('NFD')
    .replace(/\p{M}/gu, '')
    .toLowerCase()
    .replace(/[^a-z0-9]/g, '')
const short = (s: string) => key(s.replace(/\s+(jr\.?|sr\.?|ii|iii|iv)$/i, ''))
// Official tags sometimes use a shorter first name or a different spelling.
// Only allow known aliases when the actual game record carries the same NBA ID.
const aliases: Record<string, number> = { stephcastle: 1642264, scottiepippenjr: 1630590 }
export function coverPlayer(lines: Appearance[], image: string) {
  const file = key(image.split('/').pop() || '')
  const hits = lines.filter((p) => short(p.name).length > 4 && file.includes(short(p.name)))
  return hits.length === 1 ? hits[0] : undefined
}
export function related(tags: string[], lines: Appearance[], image: string) {
  const chosen = new Map<number, Appearance>()
  for (const t of tags) {
    const exact = lines.filter((p) => key(p.name) === key(t))
    const matches = exact.length
      ? exact
      : lines.filter((p) => short(p.name) === short(t) || aliases[key(t)] === p.id)
    if (matches.length === 1) chosen.set(matches[0].id, matches[0])
  }
  // Put a matching cover name first. The official tags are not play rankings.
  const featured = coverPlayer([...chosen.values()], image)
  const cover = (p: Appearance) => Number(featured?.id === p.id)
  return [...chosen.values()].sort((a, b) => cover(b) - cover(a) || a.name.localeCompare(b.name))
}
function box(game: Game, r: Recap) {
  const lines: Appearance[] = []
  for (const side of [r.Away, r.Home])
    for (const p of side.Players || []) {
      const st = p.Statistics
      if (!st?.Minutes?.trim() || /^(DNP|DND|NWT|INACTIVE)/i.test(p.Comment || '')) continue
      const team = side.TeamID - 1610612700
      lines.push({
        id: p.PersonID,
        name: [p.FirstName, p.FamilyName].filter(Boolean).join(' '),
        team,
        opponent: team === game.a ? game.b : game.a,
        game: game.id,
        date: game.date,
        points: st.Points ?? null,
        assists: st.Assists ?? null,
        rebounds: st.ReboundsTotal ?? null,
      })
    }
  return lines
}
const eastern = new Intl.DateTimeFormat('sv-SE', {
  timeZone: 'America/New_York',
  year: 'numeric',
  month: '2-digit',
  day: '2-digit',
})
const cache = new Map<string, Appearance[]>()
export async function loadPlayers(story: Story, active: () => boolean, update: (rows: Appearance[]) => void) {
  const day = story.PlayDate
  if (!day || !story.Tags?.length) return false
  const saved = cache.get(story.Link)
  if (saved) {
    update(saved)
    return true
  }
  const games = new Map<string, Game>()
  const lines: Appearance[] = []
  let complete = true
  await Promise.all(
    [day, offsetDay(day, 1)].map(async (d) => {
      try {
        const b = await fetchBoard(d)
        if (b.Stale) complete = false
        for (const raw of b.Games) {
          const g = normalize(raw, d)
          if (g.done && eastern.format(g.start) === day) games.set(g.id, g)
        }
      } catch {
        complete = false
      }
    }),
  )
  const queue = [...games.values()]
  async function worker() {
    while (active() && queue.length) {
      const game = queue.shift()!
      try {
        const r = await recap(game)
        if (!r.Final || r.Away.Score !== game.AwayTeam.Score || r.Home.Score !== game.HomeTeam.Score) {
          complete = false
          continue
        }
        if (!r.Away.Players?.length || !r.Home.Players?.length) complete = false
        lines.push(...box(game, r))
        if (active()) update(related(story.Tags!, lines, story.Image || ''))
      } catch {
        complete = false
      }
    }
  }
  await Promise.all([worker(), worker()])
  if (active() && complete && lines.length) {
    cache.clear()
    cache.set(story.Link, related(story.Tags, lines, story.Image || ''))
  }
  return complete && lines.length > 0
}
