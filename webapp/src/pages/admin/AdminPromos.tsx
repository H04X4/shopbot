import { useEffect, useState } from 'react'
import { ApiError, api } from '../../api/client'
import type { Promo } from '../../api/types'
import { Button, EmptyState, Section, Segmented, Skeleton } from '../../components/Controls'
import { Field, Input, ListRow, MoneyInput, Switch } from '../../components/Form'
import { IconCopy, IconPlus, IconTag } from '../../components/Icons'
import { PageHeader } from '../../components/PageHeader'
import { useToast } from '../../components/Toast'
import { money } from '../../lib/format'
import { promoLabel } from '../../lib/promo'
import { confirm, haptic } from '../../lib/telegram'
import { useAsync } from '../../lib/useAsync'
import p from '../Pages.module.css'
import s from './Admin.module.css'
import type { AdminNav } from './routes'

/** Short description of promo conditions. */
function terms(x: Promo): string {
  const parts = [promoLabel(x.kind, x.value)]
  if (x.first_order_only) parts.push('первый заказ')
  if (x.min_order) parts.push(`от ${money(x.min_order)}`)
  if (x.expires_at) parts.push(`до ${new Date(x.expires_at).toLocaleDateString('ru-RU')}`)
  return parts.join(' · ')
}

async function copy(text: string, toast: (t: string, tone?: 'success' | 'error') => void, what: string) {
  try {
    await navigator.clipboard.writeText(text)
    haptic.notify('success')
    toast(`${what} скопирован${what.endsWith('ы') ? 'ы' : ''}`, 'success')
  } catch {
    toast('Не удалось скопировать', 'error')
  }
}

export function AdminPromos({ nav }: { nav: AdminNav }) {
  const list = useAsync(() => api.admin.promos(), [])
  const promos = list.data?.promos ?? []
  const batches = list.data?.batches ?? []

  return (
    <div className={`${p.page} ${p.pushed}`}>
      <PageHeader
        title="Промокоды"
        onBack={nav.back}
        backLabel="Управление"
        trailing={
          <button type="button" className={s.navAdd} onClick={() => nav.push({ name: 'promo' })} aria-label="Создать промокод">
            <IconPlus size={22} strokeWidth={2.2} />
          </button>
        }
      />
      <div className={p.content}>
        {!list.data ? (
          <Skeleton className={p.orderSkeleton} />
        ) : promos.length === 0 && batches.length === 0 ? (
          <EmptyState
            icon={<IconTag size={40} />}
            title="Промокодов пока нет"
            text="Например, скидка 10% на первый заказ или пачка одноразовых кодов для рассылки."
            action={<Button onClick={() => nav.push({ name: 'promo' })}>Создать промокод</Button>}
          />
        ) : (
          <>
            {promos.length > 0 && (
              <Section title="Коды">
                {promos.map((x) => (
                  <ListRow
                    key={x.id}
                    icon={<IconTag size={18} />}
                    tint={x.is_active ? 'var(--green)' : '#8e8e93'}
                    title={<span className={s.promoCodeTitle}>{x.code}</span>}
                    subtitle={`${x.is_active ? '' : 'выключен · '}${terms(x)}`}
                    value={`${x.uses ?? 0}${x.max_uses ? `/${x.max_uses}` : ''}`}
                    onClick={() => nav.push({ name: 'promo', id: x.id })}
                  />
                ))}
              </Section>
            )}
            {batches.length > 0 && (
              <Section title="Пачки одноразовых кодов">
                {batches.map((b) => (
                  <ListRow
                    key={b.batch}
                    icon={<IconCopy size={18} />}
                    tint={b.template.is_active ? 'var(--indigo)' : '#8e8e93'}
                    title={b.batch}
                    subtitle={`${b.count} кодов · ${terms(b.template)}`}
                    value={`${b.used}/${b.count}`}
                    onClick={() => nav.push({ name: 'promoBatch', batch: b.batch })}
                  />
                ))}
              </Section>
            )}
            <p className={p.muted}>Справа — сколько раз код применили в заказах. Отменённые заказы не считаются.</p>
          </>
        )}
      </div>
    </div>
  )
}

type Mode = 'single' | 'batch'
type Kind = Promo['kind']

const EMPTY: Partial<Promo> = {
  code: '',
  title: '',
  kind: 'percent',
  value: 10,
  max_discount: 0,
  min_order: 0,
  first_order_only: false,
  max_uses: 0,
  per_customer: 1,
  is_active: true,
  show_in_shop: false,
  expires_at: null,
}

const PRESETS: { label: string; mode: Mode; promo: Partial<Promo>; count?: number; prefix?: string }[] = [
  {
    label: 'Первый заказ −10%',
    mode: 'single',
    promo: { code: 'WELCOME10', title: 'Скидка 10% на первый заказ', kind: 'percent', value: 10, first_order_only: true, show_in_shop: true },
  },
  {
    label: '−500 ₽ от 3 000 ₽',
    mode: 'single',
    promo: { code: 'MINUS500', title: 'Скидка 500 ₽ на заказ от 3 000 ₽', kind: 'fixed', value: 50000, min_order: 300000 },
  },
  {
    label: '20 одноразовых −15%',
    mode: 'batch',
    count: 20,
    prefix: 'GIFT',
    promo: { title: 'Подарочный промокод', kind: 'percent', value: 15 },
  },
]

/** "2026-10-31" ↔ end of that day in local time. */
const toDateInput = (iso?: string | null) => (iso ? new Date(iso).toLocaleDateString('sv-SE') : '')
const fromDateInput = (v: string) => (v ? new Date(`${v}T23:59:59`).toISOString() : null)

export function AdminPromoEdit({ nav, id }: { nav: AdminNav; id?: number }) {
  const toast = useToast()
  const existing = useAsync(() => (id ? api.admin.promo(id) : Promise.resolve(null)), [id])
  const [draft, setDraft] = useState<Partial<Promo> | null>(id ? null : EMPTY)
  const [mode, setMode] = useState<Mode>('single')
  const [count, setCount] = useState('20')
  const [prefix, setPrefix] = useState('')
  const [saving, setSaving] = useState(false)

  useEffect(() => {
    if (existing.data) setDraft(existing.data)
  }, [existing.data])

  if (!draft) {
    return (
      <div className={`${p.page} ${p.pushed}`}>
        <PageHeader title="Промокод" onBack={nav.back} backLabel="Промокоды" />
        <div className={p.content}>
          <Skeleton className={p.heroSkeleton} />
        </div>
      </div>
    )
  }

  const set = <K extends keyof Promo>(key: K, value: Promo[K]) => setDraft((d) => ({ ...d, [key]: value }))
  const isBatchCode = !!draft.batch
  const batchMode = !id && mode === 'batch'

  const randomCode = () => {
    const alphabet = 'ABCDEFGHJKLMNPQRSTUVWXYZ23456789'
    const code = Array.from(crypto.getRandomValues(new Uint8Array(8)), (b) => alphabet[b & 31]).join('')
    set('code', code)
  }

  const save = async () => {
    setSaving(true)
    try {
      if (batchMode) {
        const created = await api.admin.generatePromos({ count: Number(count) || 0, prefix, template: draft })
        haptic.notify('success')
        toast(`Создано кодов: ${created.length}`, 'success')
        nav.back()
        if (created[0]?.batch) nav.push({ name: 'promoBatch', batch: created[0].batch })
        return
      }
      const saved = await api.admin.savePromo(draft)
      haptic.notify('success')
      toast(id ? 'Промокод сохранён' : `Промокод ${saved.code} создан`, 'success')
      if (!id) nav.back()
      else setDraft(saved)
    } catch (e) {
      haptic.notify('error')
      toast(e instanceof ApiError ? e.message : 'Не удалось сохранить', 'error')
    } finally {
      setSaving(false)
    }
  }

  const remove = async () => {
    if (!id || !(await confirm(`Удалить промокод ${draft.code}?`))) return
    try {
      await api.admin.deletePromo(id)
      toast('Промокод удалён', 'success')
      nav.back()
    } catch (e) {
      toast(e instanceof ApiError ? e.message : 'Не удалось удалить', 'error')
    }
  }

  return (
    <div className={`${p.page} ${p.pushed}`}>
      <PageHeader title={id ? draft.code || 'Промокод' : 'Новый промокод'} onBack={nav.back} backLabel="Промокоды" />
      <div className={p.content}>
        {!id && (
          <>
            <div className={s.badgeChips} style={{ padding: '0 0 14px' }}>
              {PRESETS.map((pr) => (
                <button
                  key={pr.label}
                  type="button"
                  className={s.badgeChip}
                  onClick={() => {
                    haptic.select()
                    setMode(pr.mode)
                    setDraft({ ...EMPTY, ...pr.promo })
                    if (pr.count) setCount(String(pr.count))
                    if (pr.prefix) setPrefix(pr.prefix)
                  }}
                >
                  {pr.label}
                </button>
              ))}
            </div>
            <div className={s.block}>
              <Segmented<Mode>
                items={[
                  { key: 'single', label: 'Один код для всех' },
                  { key: 'batch', label: 'Пачка одноразовых' },
                ]}
                value={mode}
                onChange={setMode}
              />
            </div>
          </>
        )}

        {id && (
          <Section title="Статистика">
            <div className={s.promoStats}>
              <div>
                <strong>{draft.uses ?? 0}</strong>
                <span>применили</span>
              </div>
              <div>
                <strong>{draft.paid_uses ?? 0}</strong>
                <span>оплатили</span>
              </div>
              <div>
                <strong>{money(draft.discount_total ?? 0)}</strong>
                <span>скидок дано</span>
              </div>
            </div>
          </Section>
        )}

        <Section title={batchMode ? 'Коды' : 'Код'} footer={batchMode ? 'Каждый код можно использовать один раз. После создания их можно скопировать списком.' : undefined}>
          {batchMode ? (
            <>
              <Field label="Сколько кодов">
                <Input inputMode="numeric" value={count} onChange={(e) => setCount(e.target.value.replace(/\D/g, ''))} />
              </Field>
              <Field label="Префикс (необязательно)" hint="Например, GIFT → GIFT-7K2QX9AB">
                <Input value={prefix} onChange={(e) => setPrefix(e.target.value.toUpperCase())} maxLength={12} />
              </Field>
            </>
          ) : (
            <div className={s.linkRow} style={{ padding: '10px 12px 10px 16px', borderTop: 0 }}>
              <Input
                value={draft.code ?? ''}
                onChange={(e) => set('code', e.target.value.toUpperCase())}
                placeholder="Например, WELCOME10"
                maxLength={32}
                className={s.promoCodeTitle}
              />
              <Button variant="secondary" className={s.smallBtn} onClick={randomCode} disabled={isBatchCode}>
                Сгенерировать
              </Button>
            </div>
          )}
          <Field label="Описание" hint={draft.show_in_shop ? 'Покупатели увидят его на плашке в каталоге.' : undefined}>
            <Input value={draft.title ?? ''} onChange={(e) => set('title', e.target.value)} placeholder="Например, Скидка на первый заказ" maxLength={80} />
          </Field>
        </Section>

        <Section title="Скидка">
          <div className={s.formPad}>
            <Segmented<Kind>
              items={[
                { key: 'percent', label: 'Процент' },
                { key: 'fixed', label: 'Сумма в ₽' },
              ]}
              value={draft.kind ?? 'percent'}
              onChange={(k) => setDraft((d) => ({ ...d, kind: k, value: k === 'percent' ? 10 : 50000 }))}
            />
          </div>
          {draft.kind === 'percent' ? (
            <>
              <Field label="Скидка, %">
                <Input inputMode="numeric" value={String(draft.value ?? '')} onChange={(e) => set('value', Number(e.target.value.replace(/\D/g, '')) || 0)} />
              </Field>
              <Field label="Не больше (необязательно)" hint="Потолок скидки в рублях для дорогих заказов.">
                <MoneyInput value={draft.max_discount ?? 0} onChange={(v) => set('max_discount', v)} placeholder="без ограничения" />
              </Field>
            </>
          ) : (
            <Field label="Скидка">
              <MoneyInput value={draft.value ?? 0} onChange={(v) => set('value', v)} />
            </Field>
          )}
        </Section>

        <Section title="Условия">
          <Switch label="Только на первый заказ" checked={!!draft.first_order_only} onChange={(v) => set('first_order_only', v)} />
          <Field label="Минимальная сумма заказа">
            <MoneyInput value={draft.min_order ?? 0} onChange={(v) => set('min_order', v)} placeholder="любая" />
          </Field>
          {!batchMode && !isBatchCode && (
            <>
              <Field label="Сколько раз можно использовать всего" hint="Пусто — без ограничений.">
                <Input
                  inputMode="numeric"
                  value={draft.max_uses ? String(draft.max_uses) : ''}
                  placeholder="без ограничений"
                  onChange={(e) => set('max_uses', Number(e.target.value.replace(/\D/g, '')) || 0)}
                />
              </Field>
              <Field label="Одному покупателю" hint="Сколько раз один человек может применить код. Пусто — без ограничений.">
                <Input
                  inputMode="numeric"
                  value={draft.per_customer ? String(draft.per_customer) : ''}
                  placeholder="без ограничений"
                  onChange={(e) => set('per_customer', Number(e.target.value.replace(/\D/g, '')) || 0)}
                />
              </Field>
            </>
          )}
          <Field label="Действует до (необязательно)">
            <Input type="date" value={toDateInput(draft.expires_at)} onChange={(e) => set('expires_at', fromDateInput(e.target.value))} />
          </Field>
        </Section>

        <Section title="Видимость">
          <Switch label="Промокод включён" checked={!!draft.is_active} onChange={(v) => set('is_active', v)} />
          {!batchMode && !isBatchCode && (
            <Switch label="Показывать в магазине" checked={!!draft.show_in_shop} onChange={(v) => set('show_in_shop', v)} />
          )}
        </Section>

        <div className={s.saveBar}>
          <Button onClick={save} loading={saving}>
            {batchMode ? `Создать ${Number(count) || 0} кодов` : id ? 'Сохранить' : 'Создать промокод'}
          </Button>
        </div>

        {id && (
          <Button variant="destructive" onClick={remove}>
            Удалить промокод
          </Button>
        )}
      </div>
    </div>
  )
}

/** All codes of a generated batch, with "copy all". */
export function AdminPromoBatch({ nav, batch }: { nav: AdminNav; batch: string }) {
  const toast = useToast()
  const codes = useAsync(() => api.admin.promoBatch(batch), [batch])
  const list = codes.data ?? []
  const free = list.filter((c) => !c.uses)
  const used = list.length - free.length

  const remove = async () => {
    if (!(await confirm('Удалить неиспользованные коды и выключить пачку?'))) return
    try {
      await api.admin.deletePromoBatch(batch)
      toast('Пачка выключена', 'success')
      nav.back()
    } catch (e) {
      toast(e instanceof ApiError ? e.message : 'Не получилось', 'error')
    }
  }

  return (
    <div className={`${p.page} ${p.pushed}`}>
      <PageHeader title={batch} subtitle={list.length ? `${list.length} кодов · использовано ${used}` : undefined} onBack={nav.back} backLabel="Промокоды" />
      <div className={p.content}>
        {!codes.data ? (
          <Skeleton className={p.orderSkeleton} />
        ) : (
          <>
            {list[0] && <p className={s.batchTerms}>{terms(list[0])}</p>}
            <div className={s.actions} style={{ padding: '0 0 22px' }}>
              <Button onClick={() => copy(free.map((c) => c.code).join('\n'), toast, 'Свободные коды')} disabled={!free.length}>
                <IconCopy size={18} />
                Скопировать свободные ({free.length})
              </Button>
            </div>
            <Section title="Коды">
              {list.map((c) => (
                <button key={c.id} type="button" className={s.codeRow} onClick={() => copy(c.code, toast, 'Код')}>
                  <span className={s.promoCodeTitle} data-used={!!c.uses}>
                    {c.code}
                  </span>
                  <span className={s.codeState}>{c.uses ? (c.paid_uses ? 'оплачен' : 'применён') : 'свободен'}</span>
                </button>
              ))}
            </Section>
            <Button variant="destructive" onClick={remove}>
              Удалить неиспользованные
            </Button>
          </>
        )}
      </div>
    </div>
  )
}
