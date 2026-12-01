import { useEffect, useRef, useState, type ReactNode, type PointerEvent } from 'react'
import { createPortal } from 'react-dom'
import s from './Sheet.module.css'

interface Props {
  open: boolean
  onClose(): void
  children: ReactNode
  label?: string
}

const CLOSE_DISTANCE = 110

/** iOS-style bottom sheet with drag-to-dismiss. */
export function Sheet({ open, onClose, children, label }: Props) {
  const [mounted, setMounted] = useState(open)
  const [visible, setVisible] = useState(false)
  const [drag, setDrag] = useState(0)
  const start = useRef<{ y: number; t: number } | null>(null)
  const contentRef = useRef<HTMLDivElement>(null)

  useEffect(() => {
    if (open) {
      setMounted(true)
      setDrag(0)
      const raf = requestAnimationFrame(() => requestAnimationFrame(() => setVisible(true)))
      return () => cancelAnimationFrame(raf)
    }
    setVisible(false)
    const t = window.setTimeout(() => setMounted(false), 420)
    return () => window.clearTimeout(t)
  }, [open])

  useEffect(() => {
    if (!mounted) return
    const prev = document.body.style.overflow
    document.body.style.overflow = 'hidden'
    return () => {
      document.body.style.overflow = prev
    }
  }, [mounted])

  if (!mounted) return null

  const onPointerDown = (e: PointerEvent) => {
    if ((contentRef.current?.scrollTop ?? 0) > 0) return
    if ((e.target as HTMLElement).closest('button, input, textarea, a, [data-no-drag]')) return
    start.current = { y: e.clientY, t: performance.now() }
  }
  const onPointerMove = (e: PointerEvent) => {
    if (!start.current) return
    setDrag(Math.max(0, e.clientY - start.current.y))
  }
  const onPointerUp = (e: PointerEvent) => {
    if (!start.current) return
    const dy = e.clientY - start.current.y
    const velocity = dy / (performance.now() - start.current.t)
    start.current = null
    if (dy > CLOSE_DISTANCE || velocity > 0.6) onClose()
    else setDrag(0)
  }

  return createPortal(
    <div className={`${s.root} ${visible ? s.visible : ''} ${drag ? s.dragging : ''}`}>
      <div className={s.backdrop} onClick={onClose} />
      <div
        className={s.sheet}
        role="dialog"
        aria-modal="true"
        aria-label={label}
        style={visible && drag ? { transform: `translateY(${drag}px)` } : undefined}
        onPointerDown={onPointerDown}
        onPointerMove={onPointerMove}
        onPointerUp={onPointerUp}
        onPointerCancel={onPointerUp}
      >
        <div className={s.grabber} />
        <div ref={contentRef} className={s.content}>
          {children}
        </div>
      </div>
    </div>,
    document.body,
  )
}
