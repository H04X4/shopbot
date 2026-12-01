import { createContext, useCallback, useContext, useRef, useState, type ReactNode } from 'react'
import { createPortal } from 'react-dom'
import { IconCheck, IconExclamation } from './Icons'
import s from './Toast.module.css'

type Tone = 'default' | 'success' | 'error'

interface ToastState {
  id: number
  text: string
  tone: Tone
}

const ToastContext = createContext<(text: string, tone?: Tone) => void>(() => {})

export function ToastProvider({ children }: { children: ReactNode }) {
  const [toast, setToast] = useState<ToastState | null>(null)
  const timer = useRef<number | undefined>(undefined)

  const show = useCallback((text: string, tone: Tone = 'default') => {
    window.clearTimeout(timer.current)
    setToast({ id: Date.now(), text, tone })
    timer.current = window.setTimeout(() => setToast(null), tone === 'error' ? 4200 : 2400)
  }, [])

  return (
    <ToastContext.Provider value={show}>
      {children}
      {toast &&
        createPortal(
          <div key={toast.id} className={`${s.toast} ${s[toast.tone]}`} role="status" onClick={() => setToast(null)}>
            {toast.tone === 'success' && (
              <span className={s.icon}>
                <IconCheck size={14} strokeWidth={3} />
              </span>
            )}
            {toast.tone === 'error' && (
              <span className={s.icon}>
                <IconExclamation size={14} strokeWidth={3} />
              </span>
            )}
            <span>{toast.text}</span>
          </div>,
          document.body,
        )}
    </ToastContext.Provider>
  )
}

export function useToast() {
  return useContext(ToastContext)
}
