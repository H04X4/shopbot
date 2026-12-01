import { useEffect, useState } from 'react'
import type { Order, OrderStatus } from '../api/types'
import { clock, countdown, dateTime } from '../lib/format'
import { STEPS } from '../lib/status'
import { haptic } from '../lib/telegram'
import { IconCheck, IconClose, IconCopy } from './Icons'
import { useToast } from './Toast'
import s from './OrderBits.module.css'

/** Re-renders every `ms` milliseconds. */
export function useNow(ms = 1000) {
  const [now, setNow] = useState(() => Date.now())
  useEffect(() => {
    const t = window.setInterval(() => setNow(Date.now()), ms)
    return () => window.clearInterval(t)
  }, [ms])
  return now
}

/** When the current payment window started (last switch to awaiting_payment). */
function paymentStart(order: Order): number | null {
  for (let i = order.history.length - 1; i >= 0; i--) {
    if (order.history[i].status === 'awaiting_payment') return new Date(order.history[i].at).getTime()
  }
  return null
}

/** Circular countdown until the payment deadline. */
export function CountdownRing({ order }: { order: Order }) {
  const now = useNow(1000)
  if (!order.payment_deadline) return null

  const deadline = new Date(order.payment_deadline).getTime()
  const start = paymentStart(order) ?? deadline - 15 * 60_000
  const total = Math.max(1, deadline - start)
  const left = Math.max(0, deadline - now)
  const progress = left / total
  const urgent = left < 3 * 60_000

  const r = 52
  const c = 2 * Math.PI * r

  return (
    <div className={`${s.ring} ${urgent ? s.urgent : ''}`}>
      <svg viewBox="0 0 120 120" aria-hidden="true">
        <circle className={s.track} cx="60" cy="60" r={r} />
        <circle
          className={s.progress}
          cx="60"
          cy="60"
          r={r}
          strokeDasharray={c}
          strokeDashoffset={c * (1 - progress)}
        />
      </svg>
      <div className={s.ringLabel}>
        <span className={s.ringTime}>{countdown(left)}</span>
        <span className={s.ringHint}>{left > 0 ? `до ${clock(order.payment_deadline)}` : 'время вышло'}</span>
      </div>
    </div>
  )
}

/** Value with a copy button: monospace for requisites and amounts, `plain` for names and addresses. */
export function CopyField({ label, value, display, plain }: { label: string; value: string; display?: string; plain?: boolean }) {
  const toast = useToast()
  const [copied, setCopied] = useState(false)

  const copy = async () => {
    try {
      await navigator.clipboard.writeText(value)
      haptic.notify('success')
      setCopied(true)
      toast('Скопировано', 'success')
      window.setTimeout(() => setCopied(false), 1600)
    } catch {
      toast('Не удалось скопировать — выделите текст вручную', 'error')
    }
  }

  return (
    <div className={s.copy}>
      <div className={s.copyBody}>
        <span className={s.copyLabel}>{label}</span>
        <span className={s.copyValue} data-plain={plain || undefined}>
          {display ?? value}
        </span>
      </div>
      <button type="button" className={s.copyBtn} onClick={copy} aria-label={`Скопировать: ${label}`}>
        {copied ? <IconCheck size={18} strokeWidth={2.4} /> : <IconCopy size={18} />}
      </button>
    </div>
  )
}

const stepIndex: Partial<Record<OrderStatus, number>> = {
  awaiting_requisites: 0,
  awaiting_payment: 1,
  payment_review: 2,
  paid: 3,
  completed: 4,
}

/** Vertical progress of the order through its statuses. */
export function Timeline({ order }: { order: Order }) {
  const terminated = order.status === 'cancelled' || order.status === 'expired'

  // Last index reached before a cancellation, or the current one.
  let reached = stepIndex[order.status] ?? 0
  if (terminated) {
    reached = 0
    for (const h of order.history) reached = Math.max(reached, stepIndex[h.status] ?? 0)
  }

  const timeOf = (status: OrderStatus) => {
    const hit = [...order.history].reverse().find((h) => h.status === status)
    return hit ? dateTime(hit.at) : ''
  }

  const steps = STEPS.slice(0, terminated ? reached + 1 : STEPS.length)

  return (
    <ol className={s.timeline}>
      {steps.map((step, i) => {
        const state = i < reached || (terminated && i <= reached) ? 'done' : i === reached ? 'current' : 'todo'
        const final = order.status === 'completed' && i === reached
        return (
          <li key={step.key} className={s.step} data-state={final ? 'done' : state}>
            <span className={s.marker}>{(state === 'done' || final) && <IconCheck size={13} strokeWidth={3} />}</span>
            <div className={s.stepText}>
              <span className={s.stepTitle}>{step.title}</span>
              {state !== 'todo' && <span className={s.stepTime}>{timeOf(step.key)}</span>}
            </div>
          </li>
        )
      })}
      {terminated && (
        <li className={s.step} data-state="failed">
          <span className={s.marker}>
            <IconClose size={12} strokeWidth={3.2} />
          </span>
          <div className={s.stepText}>
            <span className={s.stepTitle}>{order.status === 'expired' ? 'Время оплаты истекло' : 'Заказ отменён'}</span>
            <span className={s.stepTime}>
              {timeOf(order.status)}
              {order.cancel_reason ? ` · ${order.cancel_reason}` : ''}
            </span>
          </div>
        </li>
      )}
    </ol>
  )
}
