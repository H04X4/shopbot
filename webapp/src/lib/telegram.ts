// Thin, typed wrapper over window.Telegram.WebApp. Every call degrades
// gracefully so the Mini App also works in a regular browser during development.

type HapticImpact = 'light' | 'medium' | 'heavy' | 'rigid' | 'soft'
type HapticNotification = 'error' | 'success' | 'warning'

export interface TelegramUser {
  id: number
  first_name: string
  last_name?: string
  username?: string
  photo_url?: string
  allows_write_to_pm?: boolean
}

interface BackButton {
  show(): void
  hide(): void
  onClick(cb: () => void): void
  offClick(cb: () => void): void
}

interface WebApp {
  initData: string
  initDataUnsafe: { user?: TelegramUser; start_param?: string }
  version: string
  platform: string
  colorScheme: 'light' | 'dark'
  ready(): void
  expand(): void
  close(): void
  isVersionAtLeast(v: string): boolean
  setHeaderColor(color: string): void
  setBackgroundColor(color: string): void
  setBottomBarColor?(color: string): void
  disableVerticalSwipes?(): void
  requestFullscreen?(): void
  shareMessage?(msgId: string, cb?: (sent: boolean) => void): void
  isFullscreen?: boolean
  enableClosingConfirmation?(): void
  disableClosingConfirmation?(): void
  onEvent(event: string, cb: () => void): void
  offEvent(event: string, cb: () => void): void
  showConfirm(message: string, cb: (ok: boolean) => void): void
  showAlert(message: string, cb?: () => void): void
  requestWriteAccess?(cb: (granted: boolean) => void): void
  requestContact?(cb: (shared: boolean, result?: { responseUnsafe?: { contact?: { phone_number?: string } } }) => void): void
  openTelegramLink(url: string): void
  openLink(url: string): void
  BackButton: BackButton
  HapticFeedback: {
    impactOccurred(style: HapticImpact): void
    notificationOccurred(type: HapticNotification): void
    selectionChanged(): void
  }
}

declare global {
  interface Window {
    Telegram?: { WebApp?: WebApp }
  }
}

const tg: WebApp | undefined = window.Telegram?.WebApp

/** True when the page runs inside Telegram with signed launch data. */
export const isTelegram = Boolean(tg?.initData)

export const initData = tg?.initData ?? ''

export const user: TelegramUser | undefined = tg?.initDataUnsafe?.user

const atLeast = (v: string) => Boolean(tg?.isVersionAtLeast?.(v))

export type Theme = 'light' | 'dark'

function systemTheme(): Theme {
  return window.matchMedia?.('(prefers-color-scheme: dark)').matches ? 'dark' : 'light'
}

export function currentTheme(): Theme {
  return isTelegram && tg ? tg.colorScheme : systemTheme()
}

const chrome: Record<Theme, string> = { light: '#f2f2f7', dark: '#000000' }

function applyTheme() {
  const theme = currentTheme()
  document.documentElement.dataset.theme = theme
  if (!tg || !isTelegram) return
  try {
    if (atLeast('6.1')) {
      tg.setHeaderColor(chrome[theme])
      tg.setBackgroundColor(chrome[theme])
    }
    if (atLeast('7.10')) tg.setBottomBarColor?.(chrome[theme])
  } catch {
    /* older clients */
  }
}

/** Call once on start-up. */
export function initTelegram() {
  applyTheme()
  if (tg && isTelegram) {
    tg.ready()
    tg.expand()
    if (atLeast('7.7')) tg.disableVerticalSwipes?.()
    // Phones: open edge-to-edge like a native app (Bot API 8.0+).
    if (atLeast('8.0') && (tg.platform === 'ios' || tg.platform === 'android')) {
      try {
        tg.requestFullscreen?.()
      } catch {
        /* fullscreen is optional */
      }
    }
    tg.onEvent('themeChanged', applyTheme)
  } else {
    window.matchMedia?.('(prefers-color-scheme: dark)').addEventListener?.('change', applyTheme)
  }
}

export const haptic = {
  impact(style: HapticImpact = 'light') {
    if (atLeast('6.1')) tg?.HapticFeedback.impactOccurred(style)
  },
  notify(type: HapticNotification) {
    if (atLeast('6.1')) tg?.HapticFeedback.notificationOccurred(type)
  },
  select() {
    if (atLeast('6.1')) tg?.HapticFeedback.selectionChanged()
  },
}

/** Shows Telegram's native back button while `handler` is set. */
export function setBackButton(handler: (() => void) | null): () => void {
  if (!tg || !atLeast('6.1')) return () => {}
  if (!handler) {
    tg.BackButton.hide()
    return () => {}
  }
  tg.BackButton.onClick(handler)
  tg.BackButton.show()
  return () => {
    tg.BackButton.offClick(handler)
  }
}

export function hideBackButton() {
  if (tg && atLeast('6.1')) tg.BackButton.hide()
}

export function confirm(message: string): Promise<boolean> {
  if (tg && isTelegram && atLeast('6.2')) {
    return new Promise((resolve) => tg.showConfirm(message, resolve))
  }
  return Promise.resolve(window.confirm(message))
}

/** Asks permission for the bot to message the user (needed for order notifications). */
export function ensureWriteAccess(): Promise<boolean> {
  if (!tg || !isTelegram || user?.allows_write_to_pm || !atLeast('6.9') || !tg.requestWriteAccess) {
    return Promise.resolve(true)
  }
  return new Promise((resolve) => tg.requestWriteAccess!(resolve))
}

/** Opens a t.me link inside Telegram (or a new tab in a browser). */
export function openTelegramLink(url: string) {
  if (tg && isTelegram) tg.openTelegramLink(url)
  else window.open(url, '_blank', 'noopener')
}

/** Launch parameter of a t.me/bot?startapp=... link. */
export const startParam: string | undefined = tg?.initDataUnsafe?.start_param

export type ShareOutcome = 'sent' | 'cancelled' | 'unsupported'

/** Opens Telegram's "choose a chat" dialog for a message prepared by the bot. */
export function shareMessage(preparedId: string): Promise<ShareOutcome> {
  if (!tg || !isTelegram || !atLeast('8.0') || !tg.shareMessage) return Promise.resolve('unsupported')
  return new Promise((resolve) => {
    try {
      tg.shareMessage!(preparedId, (sent) => resolve(sent ? 'sent' : 'cancelled'))
    } catch {
      resolve('unsupported')
    }
  })
}

/** Shares a plain link: Telegram's share sheet, the system sheet or the clipboard. */
export async function shareLink(url: string, text: string): Promise<'shared' | 'copied'> {
  if (tg && isTelegram) {
    tg.openTelegramLink(`https://t.me/share/url?url=${encodeURIComponent(url)}&text=${encodeURIComponent(text)}`)
    return 'shared'
  }
  if (navigator.share) {
    try {
      await navigator.share({ title: text, text, url })
      return 'shared'
    } catch {
      /* cancelled → copy instead */
    }
  }
  await navigator.clipboard?.writeText(url)
  return 'copied'
}

/** Opens an external website (outside Telegram's in-app links). */
export function openExternal(url: string) {
  if (tg && isTelegram) tg.openLink(url)
  else window.open(url, '_blank', 'noopener')
}

/** Closes the Mini App and returns the user to the chat with the bot. */
export function closeApp() {
  if (tg && isTelegram) tg.close()
}

/** Asks Telegram to confirm closing while a checkout is in progress. */
export function setClosingConfirmation(on: boolean) {
  if (!tg || !atLeast('6.2')) return
  if (on) tg.enableClosingConfirmation?.()
  else tg.disableClosingConfirmation?.()
}

/** Telegram can share the user's phone number (Bot API 6.9+). */
export const canRequestPhone = Boolean(tg?.requestContact) && atLeast('6.9')

/**
 * Asks the user to share their phone number. Resolves with the number,
 * "" when it was shared but the client does not pass it back, or null when
 * the user declined.
 */
export function requestPhone(): Promise<string | null> {
  return new Promise((resolve) => {
    if (!canRequestPhone || !tg?.requestContact) return resolve(null)
    tg.requestContact((shared, result) => resolve(shared ? (result?.responseUnsafe?.contact?.phone_number ?? '') : null))
  })
}
