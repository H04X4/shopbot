import { useEffect, useState } from 'react'
import { createPortal } from 'react-dom'
import type { Order } from '../api/types'
import { itemsLabel, money } from '../lib/format'
import { closeApp, haptic, isTelegram } from '../lib/telegram'
import { Button, StatusPill } from './Controls'
import { IconCopy } from './Icons'
import { useApp } from '../store/app'
import { useToast } from './Toast'
import s from './OrderPlaced.module.css'

interface Props {
  order: Order | null
  onTrack(order: Order): void
  onClose(): void
}

/** "Order is being processed" pop-up shown right after checkout. */
export function OrderPlaced({ order, onTrack, onClose }: Props) {
  const toast = useToast()
  const { config } = useApp()
  const [shown, setShown] = useState<Order | null>(order)
  const [visible, setVisible] = useState(false)

  useEffect(() => {
    if (order) {
      setShown(order)
      const raf = requestAnimationFrame(() => setVisible(true))
      return () => cancelAnimationFrame(raf)
    }
    setVisible(false)
    const t = window.setTimeout(() => setShown(null), 350)
    return () => window.clearTimeout(t)
  }, [order])

  if (!shown) return null
  const count = shown.items.reduce((n, i) => n + i.quantity, 0)

  const copyCode = async () => {
    try {
      await navigator.clipboard.writeText(shown.code)
      haptic.impact('light')
      toast('Номер заказа скопирован', 'success')
    } catch {
      /* clipboard may be blocked */
    }
  }

  return createPortal(
    <div className={`${s.overlay} ${visible ? s.visible : ''}`} role="dialog" aria-modal="true" aria-labelledby="placed-title">
      <div className={s.card}>
        <svg className={s.check} viewBox="0 0 96 96" aria-hidden="true">
          <circle className={s.ring} cx="48" cy="48" r="44" />
          <path className={s.tick} d="M29 49.5 42 62l26-27" />
        </svg>

        <h2 id="placed-title" className={s.title}>
          Заказ оформлен
        </h2>

        <button type="button" className={s.code} onClick={copyCode}>
          #{shown.code}
          <IconCopy size={16} />
        </button>

        <div className={s.meta}>
          <StatusPill status={shown.status} />
        </div>
        <p className={s.summary}>
          {itemsLabel(count)} на {money(shown.total, shown.currency)}
        </p>

        <p className={s.text}>
          Заказ в обработке. Реквизиты для оплаты придут в <b>чат с ботом</b> — обычно в течение пары минут.
        </p>

        <ol className={s.steps}>
          <li>
            <span>1</span>Получите реквизиты в чате
          </li>
          <li>
            <span>2</span>Оплатите в течение {config.payment_minutes} мин.
          </li>
          <li>
            <span>3</span>Отправьте чек в формате PDF
          </li>
        </ol>

        <div className={s.actions}>
          {isTelegram && <Button onClick={closeApp}>Перейти в чат</Button>}
          <Button variant={isTelegram ? 'secondary' : 'primary'} onClick={() => onTrack(shown)}>
            Отслеживать заказ
          </Button>
          <Button variant="plain" className={s.later} onClick={onClose}>
            Продолжить покупки
          </Button>
        </div>
      </div>
    </div>,
    document.body,
  )
}
