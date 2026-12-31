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
  await expect(p.locator('.court .seriesCard')).toHaveCount(15)
  await expect(p.locator('.wire')).toHaveCount(14)
  await p.getByRole('button', { name: '附加赛', exact: true }).click()
  await expect(p.locator('.qualifiers .seriesCard')).toHaveCount(6)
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
  await expect(p.locator('.tipoff')).toHaveText('比分已隐藏')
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

test('desktop drag strip never covers back; date and context survive nested navigation', async ({
  page: p,
}) => {
  await p.addInitScript(() =>
    Object.assign(window, { runtime: { WindowSetTitle() {}, WindowIsMaximised: async () => false } }),
  )
  await p.reload()
  await p.locator('#dateLink').click()
  await p.getByRole('button', { name: '上一年' }).click()
  await p.getByLabel('指定日期').fill('2024-02-29')
  await p.getByText('前往', { exact: true }).click()
  await expect(p.locator('#dateLink')).toHaveAttribute('title', /2024-02-29/)
  await p.getByRole('button', { name: '后一天' }).click()
  await expect(p.locator('#dateLink')).toHaveAttribute('title', /2024-03-01/)
  await p.getByRole('button', { name: '前一天' }).click()
  await p.locator('.feature').click()
  await p.locator('.duel .teamlink').first().click()
  await p.getByRole('button', { name: '返回', exact: true }).click()
  const back = p.locator('.gameBack')
  await expect(back).toBeVisible()
  await back.click({ position: { x: 23, y: 23 } })
  await expect(p.locator('#dateLink')).toHaveAttribute('title', /2024-02-29/)
  await p.locator('#dateLink').click()
  await p.getByText('回到今天', { exact: true }).click()
  await expect(p.locator('#dateLink')).toHaveAttribute('title', new RegExp(today()))
})

test('box score separates zero points, DNP and inactive; current roster is independent', async ({
  page: p,
}) => {
  const line = {
    FirstName: 'Sam',
    FamilyName: 'Guard',
    Position: 'G',
    Statistics: { Minutes: '02:16', Points: 0, ReboundsTotal: 1, FieldGoalsMade: 0, FieldGoalsAttempted: 2 },
  }
  const side = (id: number) => ({
    TeamID: 1610612700 + id,
    Score: 100,
    Players: [
      { ...line, PersonID: 11 },
      {
        ...line,
        PersonID: 12,
        FamilyName: 'Bench',
        Comment: "DNP - Coach's Decision",
        Statistics: { Minutes: '', Points: 0 },
      },
    ],
    Inactives: [{ PersonID: 13, FirstName: 'Jo', FamilyName: 'Injured' }],
  })
  await p.route('**/api/recap/*', (r) => r.fulfill({ json: { Away: side(37), Home: side(38), Final: true } }))
  await p.route('**/api/team/37', (r) =>
    r.fulfill({
      json: {
        Season: '2026-27',
        ID: 37,
        Rank: 2,
        At: new Date().toISOString(),
        Roster: [
          {
            PLAYER_ID: 20,
            PLAYER: 'Alex Example',
            NUM: '00',
            Position: 'G',
            Height: '6-5',
            Weight: '195',
            Age: 24,
            EXP: 'R',
          },
        ],
      },
    }),
  )
  await p.locator('.feature').click()
  await expect(p.locator('.pts')).toHaveText('0')
  await expect(p.locator('.reason')).toHaveText(['未登场 · 教练决定', '未激活'])
  await p.locator('.line button').first().click()
  await expect(p.locator('.shooting')).toContainText('0/2')
  await p.locator('.sides button').last().click()
  await expect(p.locator('.shooting')).toHaveCount(0)
  await p.locator('.duel .teamlink').first().click()
  await p.locator('.person').click()
  await expect(p.locator('.bio')).toContainText('新秀')
  await expect(p.locator('dialog[open]')).toContainText('#00')
  await p.getByText('收藏球员', { exact: true }).click()
  await p.keyboard.press('Escape')
  await p.keyboard.press('4')
  await expect(p.locator('.pad')).toContainText('Alex Example')
})

test('first-round winners advance along the correct conference path', async () => {
  const { buildBracket } = await import('../src/bracket')
  const seeds = teams.filter((t) => t.west).map((t) => t.id)
  const tree = buildBracket(
    [
      { a: seeds[7], b: seeds[0], x: 4, y: 2, label: '首轮', key: 'series1' },
      { a: seeds[3], b: seeds[4], x: 2, y: 3, label: '首轮', key: 'series2' },
    ],
    (w, n) => (w ? seeds[n - 1] : 0),
  )
  expect(tree.sides[0].levels[1][0].map((t) => t.id)).toEqual([seeds[7], 0])
  expect(tree.champ.id).toBe(0)
})

test('scores, comparison and both rosters coexist through navigation and a failed refresh', async ({
  page: p,
}) => {
  let offline = false
  const side = (id: number) => ({
    TeamID: 1610612700 + id,
    Score: 100,
    Statistics: { Assists: id - 10 },
    Players: [{ PersonID: id, FamilyName: 'Guard', Statistics: { Minutes: '22:12', Points: id } }],
  })
  await p.route('**/api/recap/*', (r) =>
    offline
      ? r.fulfill({ status: 503 })
      : r.fulfill({
          json: {
            Away: side(37),
            Home: side(38),
            Final: false,
            Events: Array.from({ length: 100 }, (_, i) => ({
              Period: Math.floor(i / 25) + 1,
              Clock: 'PT' + String(11 - Math.floor((i % 25) / 3)).padStart(2, '0') + 'M00S',
              PlayerName: 'Guard',
              ScoreAway: String(2 * Math.ceil((i + 1) / 2)),
              ScoreHome: String(2 * Math.floor((i + 1) / 2)),
            })),
          },
        }),
  )
  await p.locator('.feature').click()
  await expect(p.locator('.insights')).toBeInViewport()
  await p.getByRole('button', { name: '第4节', exact: true }).click()
  const check = async () => {
    await expect(p.locator('.duel strong')).toContainText(/100.*100/)
    await expect(p.locator('.momentum canvas')).toBeVisible()
    await expect(p.locator('.chips .on')).toHaveText('第4节')
    await expect(p.locator('#quarters .period')).toHaveCount(4)
    await expect(p.locator('#compare .boxRow')).toHaveCount(11)
    await expect(p.locator('#compare .boxRow').first().locator('b')).toHaveText(['100', '100'])
    await expect(p.locator('#compare .boxRow').filter({ hasText: '助攻' }).locator('b')).toHaveText([
      '27',
      '28',
    ])
    await expect(p.locator('#players .pts')).toHaveText('38')
  }
  await p.locator('[data-players]').click()
  await expect(p.locator('#players .pts')).toBeInViewport()
  await expect(p.locator('#players .pts')).toHaveText('37')
  await p.locator('.sides button').last().click()
  await p.locator('.line button').first().click()
  await check()
  await p.getByRole('button', { name: '球队对比', exact: true }).click()
  await expect(p.locator('#comparison-title')).toBeInViewport()
  offline = true
  await p.evaluate(() => window.dispatchEvent(new Event('online')))
  await expect(p.locator('.detailNotice')).toContainText('保留')
  await check()
  await p.route('**/api/board?*', (r) => r.fulfill({ json: { Date: today(), Games: [], Stale: true } }))
  await p.evaluate(() => window.dispatchEvent(new Event('online')))
  await expect(p.locator('.warn')).toBeVisible()
  await check()
  offline = false
  await p.locator('.detailNotice button').click()
  await expect(p.locator('.detailNotice')).toHaveCount(0)
  await p.locator('[data-report]').click()
  await expect(p.locator('.duel strong')).toBeInViewport()
  await check()
  await p.route('**/api/board?*', (r) =>
    r.fulfill({
      json: {
        Date: today(),
        Games: [
          {
            GameID: today().replaceAll('-', '') + '00',
            GameTimeUTC: today() + 'T00:00:00Z',
            GameStatus: 2,
            GameClock: 'PT00M31S',
            Period: 4,
            AwayTeam: { ...side(37), Score: 102 },
            HomeTeam: side(38),
          },
        ],
      },
    }),
  )
  await p.evaluate(() => window.dispatchEvent(new Event('online')))
  await expect(p.locator('.duel strong')).toContainText('102')
  await expect(p.locator('.detailNotice')).toContainText('截至 100 – 100')
  await expect(p.locator('#players .pts')).toHaveText('38')
  await expect(p.locator('#compare .boxRow').first().locator('b')).toHaveText(['100', '100'])
  await expect(p.locator('.momentum canvas')).toBeVisible()
})

test('preview follows the latest card in one Vue tick without replaying entrance', async ({ page: p }) => {
  await p.setViewportSize({ width: 1320, height: 836 })
  await p.waitForTimeout(250)
  expect(
    await p.evaluate(async () => {
      const original = document.querySelector('.bill')
      const pairs = Array.from(document.querySelectorAll('.stars'))
      for (const card of Array.from(document.querySelectorAll('.ticket')).slice(0, 5)) {
        card.dispatchEvent(new PointerEvent('pointerenter'))
        await Promise.resolve()
        if (
          !card.classList.contains('selected') ||
          original !== document.querySelector('.bill') ||
          pairs[Array.from(document.querySelectorAll('.ticket')).indexOf(card)]?.getAttribute(
            'aria-hidden',
          ) !== 'false' ||
          document.querySelector('.feature')?.getAttribute('href') !==
            card.querySelector('a')?.getAttribute('href')
        )
          return false
      }
      return true
    }),
  ).toBe(true)
})
test('older results open the correct Beijing date and back keeps the selected day', async ({ page: p }) => {
  const date = today(-18),
    id = date.replaceAll('-', '') + '00'
  await p.route('**/api/team/37', (r) =>
    r.fulfill({
      json: {
        ID: 37,
        Season: '2026-27',
        Rank: 2,
        At: new Date().toISOString(),
        LastTen: [{ Date: date, ID: id, Opponent: 38, Won: true, For: 101, Against: 99 }],
      },
    }),
  )
  await p.keyboard.press('2')
  await p.locator('.rankLine a[href="#/team/37"]').click()
  await p.locator('.lastTen a').click()
  await expect(p.locator('.duel strong')).toContainText('100')
  await expect(p).toHaveURL(new RegExp(id + '[?]date=' + date))
  await p.locator('[data-back]').click()
  await expect(p.locator('.lastTen a')).toBeInViewport()
  await expect(p.locator('#dateLink')).toHaveAttribute('title', new RegExp(today()))
  await p.locator('[data-back]').click()
  await expect(p.locator('.standings')).toBeVisible()
  await p.locator('[data-back]').click()
  await expect(p.locator('.home')).toBeVisible()
})
test('all main pages have back, media filters and privacy is reversible', async ({ page: p }) => {
  await p.route('**/api/media', (r) =>
    r.fulfill({
      json: {
        Items: ['十佳球', '集锦', '高光', '资讯'].map((Kind) => ({
          Kind,
          Title: Kind + '视频',
          Link: 'https://www.nba.com/watch/video/plays' + Kind,
        })),
      },
    }),
  )
  for (const key of ['2', '3', '4', '5']) {
    await p.keyboard.press(key)
    if (key === '5') {
      await expect(p.locator('.leadStory')).toContainText('十佳球')
      await p.getByRole('button', { name: '高光', exact: true }).click()
      await expect(p.locator('.leadStory')).toContainText('高光视频')
    }
    await p.locator('[data-back]').click()
    await expect(p.locator('.home')).toBeVisible()
  }
  await p.keyboard.press('4')
  await p.click('[data-pref=privacy]')
  await p.keyboard.press('5')
  await expect(p.locator('.quiet')).toContainText('防剧透')
  await expect(p.locator('.leadStory')).toHaveCount(0)
  await p.keyboard.press('1')
  await p.setViewportSize({ width: 960, height: 640 })
  await expect(p.locator('.revealScores')).toBeInViewport()
  await p.click('.feature')
  await p.click('.revealScores')
  await expect(p.locator('#compare')).toBeVisible()
  await p.click('[data-back]')
  await p.reload()
  await expect(p.locator('.tipoff')).toContainText('100')
})

test('top plays match unambiguous participants and open the correct side of the box score', async ({
  page: p,
}) => {
  const { related } = await import('../src/topPlayers')
  const make = (id: number, name: string) => ({
    id,
    name,
    team: 38,
    opponent: 37,
    game: '1',
    date: today(),
    points: 2,
    assists: 3,
    rebounds: 4,
  })
  expect(
    related(
      ['Kelly Oubre', 'Andre Smith', 'unknown'],
      [make(1, 'Kelly Oubre Jr.'), make(2, 'Andre Smith Jr.'), make(3, 'Andre Smith III')],
      'cover.jpg',
    ).map((v) => v.id),
  ).toEqual([1])
  const day = today(-1)
  await p.route('**/api/media', (r) =>
    r.fulfill({
      json: {
        Items: [
          {
            Kind: '十佳球',
            Title: 'Top 10 Plays - test',
            PlayDate: day,
            Tags: ['Sam Guard', 'Bench Man'],
            Link: 'https://www.nba.com/watch/video/top-10-test',
            Image: '',
          },
        ],
      },
    }),
  )
  await p.route('**/api/recap/*', (r) => {
    const side = (id: number, Players: unknown[]) => ({ TeamID: 1610612700 + id, Score: 100, Players })
    if (
      !r
        .request()
        .url()
        .endsWith(today().replaceAll('-', '') + '00')
    )
      return r.fulfill({ status: 503 })
    return r.fulfill({
      json: {
        Final: true,
        Away: side(37, [{ FirstName: 'Bench', FamilyName: 'Man', PersonID: 34, Comment: 'DNP' }]),
        Home: side(38, [
          {
            FirstName: 'Sam',
            FamilyName: 'Guard',
            PersonID: 45,
            Statistics: { Minutes: '22:10', Points: 23 },
          },
        ]),
      },
    })
  })
  await p.keyboard.press('5')
  await p.getByRole('button', { name: '十佳球', exact: true }).click()
  await expect(p.locator('.castList a')).toHaveCount(1)
  await p.locator('.castList a').click()
  await expect(p.locator('[data-person="45"] .shooting')).toBeInViewport()
  await expect(p.locator('.sides button').last()).toHaveAttribute('aria-pressed', 'true')
  await p.click('[data-back]')
  await expect(p.locator('.segments button[aria-pressed=true]')).toHaveText('十佳球')
})

test('startup loads behind the intro, receives live changes and falls back on disconnect', async ({
  page,
}) => {
  const day = today()
  const frame = (score: number, at: number) => ({
    Date: day,
    Stale: false,
    Games: [
      {
        GameID: '0022600471',
        GameStatus: 2,
        Period: 4,
        GameTimeUTC: day + 'T00:00:00Z',
        GameClock: 'PT03M12.00S',
        ObservedAt: at,
        AwayTeam: { TeamID: 1610612737, Score: score },
        HomeTeam: { TeamID: 1610612738, Score: 96 },
      },
    ],
  })
  let socket: import('@playwright/test').WebSocketRoute | undefined
  await page.routeWebSocket('ws://127.0.0.1:4173/scores', (ws) => {
    socket = ws
    ws.send(JSON.stringify(frame(95, 2)))
  })
  await page.addInitScript(
    (data) => {
      let requests = 0
      Object.assign(window, {
        go: {
          main: {
            App: {
              LiveURL: async () => 'ws://127.0.0.1:4173/scores',
              Board: async () => (++requests === 1 ? data[0] : data[1]),
            },
          },
        },
      })
    },
    [frame(93, 1), frame(100, 4)],
  )
  await page.reload({ waitUntil: 'domcontentloaded' })
  await expect(page.locator('.intro')).toBeVisible()
  await expect(page.locator('.ticket .result').first()).toHaveText('95')
  await page.locator('.intro').click({ force: true })
  await expect(page.locator('.intro')).toHaveCount(0)
  socket!.send(JSON.stringify(frame(98, 3)))
  await expect(page.locator('.ticket .result').first()).toHaveText('98')
  await expect(page.getByText(/反超/)).toBeVisible()
  socket!.send(JSON.stringify(frame(94, 1)))
  await expect(page.locator('.ticket .result').first()).toHaveText('98')
  await socket!.close()
  await expect(page.locator('.ticket .result').first()).toHaveText('100')
})

test('news stays inside Courtside, handles errors and restores focus', async ({ page: p }) => {
  const url = 'https://www.nba.com/news/fixture'
  await p.route('**/api/media', (r) =>
    r.fulfill({
      json: { Items: [{ Link: url, Title: 'Home advantage', Kind: '资讯', Date: '2026-12-30T12:00:00Z' }] },
    }),
  )
  let requests = 0
  await p.route('**/api/story?*', (r) =>
    ++requests === 1
      ? r.fulfill({ status: 503 })
      : r.fulfill({ json: 'First paragraph\n\n<script>plain text</script>' }),
  )
  await p.keyboard.press('5')
  await p.locator('.leadStory').click()
  await p.getByRole('button', { name: '重新加载', exact: true }).click()
  await expect(p.locator('dialog.reader p')).toContainText('First paragraph')
  await expect(p.locator('dialog.reader script')).toHaveCount(0)
  await p.keyboard.press('Escape')
  await expect(p.locator('dialog.reader')).toBeHidden()
  await expect(p.locator('.leadStory')).toBeVisible()
  await p.locator('.leadStory').click()
  await expect(p.locator('dialog.reader p')).toContainText('First paragraph')
  expect(requests).toBe(2)
  expect(p.context().pages()).toHaveLength(1)
})
test('either side can be replaced without losing the other game', async ({ page: p }) => {
  await p.setViewportSize({ width: 960, height: 640 })
  await p.keyboard.press('d')
  const links = () =>
    p.locator('.watchtop').evaluateAll((els) => els.map((e) => e.getAttribute('href')!.slice(-1)))
  const switcher = (name: string) => p.getByRole('button', { name, exact: true }).click()
  await expect.poll(links).toEqual(['0', '1'])
  await switcher('换左场')
  await p.locator('.swap button').nth(3).click()
  await expect.poll(links).toEqual(['3', '1'])
  await switcher('换右场')
  await p.locator('.swap button').nth(4).click()
  await expect.poll(links).toEqual(['3', '4'])
  await switcher('左侧下一场')
  await expect.poll(links).toEqual(['5', '4'])
  await switcher('右侧上一场')
  await expect.poll(links).toEqual(['5', '3'])
  await switcher('左右互换')
  await expect.poll(links).toEqual(['3', '5'])
  await p.evaluate(() => window.dispatchEvent(new Event('online')))
  await p.locator('.watchtop').first().click()
  await expect(p.locator('.page-game .duel')).toBeVisible()
  await p.locator('[data-back]').click()
  await expect.poll(links).toEqual(['3', '5'])
})

test('media previews are stable and launch the selected video once without an external tab', async ({
  page: p,
}) => {
  const Items = ['十佳球', '集锦', '高光', '资讯', '高光'].map((Kind, i) => ({
    Title: Kind + ' · ' + i,
    Kind,
    Source: 'NBA 中国',
    Image: '/court.png',
    Date: '2026-12-31T02:00:00Z',
    Link: 'https://china.nba.cn/article/261231131225990' + i,
    Duration: '03:00',
  }))
  await p.route('**/api/media', (r) => r.fulfill({ json: { Items } }))
  await p.keyboard.press('5')
  const queue = p.locator('.queue button'),
    hero = p.locator('.leadStory')
  await expect(queue).toHaveCount(3)
  await expect(p.getByRole('button', { name: 'NBA 中国', exact: true })).toHaveCount(0)
  await p.evaluate(() => {
    Object.assign(window, {
      go: {
        main: {
          App: {
            OpenClip: (v: { Link: string }) =>
              (document.body.dataset.clip = (document.body.dataset.clip || '') + v.Link),
          },
        },
      },
    })
  })
  await queue.nth(1).hover()
  await expect(hero).toContainText('高光 · 2')
  await expect(p.locator('body')).not.toHaveAttribute('data-clip')
  await hero.click()
  await expect(p.locator('body')).toHaveAttribute('data-clip', Items[2].Link)
  expect(p.context().pages().length).toBe(1)
  await p.locator('.press h1').hover()
  await expect(hero).toContainText('十佳球 · 0')
  await queue.first().focus()
  await expect(hero).toContainText('集锦 · 1')
  await p.setViewportSize({ width: 960, height: 640 })
  expect(await p.locator('.program').evaluate((el) => el.scrollWidth - el.clientWidth)).toBeLessThan(2)
})
