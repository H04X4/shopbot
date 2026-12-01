import { useEffect, useMemo, useState } from 'react'
import { api } from '../api/client'
import type { Product, PromoOffer } from '../api/types'
import { Button, Chips, EmptyState, SearchField } from '../components/Controls'
import { IconAlert, IconSearch, IconUser } from '../components/Icons'
import { PageHeader } from '../components/PageHeader'
import { ProductCard, ProductCardSkeleton } from '../components/ProductCard'
import { money } from '../lib/format'
import { promoLabel } from '../lib/promo'
import { haptic, user } from '../lib/telegram'
import { useAsync } from '../lib/useAsync'
import { useApp } from '../store/app'
import { useCart } from '../store/cart'
import { useToast } from '../components/Toast'
import s from './Pages.module.css'

function useDebounced<T>(value: T, ms: number) {
  const [v, setV] = useState(value)
  useEffect(() => {
    const t = window.setTimeout(() => setV(value), ms)
    return () => window.clearTimeout(t)
  }, [value, ms])
  return v
}

function greeting() {
  const h = new Date().getHours()
  if (h < 5) return 'Доброй ночи'
  if (h < 12) return 'Доброе утро'
  if (h < 18) return 'Добрый день'
  return 'Добрый вечер'
}

function Avatar() {
  if (!user) return null
  const initials = `${user.first_name?.[0] ?? ''}${user.last_name?.[0] ?? ''}`.toUpperCase()
  return user.photo_url ? (
    <img className={s.avatar} src={user.photo_url} alt="" />
  ) : (
    <span className={s.avatar}>{initials || <IconUser size={18} />}</span>
  )
}

/** Promo advertised in the shop, e.g. "−10% on the first order". */
function OfferBanner({ offer }: { offer: PromoOffer }) {
  const cart = useCart()
  const toast = useToast()
  const applied = cart.promoCode === offer.code
  const title =
    offer.title || `Скидка ${promoLabel(offer.kind, offer.value).slice(1)}${offer.first_order_only ? ' на первый заказ' : ''}`
  const terms = [
    offer.min_order ? `от ${money(offer.min_order)}` : '',
    offer.expires_at ? `до ${new Date(offer.expires_at).toLocaleDateString('ru-RU')}` : '',
  ]
    .filter(Boolean)
    .join(' · ')

  return (
    <div className={s.offer}>
      <div className={s.offerText}>
        <strong>{title}</strong>
        <span className={s.offerCode}>{offer.code}</span>
        {terms && <span>{terms}</span>}
      </div>
      <button
        type="button"
        className={s.offerBtn}
        disabled={applied}
        onClick={() => {
          haptic.notify('success')
          cart.setPromoCode(offer.code)
          toast('Промокод применится в корзине', 'success')
        }}
      >
        {applied ? 'Применён' : 'Применить'}
      </button>
    </div>
  )
}

export function CatalogPage({ onOpenProduct }: { onOpenProduct(p: Product): void }) {
  const { config } = useApp()
  const [category, setCategory] = useState('all')
  const [query, setQuery] = useState('')
  const q = useDebounced(query.trim(), 250)

  const categories = useAsync(() => api.categories(), [])
  const offers = useAsync(() => api.promoOffers().catch(() => []), [])
  const offer = offers.data?.[0]
  const products = useAsync(
    () => api.products({ category: category === 'all' ? undefined : category, q: q || undefined }),
    [category, q],
  )

  const chips = useMemo(
    () => [
      { key: 'all', label: 'Все' },
      ...(categories.data ?? []).map((c) => ({ key: c.slug, label: c.title, icon: c.icon })),
    ],
    [categories.data],
  )

  const list = products.data ?? []
  const firstLoad = products.loading && !products.data

  return (
    <div className={s.page}>
      <PageHeader
        title={config.shop_name}
        subtitle={user ? `${greeting()}, ${user.first_name}` : greeting()}
        trailing={<Avatar />}
      />

      <div className={s.content}>
        {offer && <OfferBanner offer={offer} />}

        <div className={s.toolbar}>
          <SearchField value={query} onChange={setQuery} />
          {chips.length > 1 && <Chips items={chips} active={category} onChange={setCategory} />}
        </div>

        {products.error && !products.data ? (
          <EmptyState
            icon={<IconAlert size={40} />}
            title="Не удалось загрузить"
            text={products.error.message}
            action={<Button onClick={products.reload}>Повторить</Button>}
          />
        ) : firstLoad ? (
          <div className={s.grid}>
            {Array.from({ length: 6 }, (_, i) => (
              <ProductCardSkeleton key={i} />
            ))}
          </div>
        ) : list.length === 0 ? (
          <EmptyState
            icon={<IconSearch size={40} />}
            title="Ничего не нашлось"
            text={q ? `По запросу «${q}» товаров нет. Попробуйте другое название.` : 'В этой категории пока пусто.'}
            action={
              q ? (
                <Button variant="secondary" onClick={() => setQuery('')}>
                  Сбросить поиск
                </Button>
              ) : undefined
            }
          />
        ) : (
          <div className={`${s.grid} ${products.loading ? s.refreshing : ''}`} key={`${category}|${q}`}>
            {list.map((p, i) => (
              <ProductCard key={p.id} product={p} index={i} onOpen={onOpenProduct} />
            ))}
          </div>
        )}
      </div>
    </div>
  )
}
