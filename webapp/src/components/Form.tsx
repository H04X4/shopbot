import type { InputHTMLAttributes, ReactNode, TextareaHTMLAttributes } from 'react'
import { haptic } from '../lib/telegram'
import { IconChevronRight } from './Icons'
import s from './Form.module.css'

/** Inset-grouped form row with a label on top. */
export function Field({
  label,
  hint,
  children,
}: {
  label: string
  hint?: ReactNode
  children: ReactNode
}) {
  return (
    <label className={s.field}>
      <span className={s.label}>{label}</span>
      {children}
      {hint && <span className={s.hint}>{hint}</span>}
    </label>
  )
}

export function Input(props: InputHTMLAttributes<HTMLInputElement>) {
  return <input {...props} className={`${s.input} ${props.className ?? ''}`} />
}

export function TextArea(props: TextareaHTMLAttributes<HTMLTextAreaElement>) {
  return <textarea rows={3} {...props} className={`${s.input} ${s.textarea} ${props.className ?? ''}`} />
}

/** Price input in rubles that stores kopecks. */
export function MoneyInput({
  value,
  onChange,
  placeholder,
}: {
  value: number
  onChange(kopecks: number): void
  placeholder?: string
}) {
  return (
    <div className={s.money}>
      <input
        className={s.input}
        inputMode="decimal"
        placeholder={placeholder ?? '0'}
        value={value ? String(value / 100).replace('.', ',') : ''}
        onChange={(e) => {
          const n = Number(e.target.value.replace(/\s/g, '').replace(',', '.'))
          if (!Number.isNaN(n)) onChange(Math.round(n * 100))
        }}
      />
      <span className={s.suffix}>₽</span>
    </div>
  )
}

/** iOS toggle switch. */
export function Switch({ checked, onChange, label }: { checked: boolean; onChange(v: boolean): void; label: string }) {
  return (
    <button
      type="button"
      role="switch"
      aria-checked={checked}
      className={s.switchRow}
      onClick={() => {
        haptic.select()
        onChange(!checked)
      }}
    >
      <span>{label}</span>
      <span className={s.switch} data-on={checked}>
        <span className={s.knob} />
      </span>
    </button>
  )
}

/** Settings-style row: icon tile, title, value and chevron. */
export function ListRow({
  icon,
  tint,
  title,
  subtitle,
  value,
  badge,
  onClick,
  danger,
}: {
  icon?: ReactNode
  tint?: string
  title: ReactNode
  subtitle?: ReactNode
  value?: ReactNode
  badge?: number
  onClick?: () => void
  danger?: boolean
}) {
  const Tag = onClick ? 'button' : 'div'
  return (
    <Tag type={onClick ? 'button' : undefined} className={`${s.row} ${danger ? s.danger : ''}`} onClick={onClick}>
      {icon && (
        <span className={s.rowIcon} style={tint ? { background: tint } : undefined}>
          {icon}
        </span>
      )}
      <span className={s.rowText}>
        <span className={s.rowTitle}>{title}</span>
        {subtitle && <span className={s.rowSubtitle}>{subtitle}</span>}
      </span>
      {value !== undefined && <span className={s.rowValue}>{value}</span>}
      {!!badge && <span className={s.rowBadge}>{badge}</span>}
      {onClick && <IconChevronRight size={16} strokeWidth={2.4} className={s.chevron} />}
    </Tag>
  )
}

export function Banner({
  tone = 'blue',
  icon,
  title,
  text,
  action,
}: {
  tone?: 'blue' | 'orange' | 'red' | 'green'
  icon?: ReactNode
  title: string
  text?: ReactNode
  action?: ReactNode
}) {
  return (
    <div className={`${s.banner} ${s[tone]}`}>
      {icon && <span className={s.bannerIcon}>{icon}</span>}
      <div className={s.bannerBody}>
        <strong>{title}</strong>
        {text && <span>{text}</span>}
        {action}
      </div>
    </div>
  )
}
