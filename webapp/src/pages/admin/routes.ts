export type OrdersFilter = 'action' | 'active' | 'all'

/** Screens of the admin panel; the home screen is the empty stack. */
export type AdminRoute =
  | { name: 'orders'; filter?: OrdersFilter }
  | { name: 'order'; id: number }
  | { name: 'products' }
  | { name: 'product'; id?: number }
  | { name: 'categories' }
  | { name: 'chat' }
  | { name: 'admins' }
  | { name: 'settings' }
  | { name: 'import' }
  | { name: 'importItem'; source: string; id: string }
  | { name: 'importBulk' }
  | { name: 'promos' }
  | { name: 'promo'; id?: number }
  | { name: 'promoBatch'; batch: string }

export interface AdminNav {
  push(route: AdminRoute): void
  back(): void
}

export const FILTER_STATUSES: Record<OrdersFilter, string> = {
  action: 'awaiting_requisites,payment_review',
  active: 'awaiting_requisites,awaiting_payment,payment_review,paid',
  all: '',
}
