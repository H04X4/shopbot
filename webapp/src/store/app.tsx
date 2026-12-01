import { createContext, useContext, useEffect, useState, type ReactNode } from 'react'
import { api } from '../api/client'
import type { AppConfig, Me } from '../api/types'

interface AppState {
  me: Me | null
  config: AppConfig
}

const defaults: AppConfig = {
  shop_name: import.meta.env.VITE_SHOP_NAME || 'Магазин',
  payment_minutes: Number(import.meta.env.VITE_PAYMENT_MINUTES ?? 15),
}

const AppContext = createContext<AppState>({ me: null, config: defaults })

/** Loads who the user is (and whether they are an admin) plus shop settings. */
export function AppProvider({ children }: { children: ReactNode }) {
  const [state, setState] = useState<AppState>({ me: null, config: defaults })

  useEffect(() => {
    api.config().then(
      (config) => setState((s) => ({ ...s, config: { ...defaults, ...config } })),
      () => {},
    )
    api.me().then(
      (me) => setState((s) => ({ ...s, me })),
      () => {},
    )
  }, [])

  return <AppContext.Provider value={state}>{children}</AppContext.Provider>
}

export function useApp() {
  return useContext(AppContext)
}
