import { useCallback, useEffect, useRef, useState } from 'react'

interface AsyncState<T> {
  data?: T
  error?: Error
  loading: boolean
}

interface Options {
  /** Re-fetch silently every N ms while the page is visible. */
  interval?: number
}

/**
 * Minimal data fetching hook: keeps the previous data while new deps load
 * (no skeleton flashes on filter changes) and supports silent polling.
 */
export function useAsync<T>(fn: () => Promise<T>, deps: unknown[], opts: Options = {}) {
  const [state, setState] = useState<AsyncState<T>>({ loading: true })
  const [tick, setTick] = useState(0)
  const fnRef = useRef(fn)
  fnRef.current = fn

  const reload = useCallback(() => setTick((t) => t + 1), [])

  useEffect(() => {
    let alive = true
    const run = (silent: boolean) => {
      if (!silent) setState((s) => ({ ...s, loading: true }))
      fnRef.current().then(
        (data) => alive && setState({ data, loading: false }),
        (error: Error) => alive && setState((s) => ({ ...s, error, loading: false })),
      )
    }
    run(false)

    let timer: number | undefined
    if (opts.interval) {
      timer = window.setInterval(() => {
        if (document.visibilityState === 'visible') run(true)
      }, opts.interval)
    }
    return () => {
      alive = false
      window.clearInterval(timer)
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [...deps, tick, opts.interval])

  return { ...state, reload, setData: (data: T) => setState({ data, loading: false }) }
}
