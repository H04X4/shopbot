import type { OrderStatus } from '../api/types'

export type Tone = 'blue' | 'orange' | 'indigo' | 'green' | 'gray' | 'red'

interface StatusMeta {
  label: string
  short: string
  tone: Tone
  hint: string
}

export const STATUS: Record<OrderStatus, StatusMeta> = {
  awaiting_requisites: {
    label: 'Ожидает реквизитов',
    short: 'В обработке',
    tone: 'blue',
    hint: 'Менеджер готовит реквизиты для оплаты — они придут в чат с ботом.',
  },
  awaiting_payment: {
    label: 'Ожидает оплаты',
    short: 'К оплате',
    tone: 'orange',
    hint: 'Оплатите заказ по реквизитам и отправьте чек в формате PDF в чат с ботом.',
  },
  payment_review: {
    label: 'Проверка платежа',
    short: 'Проверка',
    tone: 'indigo',
    hint: 'Чек получен. Проверяем поступление средств — это займёт несколько минут.',
  },
  paid: {
    label: 'Оплачен · в работе',
    short: 'Оплачен',
    tone: 'green',
    hint: 'Оплата подтверждена, заказ принят в работу.',
  },
  completed: {
    label: 'Выполнен',
    short: 'Выполнен',
    tone: 'gray',
    hint: 'Заказ выполнен. Спасибо за покупку!',
  },
  cancelled: {
    label: 'Отменён',
    short: 'Отменён',
    tone: 'red',
    hint: 'Заказ отменён.',
  },
  expired: {
    label: 'Время оплаты истекло',
    short: 'Истёк',
    tone: 'gray',
    hint: 'Заказ не был оплачен вовремя и отменён автоматически.',
  },
}

export const ACTIVE: OrderStatus[] = ['awaiting_requisites', 'awaiting_payment', 'payment_review', 'paid']

export function isActive(s: OrderStatus) {
  return ACTIVE.includes(s)
}

export function clientCanCancel(s: OrderStatus) {
  return s === 'awaiting_requisites' || s === 'awaiting_payment'
}

/** Progress steps shown on the order page. */
export const STEPS: { key: OrderStatus; title: string }[] = [
  { key: 'awaiting_requisites', title: 'Заказ оформлен' },
  { key: 'awaiting_payment', title: 'Реквизиты получены' },
  { key: 'payment_review', title: 'Чек на проверке' },
  { key: 'paid', title: 'Оплачен, в работе' },
  { key: 'completed', title: 'Выполнен' },
]
