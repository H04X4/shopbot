const rub = new Intl.NumberFormat('ru-RU', { maximumFractionDigits: 2 })

/** 1299000 → "12 990 ₽" */
export function money(minor: number, currency = 'RUB'): string {
  const symbol = currency === 'RUB' ? '₽' : currency
  return `${rub.format(minor / 100)} ${symbol}`
}

const dayMonth = new Intl.DateTimeFormat('ru-RU', { day: 'numeric', month: 'long' })
const time = new Intl.DateTimeFormat('ru-RU', { hour: '2-digit', minute: '2-digit' })

export function dateTime(iso: string): string {
  const d = new Date(iso)
  return `${dayMonth.format(d)}, ${time.format(d)}`
}

export function clock(iso: string): string {
  return time.format(new Date(iso))
}

/** 1 товар, 2 товара, 5 товаров */
export function plural(n: number, one: string, few: string, many: string): string {
  const mod10 = n % 10
  const mod100 = n % 100
  if (mod10 === 1 && mod100 !== 11) return one
  if (mod10 >= 2 && mod10 <= 4 && (mod100 < 10 || mod100 >= 20)) return few
  return many
}

export function itemsLabel(n: number): string {
  return `${n} ${plural(n, 'товар', 'товара', 'товаров')}`
}

/** mm:ss until the deadline, never negative. */
export function countdown(msLeft: number): string {
  const total = Math.max(0, Math.ceil(msLeft / 1000))
  const m = Math.floor(total / 60)
  const s = total % 60
  return `${String(m).padStart(2, '0')}:${String(s).padStart(2, '0')}`
}
