import { useEffect, useState } from 'react'
import { ApiError, api } from '../../api/client'
import type { Product } from '../../api/types'
import { Button, Chips, Section, Skeleton } from '../../components/Controls'
import { Field, Input, MoneyInput, Switch, TextArea } from '../../components/Form'
import { PageHeader } from '../../components/PageHeader'
import { ProductArt } from '../../components/ProductArt'
import { ICON_KEYS, ProductIcon } from '../../components/ProductIcons'
import { Specs } from '../../components/Specs'
import { useToast } from '../../components/Toast'
import { money } from '../../lib/format'
import { confirm, haptic } from '../../lib/telegram'
import { useAsync } from '../../lib/useAsync'
import p from '../Pages.module.css'
import s from './Admin.module.css'
import { BADGES, PALETTES } from './palette'
import { PhotoManager } from './PhotoManager'
import type { AdminNav } from './routes'

const EMPTY: Partial<Product> = {
  name: '',
  subtitle: '',
  description: '',
  price: 0,
  old_price: 0,
  icon: 'box',
  gradient: PALETTES[0],
  badge: '',
  image_url: '',
  in_stock: true,
  is_active: true,
  sort: 0,
}

export function AdminProductEdit({ nav, id }: { nav: AdminNav; id?: number }) {
  const toast = useToast()
  const categories = useAsync(() => api.admin.categories(), [])
  const existing = useAsync(() => (id ? api.admin.product(id) : Promise.resolve(null)), [id])
  const [draft, setDraft] = useState<Partial<Product> | null>(id ? null : EMPTY)
  const [saving, setSaving] = useState(false)

  useEffect(() => {
    if (existing.data) setDraft(existing.data)
  }, [existing.data])

  // New product: preselect the first category.
  useEffect(() => {
    if (!id && draft && !draft.category_id && categories.data?.length) {
      setDraft((d) => ({ ...d, category_id: categories.data![0].id }))
    }
  }, [id, draft, categories.data])

  if (!draft || !categories.data) {
    return (
      <div className={`${p.page} ${p.pushed}`}>
        <PageHeader title={id ? 'Товар' : 'Новый товар'} onBack={nav.back} backLabel="Товары" />
        <div className={p.content}>
          <Skeleton className={p.heroSkeleton} />
        </div>
      </div>
    )
  }

  const set = <K extends keyof Product>(key: K, value: Product[K]) => setDraft((d) => ({ ...d, [key]: value }))

  const save = async () => {
    setSaving(true)
    try {
      const saved = await api.admin.saveProduct({ ...draft, old_price: draft.old_price || 0 })
      haptic.notify('success')
      toast(id ? 'Изменения сохранены' : 'Товар добавлен', 'success')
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
    if (!id || !(await confirm(`Удалить «${draft.name}» из каталога?`))) return
    try {
      await api.admin.deleteProduct(id)
      haptic.notify('success')
      toast('Товар удалён', 'success')
      nav.back()
    } catch (e) {
      toast(e instanceof ApiError ? e.message : 'Не удалось удалить', 'error')
    }
  }

  return (
    <div className={`${p.page} ${p.pushed}`}>
      <PageHeader title={id ? 'Товар' : 'Новый товар'} onBack={nav.back} backLabel="Товары" />
      <div className={p.content}>
        <div className={s.preview}>
          <ProductArt
            icon={draft.icon}
            gradient={draft.gradient}
            imageUrl={draft.images?.[0] || draft.image_url || undefined}
            size="card"
            dim={!draft.in_stock}
          />
          <div className={s.previewText}>
            <strong>{draft.name || 'Название товара'}</strong>
            {draft.subtitle && <span>{draft.subtitle}</span>}
            <span className={s.previewPrice}>
              {money(draft.price ?? 0)}
              {!!draft.old_price && <s>{money(draft.old_price)}</s>}
            </span>
            {draft.badge && <span className={s.flagBlue}>{draft.badge}</span>}
          </div>
        </div>

        <Section title={`Фото · ${draft.images?.length ?? 0}`}>
          <PhotoManager images={draft.images ?? []} onChange={(images) => set('images', images)} />
        </Section>

        <Section title="Основное">
          <Field label="Название">
            <Input value={draft.name ?? ''} onChange={(e) => set('name', e.target.value)} placeholder="Например, Наушники Air Pro" maxLength={120} />
          </Field>
          <Field label="Короткое описание">
            <Input value={draft.subtitle ?? ''} onChange={(e) => set('subtitle', e.target.value)} placeholder="Видно в карточке под названием" maxLength={120} />
          </Field>
          <Field label="Бренд">
            <Input value={draft.brand ?? ''} onChange={(e) => set('brand', e.target.value)} placeholder="Например, Apple" maxLength={60} />
          </Field>
          <Field label="Подробное описание">
            <TextArea value={draft.description ?? ''} onChange={(e) => set('description', e.target.value)} placeholder="Показывается при открытии товара" maxLength={5000} rows={6} />
          </Field>
        </Section>

        <Section title="Цена">
          <Field label="Цена">
            <MoneyInput value={draft.price ?? 0} onChange={(v) => set('price', v)} />
          </Field>
          <Field label="Старая цена" hint="Для скидки: укажите больше текущей — в каталоге она будет зачёркнута.">
            <MoneyInput value={draft.old_price ?? 0} onChange={(v) => set('old_price', v)} placeholder="не указана" />
          </Field>
        </Section>

        <Section title="Категория">
          <div className={s.formPad}>
            <Chips
              items={categories.data.map((c) => ({ key: String(c.id), label: c.title, icon: c.icon }))}
              active={String(draft.category_id ?? '')}
              onChange={(k) => set('category_id', Number(k))}
            />
          </div>
        </Section>

        <Section title="Иконка">
          <div className={s.iconGrid}>
            {ICON_KEYS.map((key) => (
              <button
                key={key}
                type="button"
                className={s.iconCell}
                data-active={draft.icon === key}
                onClick={() => {
                  haptic.select()
                  set('icon', key)
                }}
                aria-label={key}
              >
                <ProductIcon name={key} size={24} />
              </button>
            ))}
          </div>
        </Section>

        <Section title="Цвет карточки">
          <div className={s.palette}>
            {PALETTES.map((pair) => (
              <button
                key={pair.join()}
                type="button"
                className={s.swatch}
                data-active={draft.gradient?.join() === pair.join()}
                style={{ background: `linear-gradient(150deg, ${pair[0]}, ${pair[1]})` }}
                onClick={() => {
                  haptic.select()
                  set('gradient', pair)
                }}
                aria-label={pair.join(' → ')}
              />
            ))}
          </div>
        </Section>

        <Section title="Бейдж">
          <Field label="Бейдж">
            <Input value={draft.badge ?? ''} onChange={(e) => set('badge', e.target.value)} placeholder="Без бейджа" maxLength={16} />
          </Field>
          <div className={s.badgeChips}>
            {BADGES.map((b) => (
              <button key={b} type="button" className={s.badgeChip} onClick={() => set('badge', draft.badge === b ? '' : b)}>
                {b}
              </button>
            ))}
          </div>
        </Section>

        {!!draft.specs?.length && (
          <Section
            title="Характеристики"
            footer={draft.source?.startsWith('mvideo:') ? 'Загружены с М.Видео вместе с товаром.' : undefined}
          >
            <div className={s.formPad}>
              <Specs groups={draft.specs} preview={1} />
            </div>
            <div className={s.actions}>
              <Button variant="gray" onClick={() => set('specs', [])}>
                Убрать характеристики
              </Button>
            </div>
          </Section>
        )}

        <Section title="Наличие">
          <Switch label="В наличии" checked={!!draft.in_stock} onChange={(v) => set('in_stock', v)} />
          <Switch label="Показывать в каталоге" checked={!!draft.is_active} onChange={(v) => set('is_active', v)} />
          <Field label="Порядок в каталоге" hint="Меньше — выше в списке.">
            <Input inputMode="numeric" value={String(draft.sort ?? 0)} onChange={(e) => set('sort', Number(e.target.value.replace(/\D/g, '')) || 0)} />
          </Field>
        </Section>

        <div className={s.saveBar}>
          <Button onClick={save} loading={saving} disabled={!draft.name?.trim() || !draft.price}>
            {id ? 'Сохранить' : 'Добавить товар'}
          </Button>
        </div>

        {id && (
          <Button variant="destructive" onClick={remove}>
            Удалить товар
          </Button>
        )}
      </div>
    </div>
  )
}
