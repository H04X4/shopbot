import { useEffect, useSyncExternalStore } from 'react'
import { ApiError, api } from '../api/client'
import type { Delivery, Profile } from '../api/types'

/** The customer's delivery data, shared by the profile tab and the cart. */
interface ProfileState {
  profile: Profile | null
  loading: boolean
  error?: string
}

let state: ProfileState = { profile: null, loading: false }
let requested = false
const listeners = new Set<() => void>()

function set(patch: Partial<ProfileState>) {
  state = { ...state, ...patch }
  listeners.forEach((l) => l())
}

export async function reloadProfile() {
  requested = true
  set({ loading: true })
  try {
    set({ profile: await api.profile(), loading: false, error: undefined })
  } catch (e) {
    set({ loading: false, error: e instanceof ApiError ? e.message : 'Не удалось загрузить профиль' })
  }
}

/** Saves the data; throws ApiError with a message for the customer. */
export async function saveProfile(d: Delivery): Promise<Profile> {
  const profile = await api.saveProfile(d)
  set({ profile, error: undefined })
  return profile
}

export function useProfile() {
  const st = useSyncExternalStore(
    (l) => {
      listeners.add(l)
      return () => listeners.delete(l)
    },
    () => state,
  )
  useEffect(() => {
    if (!requested) void reloadProfile()
  }, [])
  return st
}
