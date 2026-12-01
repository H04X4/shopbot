import { useEffect, useState } from 'react'
import type { Product } from '../api/types'
import { money } from '../lib/format'
import { api } from '../api/client'
import { haptic, shareLink, shareMessage } from '../lib/telegram'
import { useCart } from '../store/cart'
import { Carousel } from './Carousel'
import { IconShare } from './Icons'
import { Button } from './Controls'
import { Specs } from './Specs'
import { ProductArt } from './ProductArt'
import { Sheet } from './Sheet'
import { Stepper } from './Stepper'
import { useToast } from './Toast'
import s from './ProductSheet.module.css'

interface Props {
  product: Product | null
  onClose(): void
}

export function ProductSheet({ product, onClose }: Props) {
  const cart = useCart()
  const toast = useToast()
  const [qty, setQty] = useState(1)
  // Keep the last product rendered while the sheet animates out.
  const [shown, setShown] = useState<Product | null>(product)

  useEffect(() => {
    if (product) {
      setShown(product)
      setQty(1)
    }
  }, [product])

  const p = shown
  const inCart = p ? cart.qtyOf(p.id) : 0
  const [sharing, setSharing] = useState(false)

  // Telegram's chat picker with a product card; a plain link where it isn't supported.
  const share = async (prod: Product) => {
    haptic.impact('light')
    setSharing(true)
    try {
      const { prepared_id, link } = await api.shareProduct(prod.id)
      const outcome = prepared_id ? await shareMessage(prepared_id) : 'unsupported'
      if (outcome === 'sent') toast('Товар отправлен', 'success')
      if (outcome !== 'unsupported') return
      if ((await shareLink(link, `${prod.name} — ${money(prod.price)}`)) === 'copied') toast('Ссылка скопирована', 'success')
    } catch {
      toast('Не удалось поделиться — попробуйте ещё раз', 'error')
    } finally {
      setSharing(false)
    }
  }

  return (
    <Sheet open={!!product} onClose={onClose} label={p?.name}>
      {p && (
        <div className={s.wrap}>
          {p.images && p.images.length > 0 ? (
            <Carousel images={p.images} className={s.art} />
          ) : (
            <ProductArt
              icon={p.icon}
              imageUrl={p.image_url}
              gradient={p.gradient}
              size="sheet"
              dim={!p.in_stock}
              className={s.art}
            />
          )}

          <div className={s.headRow}>
            <div className={s.head}>
              {p.badge && <span className={s.badge}>{p.badge}</span>}
              {p.brand && <span className={s.brand}>{p.brand}</span>}
              <h2 className={s.name}>{p.name}</h2>
              {p.subtitle && <p className={s.subtitle}>{p.subtitle}</p>}
            </div>
            <button type="button" className={s.share} onClick={() => share(p)} disabled={sharing} aria-label="Поделиться товаром">
              <IconShare size={20} strokeWidth={2} />
            </button>
          </div>

          <div className={s.priceRow}>
            <span className={s.price}>{money(p.price)}</span>
            {!!p.old_price && p.old_price > p.price && <span className={s.old}>{money(p.old_price)}</span>}
            {!!p.old_price && p.old_price > p.price && (
              <span className={s.save}>−{Math.round((1 - p.price / p.old_price) * 100)}%</span>
            )}
          </div>

          {p.description && <p className={s.desc}>{p.description}</p>}

          {inCart > 0 && <p className={s.inCart}>В корзине: {inCart} шт.</p>}

          <div className={s.actions}>
            {p.in_stock ? (
              <>
                <Stepper value={qty} onChange={setQty} min={1} size="lg" />
                <Button
                  onClick={() => {
                    haptic.notify('success')
                    cart.add(p, qty)
                    toast(`${p.name} — в корзине`, 'success')
                    onClose()
                  }}
                >
                  <span>В корзину</span>
                  <span className={s.sum}>{money(p.price * qty)}</span>
                </Button>
              </>
            ) : (
              <Button variant="gray" disabled>
                Нет в наличии
              </Button>
            )}
          </div>

          {!!p.specs?.length && (
            <div className={s.specs}>
              <h3 className={s.specsTitle}>Характеристики</h3>
              <Specs groups={p.specs} />
            </div>
          )}
        </div>
      )}
    </Sheet>
  )
}
