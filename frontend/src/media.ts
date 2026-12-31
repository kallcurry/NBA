import { shallowRef } from 'vue'
import { bj } from './api'
export interface Story {
  Source?: string
  Alternative?: string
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
export const reading = shallowRef<Story>()
const articles = new Map<string, string>()
export async function read(link: string) {
  const cached = articles.get(link)
  if (cached) return cached
  const native = window.go?.main?.App
  const text: string = native
    ? await native.ReadStory(link)
    : await (
        await fetch('/api/story?link=' + encodeURIComponent(link), { signal: AbortSignal.timeout(10000) })
      ).json()
  if (!text?.trim()) throw Error()
  if (articles.size >= 32) articles.clear()
  articles.set(link, text)
  return text
}
export async function openStory(v: Story) {
  const domestic =
    v.Link === 'https://china.nba.cn/videos' ||
    /^https:\/\/china\.nba\.cn\/article\/[0-9]{16}$/.test(v.Link) ||
    /^https:\/\/v\.qq\.com\/x\/page\/[A-Za-z0-9]{11}\.html$/.test(v.Link)
  if (!domestic && !/^https:\/\/www\.nba\.com\/(news|watch\/video)\/[a-zA-Z0-9_-]+\/?$/.test(v.Link)) return
  if ((domestic || v.Link.includes('/watch/video/')) && window.go?.main?.App) {
    try {
      const app = window.go.main.App
      if (app.OpenClip) await app.OpenClip(v)
      else await app.OpenStory(v.Link)
      return
    } catch {}
  }
  reading.value = v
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
