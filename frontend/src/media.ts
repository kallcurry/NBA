import { bj } from './api'
export interface Story {
  PlayDate?: string
  Tags?: string[] | null
  Title: string
  Link: string
  Image: string
  Kind: string
  Duration: string
  Date: string
}
export interface Magazine {
  Items: Story[]
  Stale: boolean
  At: string
}
export async function magazine(): Promise<Magazine> {
  const native = window.go?.main?.App
  if (native) return native.Magazine()
  const res = await fetch('/api/media', { signal: AbortSignal.timeout(13000) })
  if (!res.ok) throw Error('media')
  return res.json()
}
export function openStory(v: Story) {
  if (!/^https:\/\/www\.nba\.com\/(news|watch\/video)\/[a-zA-Z0-9_-]+\/?$/.test(v.Link)) return
  const native = window.go?.main?.App
  if (native) return native.OpenStory(v.Link)
  window.open(v.Link, '_blank', 'noopener,noreferrer')
}
export function stamp(v: Story) {
  const ms = Date.parse(v.Date)
  return Number.isFinite(ms) ? bj(ms).slice(5, 16).replace('T', ' ') : ''
}
export function headline(v: Story) {
  if (v.Kind === '十佳球' && /^Top 10 Plays - /i.test(v.Title)) return '每日十佳球'
  return v.Title.replace(/^Game Recap: /, '').replace(/ \(\w+\. ?\d+\)$/, '')
}
export function artwork(v: Story) {
  return v.Image.replace('https://cdn.nba.com/manage/', '/artwork/')
}
