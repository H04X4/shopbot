import type { CSSProperties } from 'react'
import type { Product } from '../api/types'
import { money } from '../lib/format'
import { mainImage } from '../lib/photos'
import { haptic } from '../lib/telegram'
import { useCart } from '../store/cart'
import { IconPlus } from './Icons'
import { ProductArt } from './ProductArt'
import { Stepper } from './Stepper'
import s from './ProductCard.module.css'

interface Props {
  product: Product
  index: number
  onOpen(p: Product): void
}

export function ProductCard({ product: p, index, onOpen }: Props) {
  const cart = useCart()
  const qty = cart.qtyOf(p.id)
  const discounted = !!p.old_price && p.old_price > p.price

  return (
    <article className={s.card} style={{ '--i': index } as CSSProperties}>
      <button type="button" className={s.open} onClick={() => onOpen(p)} aria-label={p.name}>
        <div className={s.artWrap}>
          <ProductArt icon={p.icon} imageUrl={mainImage(p)} gradient={p.gradient} size="card" dim={!p.in_stock} />
          {p.badge && <span className={s.badge}>{p.badge}</span>}
        </div>
        <div className={s.body}>
          <h3 className={s.name}>{p.name}</h3>
          {p.subtitle && <p className={s.subtitle}>{p.subtitle}</p>}
          <div className={s.prices}>
            <span className={`${s.price} ${discounted ? s.sale : ''}`}>{money(p.price)}</span>
            {discounted && <span className={s.old}>{money(p.old_price!)}</span>}
          </div>
        </div>
      </button>

      <div className={s.footer}>
        {!p.in_stock ? (
          <span className={s.soldout}>Нет в наличии</span>
        ) : qty > 0 ? (
          <Stepper value={qty} onChange={(v) => cart.setQty(p.id, v)} tone="accent" removable className={s.stepper} />
        ) : (
          <button
            type="button"
            className={s.add}
            aria-label={`Добавить ${p.name} в корзину`}
            onClick={() => {
              haptic.impact('light')
              cart.add(p)
            }}
          >
            <IconPlus size={16} strokeWidth={2.6} />В корзину
          </button>
        )}
      </div>
    </article>
  )
}

export function ProductCardSkeleton() {
  return (
    <div className={s.card} aria-hidden="true">
      <div className={`${s.skel} ${s.skelArt}`} />
      <div className={`${s.skel} ${s.skelLine}`} />
      <div className={`${s.skel} ${s.skelLineShort}`} />
      <div className={`${s.skel} ${s.skelButton}`} />
    </div>
  )
}
