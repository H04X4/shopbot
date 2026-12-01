import { useState } from 'react'
import { ApiError, api } from '../../api/client'
import type { Category } from '../../api/types'
import { Button, Section, Skeleton } from '../../components/Controls'
import { Field, Input, ListRow } from '../../components/Form'
import { IconPlus } from '../../components/Icons'
import { PageHeader } from '../../components/PageHeader'
import { ICON_KEYS, ProductIcon } from '../../components/ProductIcons'
import { Sheet } from '../../components/Sheet'
import { useToast } from '../../components/Toast'
import { confirm, haptic } from '../../lib/telegram'
import { useAsync } from '../../lib/useAsync'
import p from '../Pages.module.css'
import s from './Admin.module.css'
import type { AdminNav } from './routes'

export function AdminCategories({ nav }: { nav: AdminNav }) {
  const toast = useToast()
  const list = useAsync(() => api.admin.categories(), [])
  const [edit, setEdit] = useState<Partial<Category> | null>(null)
  const [saving, setSaving] = useState(false)

  const save = async () => {
    if (!edit) return
    setSaving(true)
    try {
      await api.admin.saveCategory(edit)
      haptic.notify('success')
      toast('Категория сохранена', 'success')
      setEdit(null)
      list.reload()
    } catch (e) {
      toast(e instanceof ApiError ? e.message : 'Не удалось сохранить', 'error')
    } finally {
      setSaving(false)
    }
  }

  const remove = async () => {
    if (!edit?.id || !(await confirm(`Удалить категорию «${edit.title}»?`))) return
    try {
      await api.admin.deleteCategory(edit.id)
      toast('Категория удалена', 'success')
      setEdit(null)
      list.reload()
    } catch (e) {
      toast(e instanceof ApiError ? e.message : 'Не удалось удалить', 'error')
    }
  }

  return (
    <div className={`${p.page} ${p.pushed}`}>
      <PageHeader
        title="Категории"
        onBack={nav.back}
        backLabel="Управление"
        trailing={
          <button type="button" className={s.navAdd} onClick={() => setEdit({ title: '', icon: 'box', sort: 0 })} aria-label="Добавить категорию">
            <IconPlus size={22} strokeWidth={2.2} />
          </button>
        }
      />
      <div className={p.content}>
        {!list.data ? (
          <Skeleton className={p.orderSkeleton} />
        ) : (
          <Section footer="Категории показываются в каталоге чипами над товарами. Пустые категории покупатель не видит.">
            {list.data.map((c) => (
              <ListRow
                key={c.id}
                icon={<ProductIcon name={c.icon} size={18} />}
                tint="#5ac8fa"
                title={c.title}
                subtitle={`${c.products_count ?? 0} товаров`}
                onClick={() => setEdit(c)}
              />
            ))}
            {list.data.length === 0 && <p className={p.muted}>Категорий пока нет</p>}
          </Section>
        )}
      </div>

      <Sheet open={!!edit} onClose={() => setEdit(null)} label="Категория">
        {edit && (
          <div className={s.sheetBody}>
            <h2 className={s.sheetTitle}>{edit.id ? 'Категория' : 'Новая категория'}</h2>
            <Section>
              <Field label="Название">
                <Input value={edit.title ?? ''} onChange={(e) => setEdit({ ...edit, title: e.target.value })} placeholder="Например, Аксессуары" maxLength={40} />
              </Field>
              <Field label="Порядок" hint="Меньше — левее в списке категорий.">
                <Input inputMode="numeric" value={String(edit.sort ?? 0)} onChange={(e) => setEdit({ ...edit, sort: Number(e.target.value.replace(/\D/g, '')) || 0 })} />
              </Field>
            </Section>
            <Section title="Иконка">
              <div className={s.iconGrid}>
                {ICON_KEYS.map((key) => (
                  <button
                    key={key}
                    type="button"
                    className={s.iconCell}
                    data-active={edit.icon === key}
                    onClick={() => setEdit({ ...edit, icon: key })}
                    aria-label={key}
                  >
                    <ProductIcon name={key} size={24} />
                  </button>
                ))}
              </div>
            </Section>
            <div className={s.actions}>
              <Button onClick={save} loading={saving} disabled={!edit.title?.trim()}>
                Сохранить
              </Button>
              {edit.id && (
                <Button variant="destructive" onClick={remove}>
                  Удалить категорию
                </Button>
              )}
            </div>
          </div>
        )}
      </Sheet>
    </div>
  )
}
