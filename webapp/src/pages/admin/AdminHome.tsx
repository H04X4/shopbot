import { useState } from 'react'
import { api } from '../../api/client'
import type { SeenUser } from '../../api/types'
import { BarChart, RevenueChart, StatTile } from '../../components/Charts'
import { Button, Section, Segmented, Skeleton } from '../../components/Controls'
import { Banner, ListRow } from '../../components/Form'
import {
  IconAlert,
  IconBox,
  IconCard,
  IconClock,
  IconDownload,
  IconFolder,
  IconReceipt,
  IconSend,
  IconTag,
  IconUsers,
} from '../../components/Icons'
import { PageHeader } from '../../components/PageHeader'
import { ProductArt } from '../../components/ProductArt'
import { dateTime, money, plural } from '../../lib/format'
import { openTelegramLink } from '../../lib/telegram'
import { useAsync } from '../../lib/useAsync'
import { useApp } from '../../store/app'
import p from '../Pages.module.css'
import s from './Admin.module.css'
import type { AdminNav } from './routes'

type Range = 'today' | 'week' | 'month'

const RANGE_LABEL: Record<Range, string> = { today: 'сегодня', week: 'за неделю', month: 'за 30 дней' }

const percent = (part: number, whole: number) => (whole > 0 ? `${Math.round((part / whole) * 100)}%` : '—')

export function AdminHome({ nav }: { nav: AdminNav }) {
  const { config } = useApp()
  const [range, setRange] = useState<Range>('today')
  const stats = useAsync(() => api.admin.stats(), [], { interval: 15000 })
  const users = useAsync(() => api.admin.userStats(), [], { interval: 30000 })
  const chat = useAsync(() => api.admin.chat(), [])
  const st = stats.data
  const us = users.data
  const by = st?.by_status ?? {}
  const sales = st?.[range]
  const audience = us?.[range]

  return (
    <div className={p.page}>
      <PageHeader title="Управление" subtitle={config.shop_name} />
      <div className={p.content}>
        {chat.data && !chat.data.connected && (
          <Banner
            tone="orange"
            icon={<IconAlert size={22} />}
            title="Чат для заказов не подключён"
            text="Подключите группу — туда будут приходить новые заказы с кнопками и чеки покупателей."
            action={
              <Button variant="primary" className={s.smallBtn} onClick={() => nav.push({ name: 'chat' })}>
                Подключить чат
              </Button>
            }
          />
        )}

        <div className={s.rangeBar}>
          <Segmented<Range>
            items={[
              { key: 'today', label: 'Сегодня' },
              { key: 'week', label: 'Неделя' },
              { key: 'month', label: 'Месяц' },
            ]}
            value={range}
            onChange={setRange}
          />
        </div>

        <h2 className={s.groupTitle}>Продажи</h2>
        {!sales ? (
          <div className={s.kpis}>
            {[0, 1, 2, 3].map((i) => (
              <Skeleton key={i} className={s.kpiSkeleton} />
            ))}
          </div>
        ) : (
          <div className={s.kpis} key={`sales-${range}`}>
            <StatTile accent label={`Выручка ${RANGE_LABEL[range]}`} value={money(sales.revenue)} hint={`${sales.paid} оплачено`} />
            <StatTile label="Заказов" value={String(sales.orders)} hint={`оплачено ${percent(sales.paid, sales.orders)}`} />
            <StatTile label="Средний чек" value={money(sales.avg_check)} hint={`${sales.buyers} ${plural(sales.buyers, 'покупатель', 'покупателя', 'покупателей')}`} />
            <StatTile label="Оформляли заказ" value={String(sales.customers)} hint={plural(sales.customers, 'человек', 'человека', 'человек')} />
          </div>
        )}
        {st && (
          <div className={s.block}>
            <RevenueChart days={st.daily} />
          </div>
        )}

        <h2 className={s.groupTitle}>Пользователи</h2>
        {!audience || !us ? (
          <div className={s.kpis}>
            {[0, 1, 2, 3].map((i) => (
              <Skeleton key={i} className={s.kpiSkeleton} />
            ))}
          </div>
        ) : (
          <div className={s.kpis} key={`users-${range}`}>
            <StatTile label="Новые" value={String(audience.new)} hint={`впервые ${RANGE_LABEL[range]}`} />
            <StatTile label="Активные" value={String(audience.active)} hint="открывали магазин или бота" />
            <StatTile label="Покупатели" value={String(sales?.buyers ?? 0)} hint="оплатили заказ" />
            <StatTile label="Конверсия" value={percent(sales?.buyers ?? 0, audience.active)} hint={`всего пользователей ${us.total}`} />
          </div>
        )}
        {us && (
          <div className={s.block}>
            <BarChart
              title={`Активные пользователи · ${us.daily.length} дн.`}
              total={`${us.month.active} за 30 дней`}
              format={(v) => `${v} ${plural(v, 'человек', 'человека', 'человек')}`}
              bars={us.daily.map((d) => ({ date: d.date, value: d.active, note: `новых: ${d.new}` }))}
            />
          </div>
        )}

        <Section title="Требуют внимания">
          <ListRow
            icon={<IconSend size={18} />}
            tint="var(--accent)"
            title="Ждут реквизитов"
            badge={by.awaiting_requisites}
            value={by.awaiting_requisites ? undefined : '0'}
            onClick={() => nav.push({ name: 'orders', filter: 'action' })}
          />
          <ListRow
            icon={<IconReceipt size={18} />}
            tint="var(--indigo)"
            title="Чеки на проверке"
            badge={by.payment_review}
            value={by.payment_review ? undefined : '0'}
            onClick={() => nav.push({ name: 'orders', filter: 'action' })}
          />
          <ListRow
            icon={<IconClock size={18} />}
            tint="var(--orange)"
            title="Ждут оплаты"
            value={String(by.awaiting_payment ?? 0)}
            onClick={() => nav.push({ name: 'orders', filter: 'active' })}
          />
        </Section>

        <Section title="Магазин">
          <ListRow
            icon={<IconBox size={18} />}
            tint="var(--green)"
            title="Все заказы"
            value={st ? String(st.total.orders) : undefined}
            onClick={() => nav.push({ name: 'orders', filter: 'all' })}
          />
          <ListRow icon={<IconTag size={18} />} tint="#ff2d55" title="Товары и цены" onClick={() => nav.push({ name: 'products' })} />
          <ListRow icon={<IconFolder size={18} />} tint="#5ac8fa" title="Категории" onClick={() => nav.push({ name: 'categories' })} />
          <ListRow
            icon={<IconTag size={18} />}
            tint="var(--orange)"
            title="Промокоды"
            subtitle="Первый заказ, скидки, одноразовые коды"
            onClick={() => nav.push({ name: 'promos' })}
          />
          <ListRow
            icon={<IconDownload size={18} />}
            tint="var(--indigo)"
            title="Импорт товаров"
            subtitle="М.Видео, DEVON, Л'Этуаль: фото, описание, характеристики"
            onClick={() => nav.push({ name: 'import' })}
          />
        </Section>

        <Section title="Настройки">
          <ListRow
            icon={<IconSend size={18} />}
            tint="#30b0c7"
            title="Чат для заказов"
            value={chat.data ? (chat.data.connected?.title ?? 'Не подключён') : undefined}
            onClick={() => nav.push({ name: 'chat' })}
          />
          <ListRow icon={<IconCard size={18} />} tint="var(--orange)" title="Оплата и реквизиты" onClick={() => nav.push({ name: 'settings' })} />
          <ListRow icon={<IconUsers size={18} />} tint="#8e8e93" title="Администраторы" onClick={() => nav.push({ name: 'admins' })} />
        </Section>

        {!!st?.top_products.length && (
          <Section title="Хиты продаж · 30 дней">
            {st.top_products.map((t, i) => (
              <div key={t.product_id} className={s.topRow}>
                <span className={s.topRank}>{i + 1}</span>
                <ProductArt icon={t.icon} gradient={t.gradient} size="mini" />
                <span className={s.topName}>{t.name}</span>
                <span className={s.topValue}>
                  <strong>{money(t.revenue)}</strong>
                  <span>{t.quantity} шт.</span>
                </span>
              </div>
            ))}
          </Section>
        )}

        {!!us?.recent.length && (
          <Section title="Новые пользователи" footer="Нажмите на пользователя с @username, чтобы написать ему.">
            {us.recent.map((u) => (
              <UserRow key={u.user_id} u={u} />
            ))}
          </Section>
        )}
      </div>
    </div>
  )
}

function UserRow({ u }: { u: SeenUser }) {
  const name = [u.first_name, u.last_name].filter(Boolean).join(' ') || `ID ${u.user_id}`
  const source = u.source === 'bot' ? 'пришёл через бота' : 'открыл магазин'
  return (
    <ListRow
      icon={<span className={s.initial}>{name.slice(0, 1).toUpperCase()}</span>}
      tint="linear-gradient(150deg, #64d2ff, #0a84ff)"
      title={u.username ? `${name} · @${u.username}` : name}
      subtitle={`${dateTime(u.first_seen)} · ${source} · визитов: ${u.visits}`}
      onClick={u.username ? () => openTelegramLink(`https://t.me/${u.username}`) : undefined}
    />
  )
}
