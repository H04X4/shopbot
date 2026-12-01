import type { Delivery } from '../api/types'

export type DeliveryErrors = Partial<Record<keyof Delivery, string>>

export const emptyDelivery: Delivery = { full_name: '', phone: '', city: '', address: '', apartment: '', postcode: '', comment: '' }

/** "8 (999) 123-45-67", "9991234567", "+7…" → "+79991234567"; other countries stay international. */
export function normalizePhone(raw: string): string | null {
  const s = raw.trim()
  if (/[^\d\s()+.-]/.test(s)) return null
  const plus = s.startsWith('+')
  const d = s.replace(/\D/g, '')
  if (d.length === 11 && (d[0] === '7' || (d[0] === '8' && !plus))) return `+7${d.slice(1)}`
  if (d.length === 10 && d[0] === '9' && !plus) return `+7${d}`
  if (plus && d.length >= 10 && d.length <= 15 && d[0] !== '0') return `+${d}`
  return null
}

/** "+79991234567" → "+7 999 123-45-67". */
export function phoneLabel(phone: string): string {
  const m = /^\+7(\d{3})(\d{3})(\d{2})(\d{2})$/.exec(phone)
  return m ? `+7 ${m[1]} ${m[2]}-${m[3]}-${m[4]}` : phone
}

/** Formats a Russian number while it is typed; numbers starting with another "+code" are left alone. */
export function maskPhone(raw: string): string {
  const s = raw.trimStart()
  if (s.startsWith('+') && !s.startsWith('+7')) return `+${s.replace(/\D/g, '').slice(0, 15)}`
  let d = s.replace(/\D/g, '')
  if (!d) return ''
  if (d[0] === '7' || d[0] === '8') d = d.slice(1)
  d = d.slice(0, 10)
  let out = '+7'
  if (d.length > 0) out += ` ${d.slice(0, 3)}`
  if (d.length > 3) out += ` ${d.slice(3, 6)}`
  if (d.length > 6) out += `-${d.slice(6, 8)}`
  if (d.length > 8) out += `-${d.slice(8, 10)}`
  return out
}

const squeeze = (s = '') => s.trim().replace(/\s+/g, ' ')

/** Same rules as the server; messages are shown under the fields. */
export function validateDelivery(d: Delivery): DeliveryErrors {
  const e: DeliveryErrors = {}
  const name = squeeze(d.full_name)
  const words = name.split(' ').filter(Boolean)
  if (name.length < 3 || words.length < 2 || words.some((w) => !/^[\p{L}'’.-]+$/u.test(w) || !/\p{L}/u.test(w))) {
    e.full_name = 'Фамилия и имя полностью, например «Иванов Иван»'
  }
  if (!normalizePhone(d.phone)) e.phone = 'Номер в формате +7 999 123-45-67'
  const city = squeeze(d.city)
  if (city.length < 2 || city.length > 60) e.city = 'Укажите город'
  const address = squeeze(d.address)
  if (address.length < 4 || address.length > 200) e.address = 'Укажите улицу и дом'
  if (squeeze(d.apartment).length > 20) e.apartment = 'До 20 символов'
  const postcode = (d.postcode ?? '').replace(/\s/g, '')
  if (postcode && !/^\d{6}$/.test(postcode)) e.postcode = '6 цифр'
  if ((d.comment ?? '').trim().length > 300) e.comment = 'До 300 символов'
  return e
}

/** "Москва, ул. Ленина, 1, кв. 5, 101000". */
export function addressLine(d: Delivery): string {
  const parts = [d.city, d.address].map((p) => p?.trim()).filter(Boolean) as string[]
  const apt = d.apartment?.trim()
  if (apt) parts.push(/^\d+$/.test(apt) ? `кв. ${apt}` : apt)
  if (d.postcode?.trim()) parts.push(d.postcode.trim())
  return parts.join(', ')
}
