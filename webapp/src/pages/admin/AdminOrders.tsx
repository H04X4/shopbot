import { useEffect, useState, type CSSProperties } from 'react'
import { api } from '../../api/client'
import type { Order } from '../../api/types'
import { EmptyState, SearchField, Segmented, Skeleton, StatusPill } from '../../components/Controls'
import { IconBox, IconChevronRight } from '../../components/Icons'
import { PageHeader } from '../../components/PageHeader'
import { ProductArt } from '../../components/ProductArt'
import { dateTime, itemsLabel, money } from '../../lib/format'
import { useAsync } from '../../lib/useAsync'
import p from '../Pages.module.css'
import s from './Admin.module.css'
import { FILTER_STATUSES, type AdminNav, type OrdersFilter } from './routes'

export function customerName(o: Order) {
  const c = o.customer
  const name = [c.first_name, c.last_name].filter(Boolean).join(' ')
  return c.username ? `${name || 'Покупатель'} · @${c.username}` : name || `ID ${c.id}`
}

export function AdminOrders({ nav, initial }: { nav: AdminNav; initial: OrdersFilter }) {
  const [filter, setFilter] = useState<OrdersFilter>(initial)
  const [query, setQuery] = useState('')
  const [q, setQ] = useState('')
  useEffect(() => {
    const t = window.setTimeout(() => setQ(query.trim()), 300)
    return () => window.clearTimeout(t)
  }, [query])

  const page = useAsync(() => api.admin.orders({ status: FILTER_STATUSES[filter], q, limit: 100 }), [filter, q], {
    interval: 10000,
  })
  const orders = page.data?.orders ?? []

  return (
    <div className={`${p.page} ${p.pushed}`}>
      <PageHeader
        title="Заказы"
        subtitle={page.data ? `Найдено: ${page.data.total}` : undefined}
        onBack={nav.back}
        backLabel="Управление"
      />
      <div className={p.content}>
        <div className={s.toolbar}>
          <Segmented<OrdersFilter>
            items={[
              { key: 'action', label: 'Ждут действия' },
              { key: 'active', label: 'Активные' },
              { key: 'all', label: 'Все' },
            ]}
            value={filter}
            onChange={setFilter}
          />
          <SearchField value={query} onChange={setQuery} />
        </div>

        {page.loading && !page.data ? (
          <div className={p.orderList}>
            {[0, 1, 2].map((i) => (
              <Skeleton key={i} className={p.orderSkeleton} />
            ))}
          </div>
        ) : orders.length === 0 ? (
          <EmptyState
            icon={<IconBox size={40} />}
            title={filter === 'action' ? 'Всё обработано' : 'Заказов нет'}
            text={q ? 'По запросу ничего не нашлось.' : filter === 'action' ? 'Новых заказов и чеков на проверке нет.' : undefined}
          />
        ) : (
          <div className={p.orderList}>
            {orders.map((o, i) => (
              <button
                key={o.id}
                type="button"
                className={p.orderCard}
                style={{ '--i': i } as CSSProperties}
                onClick={() => nav.push({ name: 'order', id: o.id })}
              >
                <div className={p.orderTop}>
                  <span className={p.orderCode}>#{o.code}</span>
                  <StatusPill status={o.status} short />
                </div>
                <div className={s.customerLine}>{customerName(o)}</div>
                <div className={p.orderMid}>
                  <div className={p.stack}>
                    {o.items.slice(0, 4).map((it) => (
                      <ProductArt key={it.product_id} icon={it.icon} gradient={it.gradient} size="mini" />
                    ))}
                  </div>
                  <span className={p.orderItems}>{itemsLabel(o.items.reduce((n, it) => n + it.quantity, 0))}</span>
                </div>
                <div className={p.orderBottom}>
                  <span className={p.orderDate}>{dateTime(o.created_at)}</span>
                  <span className={p.orderTotal}>
                    {money(o.total, o.currency)}
                    <IconChevronRight size={16} strokeWidth={2.4} />
                  </span>
                </div>
              </button>
            ))}
          </div>
        )}
      </div>
    </div>
  )
}
