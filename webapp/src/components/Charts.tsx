import { useEffect, useState } from 'react'
import type { DailyStat } from '../api/types'
import { money, plural } from '../lib/format'
import s from './Charts.module.css'

/** Metric tile for the dashboard. */
export function StatTile({ label, value, hint, accent }: { label: string; value: string; hint?: string; accent?: boolean }) {
  return (
    <div className={`${s.tile} ${accent ? s.accent : ''}`}>
      <span className={s.tileLabel}>{label}</span>
      <span className={s.tileValue}>{value}</span>
      {hint && <span className={s.tileHint}>{hint}</span>}
    </div>
  )
}

const dayFmt = new Intl.DateTimeFormat('ru-RU', { day: 'numeric', month: 'short' })

export interface Bar {
  date: string
  value: number
  /** Second line shown for the selected day. */
  note: string
}

/** Daily bars; tap a bar to see its numbers. */
export function BarChart({
  title,
  total,
  bars,
  format,
}: {
  title: string
  total: string
  bars: Bar[]
  format(v: number): string
}) {
  const [active, setActive] = useState(bars.length - 1)
  useEffect(() => setActive(bars.length - 1), [bars.length])
  const max = Math.max(1, ...bars.map((d) => d.value))
  const cur = bars[active] ?? bars[bars.length - 1]

  return (
    <div className={s.chart}>
      <div className={s.chartHead}>
        <div>
          <span className={s.chartLabel}>{title}</span>
          <span className={s.chartValue}>{total}</span>
        </div>
        {cur && (
          <div className={s.chartDay}>
            <span>{dayFmt.format(new Date(cur.date + 'T12:00:00'))}</span>
            <strong>{format(cur.value)}</strong>
            <span>{cur.note}</span>
          </div>
        )}
      </div>
      <div className={s.bars} role="img" aria-label={title}>
        {bars.map((d, i) => (
          <button
            key={d.date}
            type="button"
            className={s.barCol}
            data-active={i === active}
            onClick={() => setActive(i)}
            aria-label={`${d.date}: ${format(d.value)}`}
          >
            <span className={s.bar} style={{ height: `${Math.max(4, (d.value / max) * 100)}%` }} />
          </button>
        ))}
      </div>
    </div>
  )
}

/** Daily revenue bars. */
export function RevenueChart({ days }: { days: DailyStat[] }) {
  return (
    <BarChart
      title={`Выручка за ${days.length} дн.`}
      total={money(days.reduce((n, d) => n + d.revenue, 0))}
      format={money}
      bars={days.map((d) => ({
        date: d.date,
        value: d.revenue,
        note: `${d.orders} ${plural(d.orders, 'заказ', 'заказа', 'заказов')}`,
      }))}
    />
  )
}
