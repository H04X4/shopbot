import { haptic } from '../lib/telegram'
import { IconMinus, IconPlus, IconTrash } from './Icons'
import s from './Stepper.module.css'

interface Props {
  value: number
  onChange(value: number): void
  min?: number
  max?: number
  size?: 'sm' | 'lg'
  tone?: 'fill' | 'accent'
  /** Show a trash icon instead of "−" when the next tap removes the item. */
  removable?: boolean
  className?: string
}

export function Stepper({ value, onChange, min = 0, max = 99, size = 'sm', tone = 'fill', removable, className }: Props) {
  const change = (next: number) => {
    haptic.select()
    onChange(Math.max(min, Math.min(max, next)))
  }
  const iconSize = size === 'lg' ? 20 : 16
  const willRemove = removable && value <= 1

  return (
    <div className={`${s.stepper} ${s[size]} ${s[tone]} ${className ?? ''}`} onClick={(e) => e.stopPropagation()}>
      <button
        type="button"
        className={s.btn}
        onClick={() => change(value - 1)}
        disabled={value <= min}
        aria-label={willRemove ? 'Удалить' : 'Меньше'}
      >
        {willRemove ? <IconTrash size={iconSize} /> : <IconMinus size={iconSize} />}
      </button>
      <span key={value} className={s.value} aria-live="polite">
        {value}
      </span>
      <button type="button" className={s.btn} onClick={() => change(value + 1)} disabled={value >= max} aria-label="Больше">
        <IconPlus size={iconSize} />
      </button>
    </div>
  )
}
