import { useSyncExternalStore } from 'react'
import { ApiError, api } from '../../api/client'
import type { ImportItem, ImportResult, ImportSource } from '../../api/types'

/**
 * State of the import screens. It lives outside the components, so opening a
 * product and coming back keeps the store, section, search, page, scroll and
 * the picked products, and a bulk import keeps running between screens.
 */

/** A product picked for adding to the catalog. */
export interface Picked extends Pick<ImportItem, 'id' | 'name' | 'image' | 'price' | 'old_price'> {
  source: string
}

export interface BulkJob {
  total: number
  done: number
  added: number
  skipped: number // were already in the catalog
  failed: { name: string; error: string }[]
  running: boolean
}

interface ImportState {
  source: string
  category: Record<string, string> // per store
  query: string
  page: number
  scroll: number // restored when coming back from a product
  selecting: boolean
  picked: Picked[]
  job: BulkJob | null
}

let state: ImportState = {
  source: 'mvideo',
  category: {},
  query: '',
  page: 0,
  scroll: 0,
  selecting: false,
  picked: [],
  job: null,
}
const listeners = new Set<() => void>()

export function setImport(patch: Partial<ImportState> | ((s: ImportState) => Partial<ImportState>)) {
  state = { ...state, ...(typeof patch === 'function' ? patch(state) : patch) }
  listeners.forEach((l) => l())
}

export function useImport(): ImportState {
  return useSyncExternalStore(
    (l) => {
      listeners.add(l)
      return () => listeners.delete(l)
    },
    () => state,
  )
}

// ---- stores and search results ----

let sources: ImportSource[] = []
export const rememberSources = (list: ImportSource[]) => void (sources = list)
export const sourceTitle = (id: string) => sources.find((x) => x.id === id)?.title ?? id

/** Search results by request, shown at once when coming back to the list. */
const results = new Map<string, ImportResult>()
export const resultKey = (source: string, category: string, q: string, page: number) => [source, category, q, page].join('|')
export const cachedResult = (key: string) => results.get(key)
export const cacheResult = (key: string, r: ImportResult) => void results.set(key, r)
/** Results show "В каталоге" marks, so they are refreshed after adding. */
export const forgetResults = () => results.clear()

// ---- selection ----

export const pickKey = (p: { source: string; id: string }) => `${p.source}:${p.id}`

export function togglePick(item: Picked) {
  setImport((s) => {
    const k = pickKey(item)
    const has = s.picked.some((p) => pickKey(p) === k)
    return { picked: has ? s.picked.filter((p) => pickKey(p) !== k) : [...s.picked, item] }
  })
}

export function pickAll(items: Picked[]) {
  setImport((s) => {
    const have = new Set(s.picked.map(pickKey))
    return { picked: [...s.picked, ...items.filter((p) => !have.has(pickKey(p)))] }
  })
}

export const unpick = (item: Picked) => setImport((s) => ({ picked: s.picked.filter((p) => pickKey(p) !== pickKey(item)) }))

// ---- prices ----

export const MARKUPS = ['-10', '-5', '0', '5', '10', '15', '20'] as const
export type Markup = (typeof MARKUPS)[number]

export const markupLabel = (m: Markup) => (m === '0' ? 'Как там' : Number(m) > 0 ? `+${m}%` : `−${m.slice(1)}%`)

/** Store price changed by percent, rounded to rubles (same rule as the server). */
export const withMarkup = (kopecks: number, percent: number) =>
  kopecks > 0 ? Math.round((kopecks * (100 + percent)) / 10000) * 100 : 0

// ---- bulk import ----

/** Adds the products one by one; the server takes fresh store prices. */
export async function runBulk(items: Picked[], categoryId: number, markup: number) {
  if (state.job?.running || !items.length) return
  const job: BulkJob = { total: items.length, done: 0, added: 0, skipped: 0, failed: [], running: true }
  setImport({ job: { ...job }, selecting: false })

  for (const it of items) {
    try {
      await api.admin.importProduct(it.source, it.id, { category_id: categoryId, markup })
      job.added++
      unpick(it)
    } catch (e) {
      if (e instanceof ApiError && e.code === 'already_added') {
        job.skipped++
        unpick(it)
      } else {
        job.failed.push({ name: it.name, error: e instanceof Error ? e.message : 'Не удалось добавить' })
      }
    }
    job.done++
    setImport({ job: { ...job, failed: [...job.failed] } })
  }
  forgetResults()
  setImport({ job: { ...job, failed: [...job.failed], running: false } })
}
