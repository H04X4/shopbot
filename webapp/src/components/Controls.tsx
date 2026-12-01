import type { ButtonHTMLAttributes, ReactNode } from 'react'
import type { OrderStatus } from '../api/types'
import { haptic } from '../lib/telegram'
import { STATUS, isActive } from '../lib/status'
import { IconClose, IconSearch } from './Icons'
import { ProductIcon } from './ProductIcons'
import s from './Controls.module.css'

// ---- Button ----

interface ButtonProps extends ButtonHTMLAttributes<HTMLButtonElement> {
  variant?: 'primary' | 'secondary' | 'gray' | 'destructive' | 'plain'
  loading?: boolean
}

export function Button({ variant = 'primary', loading, children, className, disabled, ...rest }: ButtonProps) {
  return (
    <button
      type="button"
      className={`${s.btn} ${s[variant === 'gray' ? 'tinted' : variant]} ${className ?? ''}`}
      disabled={disabled || loading}
      {...rest}
    >
      {loading ? <span className={s.spinner} aria-label="Загрузка" /> : children}
    </button>
  )
}

// ---- Search ----

export function SearchField({ value, onChange }: { value: string; onChange(v: string): void }) {
  return (
    <label className={s.search}>
      <IconSearch size={18} />
      <input
        type="search"
        inputMode="search"
        enterKeyHint="search"
        placeholder="Поиск"
        value={value}
        onChange={(e) => onChange(e.target.value)}
        onKeyDown={(e) => e.key === 'Enter' && (e.target as HTMLInputElement).blur()}
      />
      {value && (
        <button type="button" className={s.clear} onClick={() => onChange('')} aria-label="Очистить">
          <IconClose size={12} strokeWidth={3} />
        </button>
      )}
    </label>
  )
}

// ---- Chips ----

interface Chip {
  key: string
  label: string
  icon?: string
}

export function Chips({ items, active, onChange }: { items: Chip[]; active: string; onChange(key: string): void }) {
  return (
    <div className={s.chips} role="tablist">
      {items.map((c) => (
        <button
          key={c.key}
          type="button"
          role="tab"
          aria-selected={c.key === active}
          className={s.chip}
          data-active={c.key === active}
          onClick={() => {
            if (c.key !== active) haptic.select()
            onChange(c.key)
          }}
        >
          {c.icon && <ProductIcon name={c.icon} size={17} className={s.chipIcon} />}
          {c.label}
        </button>
      ))}
    </div>
  )
}

// ---- Segmented control ----

export function Segmented<T extends string>({
  items,
  value,
  onChange,
}: {
  items: { key: T; label: string }[]
  value: T
  onChange(v: T): void
}) {
  const index = Math.max(0, items.findIndex((i) => i.key === value))
  return (
    <div className={s.segmented} role="tablist" style={{ gridTemplateColumns: `repeat(${items.length}, 1fr)` }}>
      <span
        className={s.thumb}
        style={{ width: `calc((100% - 4px) / ${items.length})`, transform: `translateX(${index * 100}%)` }}
      />
      {items.map((i) => (
        <button
          key={i.key}
          type="button"
          role="tab"
          aria-selected={i.key === value}
          className={s.segment}
          data-active={i.key === value}
          onClick={() => {
            if (i.key !== value) haptic.select()
            onChange(i.key)
          }}
        >
          {i.label}
        </button>
      ))}
    </div>
  )
}

// ---- Status pill ----

export function StatusPill({ status, short }: { status: OrderStatus; short?: boolean }) {
  const meta = STATUS[status]
  return (
    <span className={`${s.pill} ${s[meta.tone]} ${isActive(status) && status !== 'paid' ? s.live : ''}`}>
      <span className={s.dot} />
      {short ? meta.short : meta.label}
    </span>
  )
}

// ---- Section (inset grouped list) ----

export function Section({ title, footer, children }: { title?: ReactNode; footer?: ReactNode; children: ReactNode }) {
  return (
    <section className={s.section}>
      {title && <h2 className={s.sectionTitle}>{title}</h2>}
      <div className={s.group}>{children}</div>
      {footer && <p className={s.sectionFooter}>{footer}</p>}
    </section>
  )
}

// ---- Empty state ----

export function EmptyState({
  icon,
  title,
  text,
  action,
}: {
  icon: ReactNode
  title: string
  text?: string
  action?: ReactNode
}) {
  return (
    <div className={s.empty}>
      <div className={s.emptyIcon}>{icon}</div>
      <h3>{title}</h3>
      {text && <p>{text}</p>}
      {action}
    </div>
  )
}

export function Skeleton({ className }: { className?: string }) {
  return <div className={`${s.skeleton} ${className ?? ''}`} />
}
