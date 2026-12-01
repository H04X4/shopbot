import { useEffect, useState } from 'react'
import { ApiError, api } from '../../api/client'
import { Button, EmptyState, Section, Segmented, Skeleton, StatusPill } from '../../components/Controls'
import { Banner, ListRow, TextArea } from '../../components/Form'
import { IconChat, IconReceipt, IconSearch, IconUser } from '../../components/Icons'
import { addressLine, phoneLabel } from '../../lib/delivery'
import { CopyField, CountdownRing, Timeline } from '../../components/OrderBits'
import { PageHeader } from '../../components/PageHeader'
import { ProductArt } from '../../components/ProductArt'
import { useToast } from '../../components/Toast'
import { dateTime, money } from '../../lib/format'
import { confirm, haptic, openTelegramLink } from '../../lib/telegram'
import { useAsync } from '../../lib/useAsync'
import p from '../Pages.module.css'
import s from './Admin.module.css'
import { customerName } from './AdminOrders'
import type { AdminNav } from './routes'

type Action = 'requisites' | 'approve' | 'reject' | 'complete' | 'cancel'

export function AdminOrder({ nav, id }: { nav: AdminNav; id: number }) {
  const toast = useToast()
  const order = useAsync(() => api.admin.order(id), [id], { interval: 6000 })
  const settings = useAsync(() => api.admin.settings(), [])
  const [busy, setBusy] = useState<Action | null>(null)
  const [requisites, setRequisites] = useState('')
  const [rejecting, setRejecting] = useState(false)
  const [reason, setReason] = useState('')
  const [minutes, setMinutes] = useState<'15' | '30'>('15')
  const o = order.data

  // Prefill requisites once: the ones already sent, or the default ones.
  useEffect(() => {
    if (!o || requisites) return
    setRequisites(o.requisites || settings.data?.default_requisites || '')
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [o?.id, settings.data])

  const run = async (action: Action, body?: object, done?: string) => {
    if (!o) return
    setBusy(action)
    try {
      const updated = await api.admin.action(o.id, action, body)
      order.setData(updated)
      haptic.notify('success')
      if (done) toast(done, 'success')
      setRejecting(false)
      setReason('')
    } catch (e) {
      haptic.notify('error')
      toast(e instanceof ApiError ? e.message : 'Не получилось', 'error')
      order.reload()
    } finally {
      setBusy(null)
    }
  }

  const cancel = async () => {
    if (o && (await confirm(`Отменить заказ #${o.code}? Покупатель получит уведомление.`))) {
      run('cancel', {}, 'Заказ отменён')
    }
  }

  return (
    <div className={`${p.page} ${p.pushed}`}>
      <PageHeader
        title={o ? `#${o.code}` : 'Заказ'}
        subtitle={o ? `от ${dateTime(o.created_at)}` : undefined}
        onBack={nav.back}
        backLabel="Заказы"
      />
      <div className={p.content}>
        {order.error && !o ? (
          <EmptyState icon={<IconSearch size={40} />} title="Заказ не найден" text={order.error.message} />
        ) : !o ? (
          <Skeleton className={p.heroSkeleton} />
        ) : (
          <>
            <div className={s.statusRow}>
              <StatusPill status={o.status} />
              <span className={s.total}>{money(o.total, o.currency)}</span>
            </div>

            <Section title="Покупатель">
              <ListRow
                icon={<IconUser size={18} />}
                tint="#8e8e93"
                title={customerName(o)}
                subtitle={`ID ${o.customer.id}`}
                onClick={o.customer.username ? () => openTelegramLink(`https://t.me/${o.customer.username}`) : undefined}
              />
              {o.comment && <p className={p.comment}>{o.comment}</p>}
            </Section>

            {o.delivery ? (
              <Section title="Доставка" footer={o.delivery.comment ? `Курьеру: ${o.delivery.comment}` : undefined}>
                <CopyField label="Получатель" value={o.delivery.full_name} plain />
                <CopyField label="Телефон" value={o.delivery.phone} display={phoneLabel(o.delivery.phone)} plain />
                <CopyField label="Адрес" value={addressLine(o.delivery)} plain />
              </Section>
            ) : (
              <Section title="Доставка" footer="Заказ оформлен до того, как в магазине появился профиль покупателя.">
                <p className={p.comment}>Данные для доставки не указаны.</p>
              </Section>
            )}

            {(o.status === 'awaiting_requisites' || o.status === 'awaiting_payment') && (
              <Section
                title={o.status === 'awaiting_requisites' ? 'Отправить реквизиты' : 'Реквизиты отправлены'}
                footer="Покупатель получит реквизиты в чате с ботом вместе с таймером на оплату."
              >
                {o.status === 'awaiting_payment' && o.payment_deadline && (
                  <div className={s.countdown}>
                    <CountdownRing order={o} />
                  </div>
                )}
                <div className={s.formPad}>
                  <div className={s.ttl}>
                    <span>Время на оплату</span>
                    <Segmented<'15' | '30'>
                      items={[
                        { key: '15', label: '15 минут' },
                        { key: '30', label: '30 минут' },
                      ]}
                      value={minutes}
                      onChange={setMinutes}
                    />
                  </div>
                  <TextArea
                    placeholder="Банк, номер карты или счёта, получатель"
                    value={requisites}
                    onChange={(e) => setRequisites(e.target.value)}
                    rows={4}
                  />
                </div>
                <div className={s.actions}>
                  {settings.data?.default_requisites && requisites !== settings.data.default_requisites && (
                    <Button variant="gray" onClick={() => setRequisites(settings.data!.default_requisites)}>
                      Вставить реквизиты по умолчанию
                    </Button>
                  )}
                  <Button
                    loading={busy === 'requisites'}
                    disabled={!requisites.trim()}
                    onClick={() =>
                      run('requisites', { text: requisites, payment_minutes: Number(minutes) }, 'Реквизиты отправлены покупателю')
                    }
                  >
                    {o.status === 'awaiting_requisites' ? 'Отправить реквизиты' : 'Обновить реквизиты'}
                  </Button>
                </div>
              </Section>
            )}

            {o.status === 'payment_review' && (
              <Section title="Проверка оплаты">
                <div className={s.formPad}>
                  <Banner
                    tone="blue"
                    icon={<IconReceipt size={22} />}
                    title="Покупатель прислал чек"
                    text="PDF-чек в чате заказов. Проверьте поступление денег и подтвердите оплату."
                  />
                </div>
                {o.requisites && <CopyField label="Реквизиты" value={o.requisites} />}
                {rejecting && (
                  <div className={s.formPad}>
                    <TextArea
                      placeholder="Причина — её увидит покупатель (необязательно)"
                      value={reason}
                      onChange={(e) => setReason(e.target.value)}
                      rows={2}
                    />
                  </div>
                )}
                <div className={s.actions}>
                  {!rejecting && (
                    <Button loading={busy === 'approve'} onClick={() => run('approve', {}, 'Оплата подтверждена')}>
                      Подтвердить оплату
                    </Button>
                  )}
                  <Button
                    variant="gray"
                    loading={busy === 'reject'}
                    onClick={() =>
                      rejecting ? run('reject', { reason }, 'Покупатель попросит новый чек') : setRejecting(true)
                    }
                  >
                    {rejecting ? 'Отправить: чек не подходит' : 'Чек не подходит'}
                  </Button>
                </div>
              </Section>
            )}

            {o.status === 'paid' && (
              <div className={s.block}>
                <Button loading={busy === 'complete'} onClick={() => run('complete', {}, 'Заказ выполнен')}>
                  Заказ выполнен
                </Button>
              </div>
            )}

            <Section title="Состав заказа">
              {o.items.map((it) => (
                <div key={it.product_id} className={p.cartRow}>
                  <ProductArt icon={it.icon} gradient={it.gradient} imageUrl={it.image_url} size="thumb" />
                  <div className={p.cartInfo}>
                    <span className={p.cartName}>{it.name}</span>
                    <span className={p.cartPrice}>
                      {it.quantity} × {money(it.price, o.currency)}
                    </span>
                  </div>
                  <span className={p.itemSubtotal}>{money(it.subtotal, o.currency)}</span>
                </div>
              ))}
              {!!o.discount && (
                <div className={p.sumRow}>
                  <span>Промокод {o.promo_code}</span>
                  <span>−{money(o.discount, o.currency)}</span>
                </div>
              )}
              <div className={`${p.sumRow} ${p.sumTotal}`}>
                <span>Итого</span>
                <span>{money(o.total, o.currency)}</span>
              </div>
            </Section>

            <Section title="История">
              <Timeline order={o} />
            </Section>

            {o.customer.username && (
              <div className={s.block}>
                <Button variant="secondary" onClick={() => openTelegramLink(`https://t.me/${o.customer.username}`)}>
                  <IconChat size={18} />
                  Написать покупателю
                </Button>
              </div>
            )}

            {!['completed', 'cancelled', 'expired'].includes(o.status) && (
              <Button variant="destructive" loading={busy === 'cancel'} onClick={cancel}>
                Отменить заказ
              </Button>
            )}
          </>
        )}
      </div>
    </div>
  )
}
