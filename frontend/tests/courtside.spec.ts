import { test, expect } from '@playwright/test'
import { teams } from '../src/teams'
import { today } from '../src/api'
test.beforeEach(async ({ page }) => {
  await page.route('**/api/board?*', (route) => {
    const d = new URL(route.request().url()).searchParams.get('date')!,
      done = d <= today()
    const side = (id: number) => ({
      TeamID: 1610612700 + id,
      Score: 100,
      Periods: [25, 25, 25, 25].map((Score) => ({ Score })),
      TeamLeader: { Name: 'Player ' + id, PersonID: id, Points: '23', Rebounds: '9' },
      MarqueePlayer: '',
    })
    return route.fulfill({
      json: {
        Games: Array.from({ length: 9 }, (_, i) => ({
          GameID: d.replaceAll('-', '') + '0' + i,
          GameTimeUTC: d + 'T0' + i + ':00:00Z',
          GameStatus: done ? 3 : 1,
          Period: 4,
          AwayTeam: side(37 + i * 2),
          HomeTeam: side(38 + i * 2),
        })),
        Date: d,
        Stale: false,
      },
    })
  })
  await page.route('**/api/team/*', (route) => {
    const id = Number(route.request().url().split('/').at(-1)),
      rank = teams.filter((t) => t.west === teams[id - 37].west && t.id <= id).length
    return route.fulfill({
      json: {
        ID: id,
        Rank: rank,
        Season: '2026-27',
        Wins: 30 - rank,
        Losses: rank,
        Points: 112.6,
        Allowed: 100,
        At: new Date().toISOString(),
      },
    })
  })
  await page.route('**/api/recap/*', (r) => r.fulfill({ status: 503 }))
  await page.goto('/')
  await expect(page.locator('.ticket')).toHaveCount(9)
})
test('responsive layout, previews and in-app recap', async ({ page: p }) => {
  for (const [width, height] of [
    [960, 640],
    [1150, 740],
    [1320, 836],
    [1920, 1080],
    [3840, 2160],
    [1320, 836],
  ]) {
    await p.setViewportSize({ width, height })
    await p.waitForTimeout(450)
    await expect
      .poll(() =>
        p.evaluate(() => {
          const el = document.querySelector('.fixtureList')!,
            card = el.querySelector('.selected')!.getBoundingClientRect(),
            r = el.getBoundingClientRect()
          return (
            card.left >= r.left - 2 &&
            card.right <= r.right + 2 &&
            r.bottom <= innerHeight &&
            r.bottom > innerHeight * 0.91 &&
            ![...document.querySelectorAll('.ticket .side,.gameLink')].some(
              (e) => e.scrollWidth > e.clientWidth + 2,
            )
          )
        }),
      )
      .toBe(true)
  }
  await p.locator('.ticket').first().hover()
  await expect(p.locator('.feature')).toContainText('老鹰')
  await p.locator('.ticket').first().click()
  await p.locator('[data-report]').click()
  await expect(p.locator('canvas')).toBeVisible()
  await expect(p.getByText('节末分差', { exact: true })).toBeVisible()
  await expect(p.locator('.period')).toHaveCount(4)
  await p.keyboard.press('Escape')
  await expect(p.locator('.home')).toBeVisible()
  await p.keyboard.press('d')
  await expect(p.locator('.watch')).toHaveCount(2)
  await p.locator('.swap button').last().click()
  await expect(p.locator('.swap button').last()).toHaveAttribute('aria-pressed', 'true')
})
test('standings, team profile, play-in, follow, player, reminder and privacy', async ({ page: p }) => {
  await p.keyboard.press('2')
  await expect(p.locator('.star')).toHaveCount(30)
  await expect(p.locator('.pending')).toHaveCount(0)
  await expect(p.locator('.search')).toHaveCount(0)
  await p.locator('[data-fav="41"]').click()
  await p.locator('.rankLine .teamlink').first().click()
  await expect(p.locator('.averages')).toContainText('112.6')
  await p.keyboard.press('2')
  await p.getByText('季后赛', { exact: true }).click()
  await expect(p.locator('.matchup')).toHaveCount(12)
  await expect(p.locator('.projection')).toContainText('推演')
  await p.keyboard.press('3')
  await p.locator('.statrow').first().click()
  await p.getByText('收藏', { exact: true }).click()
  await p.keyboard.press('1')
  await p.locator('.filters label').last().click()
  await expect(p.locator('.ticket')).toHaveCount(1)
  await p.locator('#dateLink').click()
  await p.locator('[data-day="' + today(1) + '"]').click()
  await p.locator('.book').first().click()
  await p.keyboard.press('4')
  await expect(p.locator('.pad')).toContainText('公牛')
  await expect(p.locator('.pad')).toContainText('Player')
  await expect(p.locator('[data-book]')).toBeVisible()
  await p.locator('[data-pref=privacy]').click()
  await p.locator('[data-pref=calm]').click()
  await p.reload()
  await expect(p.locator('[data-pref=calm]')).toHaveAttribute('aria-checked', 'true')
  await p.keyboard.press('1')
  await expect(p.locator('.tipoff')).toHaveText('—')
})

test('live games lead, ties sort by tipoff and manual preview survives a refresh', async ({ page: p }) => {
  const fixture = [
    { id: 4, hour: 6, live: true },
    { id: 1, hour: 0, live: false },
    { id: 3, hour: 4, live: true },
    { id: 2, hour: 3, live: false },
  ]
  await p.route('**/api/board?*', (r) =>
    r.fulfill({
      json: {
        Date: today(),
        Games: fixture.map(({ id, hour, live }) => ({
          GameID: String(id),
          GameTimeUTC: today() + 'T0' + hour + ':00:00Z',
          GameStatus: live ? 2 : 3,
          Period: 2,
          GameClock: 'PT05M10S',
          AwayTeam: { TeamID: 1610612737 + id, Score: 30 + id },
          HomeTeam: { TeamID: 1610612745, Score: 22 },
        })),
      },
    }),
  )
  await p.reload()
  await expect(p.locator('.ticket')).toHaveCount(4)
  const links = () =>
    p.locator('.gameLink').evaluateAll((items) => items.map((a) => a.getAttribute('href')?.split('/').pop()))
  expect(await links()).toEqual(['3', '4', '1', '2'])
  await expect(p.locator('.feature')).toHaveAttribute('href', /game\/3$/)
  await p.locator('.ticket').last().hover()
  await expect(p.locator('.feature')).toHaveAttribute('href', /game\/2$/)
  fixture[1].live = true
  await p.locator('#sync').click()
  await expect.poll(links).toEqual(['1', '3', '4', '2'])
  await expect(p.locator('.feature')).toHaveAttribute('href', /game\/2$/)
})

test('counts ties and changes through a tie, including overtime', async () => {
  const { analyze, duration } = await import('../src/recap')
  const { changes, ties, best, leadA, leadB, plays } = analyze(
    [
      [2, 0],
      [2, 2],
      [2, 5],
      [4, 5],
      [6, 5],
    ].map(([a, b], i) => ({
      Period: i === 4 ? 5 : 4,
      Clock: i === 4 ? 'PT04M57.00S' : 'PT00M01.00S',
      ScoreHome: String(b),
      ScoreAway: String(a),
      PlayerName: 'Guard',
    })),
  )
  expect([changes, ties, best, leadA, leadB]).toEqual([2, 1, -5, 2, 3])
  expect(plays.at(-1)?.seconds).toBe(duration(4) + 3)
})
