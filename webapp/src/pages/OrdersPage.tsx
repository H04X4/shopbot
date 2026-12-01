import { useState, type CSSProperties } from 'react'
import { api } from '../api/client'
import type { Order } from '../api/types'
import { Button, EmptyState, Segmented, Skeleton, StatusPill } from '../components/Controls'
import { IconAlert, IconBox, IconChevronRight, IconClock } from '../components/Icons'
import { useNow } from '../components/OrderBits'
import { PageHeader } from '../components/PageHeader'
import { ProductArt } from '../components/ProductArt'
import { countdown, dateTime, itemsLabel, money } from '../lib/format'
import { isActive } from '../lib/status'
import { useAsync } from '../lib/useAsync'
import s from './Pages.module.css'

type Filter = 'active' | 'history'

interface Props {
  onOpen(id: number): void
  onBrowse(): void
}

export function OrdersPage({ onOpen, onBrowse }: Props) {
  const orders = useAsync(() => api.orders(), [], { interval: 8000 })
  const [filter, setFilter] = useState<Filter>('active')

  const all = orders.data ?? []
  const active = all.filter((o) => isActive(o.status))
  const history = all.filter((o) => !isActive(o.status))
  const list = filter === 'active' ? active : history

  return (
    <div className={s.page}>
      <PageHeader title="Заказы" subtitle={all.length ? `Всего: ${all.length}` : undefined} />
      <div className={s.content}>
        {orders.error && !orders.data ? (
          <EmptyState
            icon={<IconAlert size={40} />}
            title="Не удалось загрузить"
            text={orders.error.message}
            action={<Button onClick={orders.reload}>Повторить</Button>}
          />
        ) : orders.loading && !orders.data ? (
          <div className={s.orderList}>
            {[0, 1, 2].map((i) => (
              <Skeleton key={i} className={s.orderSkeleton} />
            ))}
          </div>
        ) : all.length === 0 ? (
          <EmptyState
            icon={<IconBox size={42} />}
            title="Заказов пока нет"
            text="Оформленные заказы и их статусы появятся здесь."
            action={<Button onClick={onBrowse}>Выбрать товары</Button>}
          />
        ) : (
          <>
            <Segmented<Filter>
              items={[
                { key: 'active', label: `Активные${active.length ? ` · ${active.length}` : ''}` },
                { key: 'history', label: 'История' },
              ]}
              value={filter}
              onChange={setFilter}
            />
            <div className={s.orderList} key={filter}>
              {list.length === 0 ? (
                <p className={s.muted}>{filter === 'active' ? 'Активных заказов нет' : 'История пока пуста'}</p>
              ) : (
                list.map((o, i) => <OrderCard key={o.id} order={o} index={i} onOpen={onOpen} />)
              )}
            </div>
          </>
        )}
      </div>
    </div>
  )
}

function OrderCard({ order: o, index, onOpen }: { order: Order; index: number; onOpen(id: number): void }) {
  const count = o.items.reduce((n, i) => n + i.quantity, 0)
  return (
    <button type="button" className={s.orderCard} style={{ '--i': index } as CSSProperties} onClick={() => onOpen(o.id)}>
      <div className={s.orderTop}>
        <span className={s.orderCode}>#{o.code}</span>
        <StatusPill status={o.status} short />
      </div>

      <div className={s.orderMid}>
        <div className={s.stack}>
          {o.items.slice(0, 4).map((it) => (
            <ProductArt key={it.product_id} icon={it.icon} imageUrl={it.image_url} gradient={it.gradient} size="mini" />
          ))}
        </div>
        <span className={s.orderItems}>{itemsLabel(count)}</span>
        {o.status === 'awaiting_payment' && o.payment_deadline && <DeadlineChip deadline={o.payment_deadline} />}
      </div>

      <div className={s.orderBottom}>
        <span className={s.orderDate}>{dateTime(o.created_at)}</span>
        <span className={s.orderTotal}>
          {money(o.total, o.currency)}
          <IconChevronRight size={16} strokeWidth={2.4} />
        </span>
      </div>
    </button>
  )
}

function DeadlineChip({ deadline }: { deadline: string }) {
  const now = useNow(1000)
  const left = new Date(deadline).getTime() - now
  return (
    <span className={`${s.deadline} ${left < 3 * 60_000 ? s.deadlineUrgent : ''}`}>
      <IconClock size={14} strokeWidth={2.2} />
      {countdown(left)}
    </span>
  )
}
