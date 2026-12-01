import { useEffect, useState } from 'react'
import { ApiError, api } from '../api/client'
import type { Order, PromoCheck } from '../api/types'
import { Button, EmptyState, Section } from '../components/Controls'
import { DeliveryCard, DeliveryForm } from '../components/DeliveryForm'
import { IconBag } from '../components/Icons'
import { PageHeader } from '../components/PageHeader'
import { ProductArt } from '../components/ProductArt'
import { Sheet } from '../components/Sheet'
import { Stepper } from '../components/Stepper'
import { useToast } from '../components/Toast'
import { itemsLabel, money } from '../lib/format'
import { promoLabel } from '../lib/promo'
import { mainImage } from '../lib/photos'
import { confirm, ensureWriteAccess, haptic, setClosingConfirmation } from '../lib/telegram'
import { useApp } from '../store/app'
import { useCart } from '../store/cart'
import { reloadProfile, useProfile } from '../store/profile'
import s from './Pages.module.css'

interface Props {
  onPlaced(order: Order): void
  onBrowse(): void
}

export function CartPage({ onPlaced, onBrowse }: Props) {
  const cart = useCart()
  const toast = useToast()
  const { config } = useApp()
  const [comment, setComment] = useState('')
  const [busy, setBusy] = useState(false)
  const [promoInput, setPromoInput] = useState('')
  const [promo, setPromo] = useState<PromoCheck | null>(null)
  const [promoError, setPromoError] = useState('')
  const [checking, setChecking] = useState(false)
  const { profile } = useProfile()
  const [deliveryOpen, setDeliveryOpen] = useState(false)
  const [deliveryKey, setDeliveryKey] = useState(0) // a fresh form every time the sheet opens
  const deliveryReady = !!profile?.complete
  const openDelivery = () => {
    setDeliveryKey((k) => k + 1)
    setDeliveryOpen(true)
  }

  const lines = cart.items.map((i) => ({ product_id: i.product.id, quantity: i.qty }))
  const cartKey = lines.map((l) => `${l.product_id}x${l.quantity}`).join(',')

  // Apply the saved code (typed earlier or picked on the shop banner) and
  // re-check it whenever the cart changes: the discount depends on the sum.
  useEffect(() => {
    if (!cart.promoCode || lines.length === 0) {
      setPromo(null)
      return
    }
    let alive = true
    setChecking(true)
    api.checkPromo(cart.promoCode, lines).then(
      (res) => {
        if (!alive) return
        setPromo(res)
        setPromoError('')
      },
      (e) => {
        if (!alive) return
        setPromo(null)
        setPromoError(e instanceof ApiError ? e.message : 'Не удалось проверить промокод')
      },
    ).finally(() => alive && setChecking(false))
    return () => {
      alive = false
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [cart.promoCode, cartKey])

  const applyPromo = () => {
    const code = promoInput.trim().toUpperCase()
    if (!code) return
    haptic.impact('light')
    setPromoError('')
    cart.setPromoCode(code)
    setPromoInput('')
  }

  const removePromo = () => {
    haptic.select()
    cart.setPromoCode('')
    setPromo(null)
    setPromoError('')
  }

  const total = promo ? promo.total : cart.total

  const checkout = async () => {
    if (busy || cart.items.length === 0) return
    // Recipient and address are required before the first order.
    if (!deliveryReady) {
      haptic.notify('warning')
      openDelivery()
      return
    }
    haptic.impact('medium')

    const canWrite = await ensureWriteAccess()
    if (!canWrite) {
      haptic.notify('warning')
      toast('Разрешите боту писать вам — иначе реквизиты для оплаты не придут', 'error')
      return
    }

    setBusy(true)
    setClosingConfirmation(true)
    try {
      const order = await api.createOrder(lines, comment.trim(), promo?.code)
      haptic.notify('success')
      cart.clear()
      cart.setPromoCode('')
      setComment('')
      onPlaced(order)
    } catch (e) {
      haptic.notify('error')
      if (e instanceof ApiError && e.code === 'profile_required') {
        void reloadProfile()
        openDelivery()
        toast(e.message, 'error')
      } else if (e instanceof ApiError && e.code === 'promo_invalid') {
        setPromo(null)
        setPromoError(e.message)
        toast(`Промокод не применён: ${e.message}`, 'error')
      } else {
        toast(e instanceof ApiError ? e.message : 'Не удалось оформить заказ', 'error')
      }
    } finally {
      setBusy(false)
      setClosingConfirmation(false)
    }
  }

  const clearCart = async () => {
    if (await confirm('Удалить все товары из корзины?')) {
      haptic.impact('rigid')
      cart.clear()
    }
  }

  if (cart.items.length === 0) {
    return (
      <div className={s.page}>
        <PageHeader title="Корзина" />
        <div className={s.content}>
          <EmptyState
            icon={<IconBag size={42} />}
            title="Корзина пуста"
            text="Загляните в каталог — там много интересного."
            action={<Button onClick={onBrowse}>Перейти в каталог</Button>}
          />
        </div>
      </div>
    )
  }

  return (
    <div className={s.page}>
      <PageHeader
        title="Корзина"
        subtitle={itemsLabel(cart.count)}
        trailing={
          <Button variant="plain" onClick={clearCart}>
            Очистить
          </Button>
        }
      />

      <div className={s.content}>
        <Section>
          {cart.items.map(({ product: p, qty }) => (
            <div key={p.id} className={s.cartRow}>
              <ProductArt icon={p.icon} imageUrl={mainImage(p)} gradient={p.gradient} size="thumb" />
              <div className={s.cartInfo}>
                <span className={s.cartName}>{p.name}</span>
                <span className={s.cartPrice}>{money(p.price)}</span>
              </div>
              <div className={s.cartSide}>
                <Stepper value={qty} onChange={(v) => cart.setQty(p.id, v)} removable />
                <span className={s.cartSubtotal}>{money(p.price * qty)}</span>
              </div>
            </div>
          ))}
        </Section>

        <Section title="Доставка">
          <DeliveryCard delivery={deliveryReady ? profile : null} onClick={openDelivery} />
        </Section>

        <Section title="Промокод" footer={promoError || undefined}>
          {cart.promoCode && (promo || checking) ? (
            <div className={s.promoApplied}>
              <span className={s.promoCode}>{cart.promoCode}</span>
              <span className={s.promoInfo}>
                {promo ? `${promoLabel(promo.kind, promo.value)} · скидка ${money(promo.discount)}` : 'Проверяем…'}
              </span>
              <Button variant="plain" onClick={removePromo}>
                Убрать
              </Button>
            </div>
          ) : (
            <div className={s.promoRow}>
              <input
                className={s.promoInput}
                placeholder={cart.promoCode || 'Введите промокод'}
                value={promoInput}
                autoCapitalize="characters"
                onChange={(e) => setPromoInput(e.target.value)}
                onKeyDown={(e) => e.key === 'Enter' && applyPromo()}
              />
              <Button variant="secondary" className={s.promoBtn} onClick={applyPromo} disabled={!promoInput.trim()}>
                Применить
              </Button>
            </div>
          )}
        </Section>

        <Section title="Комментарий">
          <textarea
            className={s.textarea}
            placeholder="Например, удобное время для связи"
            maxLength={500}
            rows={2}
            value={comment}
            onChange={(e) => setComment(e.target.value)}
          />
        </Section>

        <Section
          footer={`После оформления менеджер пришлёт реквизиты для оплаты в чат с ботом. На оплату — ${config.payment_minutes} мин., затем отправьте чек в формате PDF.`}
        >
          <div className={s.sumRow}>
            <span>{itemsLabel(cart.count)}</span>
            <span>{money(cart.total)}</span>
          </div>
          {promo && (
            <div className={`${s.sumRow} ${s.sumDiscount}`}>
              <span>Скидка по промокоду</span>
              <span>−{money(promo.discount)}</span>
            </div>
          )}
          <div className={`${s.sumRow} ${s.sumTotal}`}>
            <span>Итого</span>
            <span>{money(total)}</span>
          </div>
        </Section>

        <div className={s.checkoutBar}>
          <Button onClick={checkout} loading={busy}>
            {deliveryReady ? `Оформить заказ · ${money(total)}` : 'Указать данные для доставки'}
          </Button>
        </div>
      </div>

      <Sheet open={deliveryOpen} onClose={() => setDeliveryOpen(false)} label="Данные для доставки">
        <div className={s.sheetPad}>
          <h2 className={s.sheetTitle}>Данные для доставки</h2>
          <DeliveryForm
            key={deliveryKey}
            initial={profile}
            submitLabel={deliveryReady ? 'Сохранить' : 'Сохранить и продолжить'}
            onSaved={() => setDeliveryOpen(false)}
          />
        </div>
      </Sheet>
    </div>
  )
}
