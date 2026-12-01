import type { PromoKind } from '../api/types'
import { money } from './format'

/** "−10%" or "−500 ₽". */
export function promoLabel(kind: PromoKind, value: number): string {
  return kind === 'percent' ? `−${value}%` : `−${money(value)}`
}
