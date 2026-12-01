import { useEffect, useRef, useState, type ReactNode } from 'react'
import { IconChevronLeft } from './Icons'
import s from './PageHeader.module.css'

interface Props {
  title: string
  subtitle?: ReactNode
  trailing?: ReactNode
  onBack?: () => void
  backLabel?: string
}

/** iOS navigation: a large title that collapses into a blurred bar on scroll. */
export function PageHeader({ title, subtitle, trailing, onBack, backLabel = 'Назад' }: Props) {
  const sentinel = useRef<HTMLDivElement>(null)
  const [compact, setCompact] = useState(false)

  useEffect(() => {
    const el = sentinel.current
    if (!el) return
    const io = new IntersectionObserver(([entry]) => setCompact(!entry.isIntersecting), {
      rootMargin: '-52px 0px 0px 0px',
    })
    io.observe(el)
    return () => io.disconnect()
  }, [])

  return (
    <>
      <div className={s.bar} data-compact={compact}>
        <div className={s.side}>
          {onBack && (
            <button type="button" className={s.back} onClick={onBack}>
              <IconChevronLeft size={22} strokeWidth={2.4} />
              <span>{backLabel}</span>
            </button>
          )}
        </div>
        <div className={s.barTitle} aria-hidden={!compact}>
          {title}
        </div>
        <div className={`${s.side} ${s.trailing}`}>{trailing}</div>
      </div>
      <header className={s.large}>
        <h1 className={s.title}>{title}</h1>
        {subtitle && <div className={s.subtitle}>{subtitle}</div>}
        <div ref={sentinel} className={s.sentinel} />
      </header>
    </>
  )
}
