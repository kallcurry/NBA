import { test, expect } from '@playwright/test'
import { clockText, running, moment, winner } from '../src/live'
import type { Game } from '../src/api'
import type { Recap } from '../src/recap'
test('clock bounds, stoppages, overtime and verified buzzer beater', () => {
  const g = {
    live: true,
    Period: 4,
    a: 37,
    b: 38,
    GameClock: 'PT00M12.00S',
    AwayTeam: { Score: 101 },
    HomeTeam: { Score: 100 },
  } as Game
  expect(running({ ...g, GameClock: '00:13' }, g)).toBe(true)
  expect(running({ ...g, GameClock: '00:13' }, { ...g, GameStatusText: 'Timeout' })).toBe(false)
  expect(running(g, g)).toBe(false)
  expect(clockText(g, 0, 1000)).toBe('≈00:11')
  expect(clockText(g, 0, 30000)).toBe('≈00:08')
  expect(clockText({ ...g, GameClock: '00:03' }, 0, 3000)).toBe('00:03')
  expect(moment(g, { ...g, Period: 5 }, 1)).toContain('加时')
  const r = {
    Final: true,
    Events: [
      { ScoreAway: '98', ScoreHome: '100' },
      { ScoreAway: '101', ScoreHome: '100', Period: 4, Clock: 'PT00M00.00S' },
    ],
  } as Recap
  expect(winner({ ...g, done: true }, r)).toContain('绝杀')
  expect(winner({ ...g, done: true, HomeTeam: { ...g.HomeTeam, Score: 99 } }, r)).toBe('')
})
