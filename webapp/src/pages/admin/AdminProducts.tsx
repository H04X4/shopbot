import { useMemo, useState } from 'react'
import { api } from '../../api/client'
import type { Product } from '../../api/types'
import { Button, EmptyState, SearchField, Section, Skeleton } from '../../components/Controls'
import { IconPlus, IconTag } from '../../components/Icons'
import { PageHeader } from '../../components/PageHeader'
import { ProductArt } from '../../components/ProductArt'
import { money } from '../../lib/format'
import { useAsync } from '../../lib/useAsync'
import p from '../Pages.module.css'
import s from './Admin.module.css'
import type { AdminNav } from './routes'

export function AdminProducts({ nav }: { nav: AdminNav }) {
  const products = useAsync(() => api.admin.products(), [])
  const categories = useAsync(() => api.admin.categories(), [])
  const [query, setQuery] = useState('')

  const groups = useMemo(() => {
    const q = query.trim().toLowerCase()
    const list = (products.data ?? []).filter((x) => !q || x.name.toLowerCase().includes(q))
    const cats = categories.data ?? []
    const byCat = new Map<number, Product[]>()
    for (const prod of list) byCat.set(prod.category_id, [...(byCat.get(prod.category_id) ?? []), prod])
    return cats
      .map((c) => ({ category: c, items: byCat.get(c.id) ?? [] }))
      .filter((g) => g.items.length > 0)
  }, [products.data, categories.data, query])

  const add = (
    <button type="button" className={s.navAdd} onClick={() => nav.push({ name: 'product' })} aria-label="Добавить товар">
      <IconPlus size={22} strokeWidth={2.2} />
    </button>
  )

  return (
    <div className={`${p.page} ${p.pushed}`}>
      <PageHeader
        title="Товары"
        subtitle={products.data ? `${products.data.length} в каталоге` : undefined}
        onBack={nav.back}
        backLabel="Управление"
        trailing={add}
      />
      <div className={p.content}>
        <div className={s.toolbar}>
          <SearchField value={query} onChange={setQuery} />
        </div>

        {!products.data || !categories.data ? (
          <Skeleton className={p.orderSkeleton} />
        ) : categories.data.length === 0 ? (
          <EmptyState
            icon={<IconTag size={40} />}
            title="Сначала создайте категорию"
            text="Товары в каталоге сгруппированы по категориям."
            action={<Button onClick={() => nav.push({ name: 'categories' })}>Создать категорию</Button>}
          />
        ) : groups.length === 0 ? (
          <EmptyState
            icon={<IconTag size={40} />}
            title={query ? 'Ничего не нашлось' : 'Товаров пока нет'}
            action={!query ? <Button onClick={() => nav.push({ name: 'product' })}>Добавить товар</Button> : undefined}
          />
        ) : (
          groups.map((g) => (
            <Section key={g.category.id} title={g.category.title}>
              {g.items.map((prod) => (
                <button
                  key={prod.id}
                  type="button"
                  className={s.productRow}
                  onClick={() => nav.push({ name: 'product', id: prod.id })}
                >
                  <ProductArt
                    icon={prod.icon}
                    gradient={prod.gradient}
                    imageUrl={prod.image_url}
                    size="thumb"
                    dim={!prod.in_stock || !prod.is_active}
                  />
                  <span className={s.productInfo}>
                    <span className={s.productName}>{prod.name}</span>
                    <span className={s.productMeta}>
                      <strong>{money(prod.price)}</strong>
                      {!!prod.old_price && <s>{money(prod.old_price)}</s>}
                    </span>
                    <span className={s.flags}>
                      {!prod.is_active && <span className={s.flagGray}>Скрыт</span>}
                      {!prod.in_stock && <span className={s.flagOrange}>Нет в наличии</span>}
                      {prod.badge && <span className={s.flagBlue}>{prod.badge}</span>}
                    </span>
                  </span>
                </button>
              ))}
            </Section>
          ))
        )}
      </div>
    </div>
  )
}
