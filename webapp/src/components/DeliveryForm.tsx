import { useMemo, useState } from 'react'
import { ApiError } from '../api/client'
import type { Delivery, Profile } from '../api/types'
import { addressLine, emptyDelivery, maskPhone, normalizePhone, phoneLabel, validateDelivery, type DeliveryErrors } from '../lib/delivery'
import { canRequestPhone, haptic, requestPhone, user } from '../lib/telegram'
import { saveProfile } from '../store/profile'
import { Button, Section } from './Controls'
import s from './DeliveryForm.module.css'
import { Field, Input, TextArea } from './Form'
import { IconChevronRight, IconPhone, IconPin } from './Icons'
import { useToast } from './Toast'

interface Props {
  initial?: Delivery | null
  submitLabel?: string
  onSaved(p: Profile): void
}

function startValue(initial?: Delivery | null): Delivery {
  if (initial && (initial.full_name || initial.phone || initial.address)) {
    return { ...emptyDelivery, ...initial, phone: initial.phone ? phoneLabel(initial.phone) : '' }
  }
  // A new profile starts with the name from Telegram.
  const name = [user?.last_name, user?.first_name].filter(Boolean).join(' ')
  return { ...emptyDelivery, full_name: name }
}

/** Recipient and delivery address; errors show up after the first save attempt. */
export function DeliveryForm({ initial, submitLabel = 'Сохранить', onSaved }: Props) {
  const toast = useToast()
  const [d, setD] = useState<Delivery>(() => startValue(initial))
  const [tried, setTried] = useState(false)
  const [busy, setBusy] = useState(false)
  const errors = useMemo(() => validateDelivery(d), [d])
  const shown: DeliveryErrors = tried ? errors : {}

  const set = <K extends keyof Delivery>(key: K, value: Delivery[K]) => setD((x) => ({ ...x, [key]: value }))

  const fromTelegram = async () => {
    const phone = await requestPhone()
    if (phone === null) return
    if (!phone) {
      toast('Не удалось получить номер — впишите его вручную', 'error')
      return
    }
    const normalized = normalizePhone(phone.startsWith('+') ? phone : `+${phone}`)
    set('phone', normalized ? phoneLabel(normalized) : phone)
    haptic.notify('success')
  }

  const submit = async () => {
    setTried(true)
    if (Object.keys(errors).length) {
      haptic.notify('error')
      return
    }
    setBusy(true)
    try {
      const saved = await saveProfile({ ...d, phone: normalizePhone(d.phone) ?? d.phone })
      haptic.notify('success')
      toast('Данные для доставки сохранены', 'success')
      onSaved(saved)
    } catch (e) {
      haptic.notify('error')
      toast(e instanceof ApiError ? e.message : 'Не удалось сохранить', 'error')
    } finally {
      setBusy(false)
    }
  }

  const err = (key: keyof Delivery) => (shown[key] ? <span className={s.error}>{shown[key]}</span> : undefined)

  return (
    <div className={s.form}>
      <Section title="Получатель">
        <Field label="Фамилия, имя и отчество" hint={err('full_name')}>
          <Input
            value={d.full_name}
            onChange={(e) => set('full_name', e.target.value)}
            placeholder="Иванов Иван Иванович"
            autoComplete="name"
            maxLength={100}
            data-invalid={!!shown.full_name || undefined}
          />
        </Field>
        <Field label="Телефон" hint={err('phone')}>
          <Input
            value={d.phone}
            onChange={(e) => set('phone', maskPhone(e.target.value))}
            placeholder="+7 999 123-45-67"
            inputMode="tel"
            autoComplete="tel"
            maxLength={20}
            data-invalid={!!shown.phone || undefined}
          />
        </Field>
        {canRequestPhone && (
          <button type="button" className={s.fromTelegram} onClick={fromTelegram}>
            <IconPhone size={17} />
            Взять номер из Telegram
          </button>
        )}
      </Section>

      <Section title="Адрес доставки">
        <Field label="Город" hint={err('city')}>
          <Input
            value={d.city}
            onChange={(e) => set('city', e.target.value)}
            placeholder="Москва"
            autoComplete="address-level2"
            maxLength={60}
            data-invalid={!!shown.city || undefined}
          />
        </Field>
        <Field label="Улица и дом" hint={err('address')}>
          <Input
            value={d.address}
            onChange={(e) => set('address', e.target.value)}
            placeholder="ул. Ленина, д. 1, корп. 2"
            autoComplete="street-address"
            maxLength={200}
            data-invalid={!!shown.address || undefined}
          />
        </Field>
        <div className={s.pair}>
          <Field label="Квартира или офис" hint={err('apartment')}>
            <Input value={d.apartment} onChange={(e) => set('apartment', e.target.value)} placeholder="15" maxLength={20} />
          </Field>
          <Field label="Индекс" hint={err('postcode')}>
            <Input
              value={d.postcode}
              onChange={(e) => set('postcode', e.target.value.replace(/[^\d]/g, '').slice(0, 6))}
              placeholder="101000"
              inputMode="numeric"
              autoComplete="postal-code"
            />
          </Field>
        </div>
        <Field label="Комментарий для курьера" hint={err('comment')}>
          <TextArea
            value={d.comment}
            onChange={(e) => set('comment', e.target.value)}
            placeholder="Подъезд, этаж, код домофона"
            maxLength={300}
            rows={2}
          />
        </Field>
      </Section>

      <p className={s.note}>Эти данные видит только магазин: они нужны, чтобы доставить заказ и связаться с вами.</p>

      <Button onClick={submit} loading={busy}>
        {submitLabel}
      </Button>
    </div>
  )
}

/** Recipient, phone and address on separate lines; without data it invites to fill them in. */
export function DeliveryCard({ delivery, onClick }: { delivery?: Delivery | null; onClick?: () => void }) {
  const Tag = onClick ? 'button' : 'div'
  return (
    <Tag type={onClick ? 'button' : undefined} className={s.card} data-empty={!delivery || undefined} onClick={onClick}>
      <span className={s.cardIcon}>
        <IconPin size={19} />
      </span>
      {delivery ? (
        <span className={s.cardBody}>
          <strong>{delivery.full_name}</strong>
          <span>{phoneLabel(delivery.phone)}</span>
          <span>{addressLine(delivery)}</span>
          {delivery.comment && <em>{delivery.comment}</em>}
        </span>
      ) : (
        <span className={s.cardBody}>
          <strong>Укажите получателя и адрес</strong>
          <span>Один раз — потом данные подставятся сами</span>
        </span>
      )}
      {onClick && <IconChevronRight size={16} strokeWidth={2.4} className={s.cardChevron} />}
    </Tag>
  )
}
