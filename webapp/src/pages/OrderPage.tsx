import { useState } from 'react'
import { ApiError, api } from '../api/client'
import type { Order } from '../api/types'
import { Button, EmptyState, Section, Skeleton, StatusPill } from '../components/Controls'
import { DeliveryCard } from '../components/DeliveryForm'
import {
  IconBox,
  IconChat,
  IconCheckCircle,
  IconClock,
  IconDoc,
  IconHourglass,
  IconReceipt,
  IconSearch,
  IconXCircle,
} from '../components/Icons'
import { CopyField, CountdownRing, Timeline } from '../components/OrderBits'
import { PageHeader } from '../components/PageHeader'
import { ProductArt } from '../components/ProductArt'
import { useToast } from '../components/Toast'
import { dateTime, money } from '../lib/format'
import { STATUS, clientCanCancel, isActive } from '../lib/status'
import { closeApp, confirm, haptic, isTelegram } from '../lib/telegram'
import { useAsync } from '../lib/useAsync'
import s from './Pages.module.css'

interface Props {
  id: number
  onBack(): void
}

export function OrderPage({ id, onBack }: Props) {
  const toast = useToast()
  const [cancelling, setCancelling] = useState(false)
  const order = useAsync(() => api.order(id), [id], { interval: 4000 })
  const o = order.data

  const cancel = async () => {
    if (!o || !(await confirm(`Отменить заказ #${o.code}?`))) return
    setCancelling(true)
    try {
      order.setData(await api.cancelOrder(o.id))
      haptic.notify('success')
      toast('Заказ отменён', 'success')
    } catch (e) {
      haptic.notify('error')
      toast(e instanceof ApiError ? e.message : 'Не удалось отменить заказ', 'error')
    } finally {
      setCancelling(false)
    }
  }

  return (
    <div className={`${s.page} ${s.pushed}`}>
      <PageHeader
        title={o ? `#${o.code}` : 'Заказ'}
        subtitle={o ? `от ${dateTime(o.created_at)}` : undefined}
        onBack={onBack}
        backLabel="Заказы"
      />

      <div className={s.content}>
        {order.error && !o ? (
          <EmptyState
            icon={<IconSearch size={40} />}
            title="Заказ не найден"
            text={order.error.message}
            action={<Button onClick={onBack}>К заказам</Button>}
          />
        ) : !o ? (
          <>
            <Skeleton className={s.heroSkeleton} />
            <Skeleton className={s.orderSkeleton} />
          </>
        ) : (
          <>
            <StatusHero order={o} />

            {o.status === 'awaiting_payment' && o.requisites && (
              <Section title="Реквизиты для оплаты">
                <CopyField
                  label="Сумма к оплате"
                  value={(o.total / 100).toFixed(o.total % 100 ? 2 : 0)}
                  display={money(o.total, o.currency)}
                />
                <CopyField label="Реквизиты" value={o.requisites} />
              </Section>
            )}

            <Section title="Статус">
              <Timeline order={o} />
            </Section>

            <Section title="Состав заказа">
              {o.items.map((it) => (
                <div key={it.product_id} className={s.cartRow}>
                  <ProductArt icon={it.icon} imageUrl={it.image_url} gradient={it.gradient} size="thumb" />
                  <div className={s.cartInfo}>
                    <span className={s.cartName}>{it.name}</span>
                    <span className={s.cartPrice}>
                      {it.quantity} × {money(it.price, o.currency)}
                    </span>
                  </div>
                  <span className={s.itemSubtotal}>{money(it.subtotal, o.currency)}</span>
                </div>
              ))}
              {!!o.discount && (
                <div className={s.sumRow}>
                  <span>Промокод {o.promo_code}</span>
                  <span>−{money(o.discount, o.currency)}</span>
                </div>
              )}
              <div className={`${s.sumRow} ${s.sumTotal}`}>
                <span>Итого</span>
                <span>{money(o.total, o.currency)}</span>
              </div>
            </Section>

            {o.delivery && (
              <Section title="Доставка">
                <DeliveryCard delivery={o.delivery} />
              </Section>
            )}

            {o.comment && (
              <Section title="Комментарий">
                <p className={s.comment}>{o.comment}</p>
              </Section>
            )}

            {clientCanCancel(o.status) && (
              <Button variant="destructive" onClick={cancel} loading={cancelling}>
                Отменить заказ
              </Button>
            )}
          </>
        )}
      </div>
    </div>
  )
}

/** The big card on top that explains what happens now. */
function StatusHero({ order: o }: { order: Order }) {
  const meta = STATUS[o.status]

  if (o.status === 'awaiting_payment') {
    return (
      <div className={`${s.hero} ${s.heroPay}`}>
        <CountdownRing order={o} />
        <div className={s.heroBody}>
          <StatusPill status={o.status} />
          <p className={s.heroText}>Оплатите заказ по реквизитам ниже и отправьте чек в чат с ботом.</p>
          <div className={s.pdfNote}>
            <IconDoc size={18} />
            Только PDF — скриншоты не принимаются
          </div>
          {isTelegram && (
            <Button variant="secondary" className={s.heroBtn} onClick={closeApp}>
              <IconChat size={18} />
              Отправить чек в чате
            </Button>
          )}
        </div>
      </div>
    )
  }

  const Icon = {
    awaiting_requisites: IconClock,
    awaiting_payment: IconClock,
    payment_review: IconReceipt,
    paid: IconCheckCircle,
    completed: IconBox,
    cancelled: IconXCircle,
    expired: IconHourglass,
  }[o.status]

  return (
    <div className={`${s.hero} ${s[`tone_${meta.tone}`]}`}>
      <div className={`${s.heroIcon} ${isActive(o.status) && o.status !== 'paid' ? s.heroIconLive : ''}`}>
        <Icon size={30} strokeWidth={1.8} />
      </div>
      <div className={s.heroBody}>
        <StatusPill status={o.status} />
        <p className={s.heroText}>{o.status === 'cancelled' && o.cancel_reason ? `${meta.hint} ${o.cancel_reason}` : meta.hint}</p>
        {o.status === 'awaiting_requisites' && isTelegram && (
          <Button variant="secondary" className={s.heroBtn} onClick={closeApp}>
            <IconChat size={18} />
            Открыть чат с ботом
          </Button>
        )}
      </div>
    </div>
  )
}
