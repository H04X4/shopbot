import { createContext, useCallback, useContext, useEffect, useMemo, useReducer, useState, type ReactNode } from 'react'
import type { Product } from '../api/types'

export interface CartItem {
  product: Product
  qty: number
}

type Action =
  | { type: 'add'; product: Product; qty: number }
  | { type: 'set'; id: number; qty: number }
  | { type: 'clear' }

const MAX_QTY = 99
const STORAGE_KEY = 'shop.cart.v2'
const PROMO_KEY = 'shop.promo.v1'

function reducer(items: CartItem[], action: Action): CartItem[] {
  switch (action.type) {
    case 'add': {
      const existing = items.find((i) => i.product.id === action.product.id)
      if (existing) {
        return items.map((i) =>
          i.product.id === action.product.id
            ? { product: action.product, qty: Math.min(MAX_QTY, i.qty + action.qty) }
            : i,
        )
      }
      return [...items, { product: action.product, qty: Math.min(MAX_QTY, action.qty) }]
    }
    case 'set':
      if (action.qty <= 0) return items.filter((i) => i.product.id !== action.id)
      return items.map((i) => (i.product.id === action.id ? { ...i, qty: Math.min(MAX_QTY, action.qty) } : i))
    case 'clear':
      return []
  }
}

function load(): CartItem[] {
  try {
    const raw = localStorage.getItem(STORAGE_KEY)
    const parsed = raw ? (JSON.parse(raw) as CartItem[]) : []
    return Array.isArray(parsed) ? parsed.filter((i) => i?.product?.id && i.qty > 0) : []
  } catch {
    return []
  }
}

interface CartApi {
  promoCode: string
  setPromoCode(code: string): void
  items: CartItem[]
  count: number
  total: number
  qtyOf(id: number): number
  add(product: Product, qty?: number): void
  setQty(id: number, qty: number): void
  clear(): void
}

const CartContext = createContext<CartApi | null>(null)

export function CartProvider({ children }: { children: ReactNode }) {
  const [items, dispatch] = useReducer(reducer, undefined, load)
  const [promoCode, setPromo] = useState<string>(() => {
    try {
      return localStorage.getItem(PROMO_KEY) ?? ''
    } catch {
      return ''
    }
  })

  const setPromoCode = useCallback((code: string) => {
    setPromo(code)
    try {
      if (code) localStorage.setItem(PROMO_KEY, code)
      else localStorage.removeItem(PROMO_KEY)
    } catch {
      /* not persisted */
    }
  }, [])

  useEffect(() => {
    try {
      localStorage.setItem(STORAGE_KEY, JSON.stringify(items))
    } catch {
      /* storage may be unavailable: the cart simply isn't persisted */
    }
  }, [items])

  const api = useMemo<CartApi>(
    () => ({
      promoCode,
      setPromoCode,
      items,
      count: items.reduce((n, i) => n + i.qty, 0),
      total: items.reduce((n, i) => n + i.qty * i.product.price, 0),
      qtyOf: (id) => items.find((i) => i.product.id === id)?.qty ?? 0,
      add: (product, qty = 1) => dispatch({ type: 'add', product, qty }),
      setQty: (id, qty) => dispatch({ type: 'set', id, qty }),
      clear: () => dispatch({ type: 'clear' }),
    }),
    [items, promoCode, setPromoCode],
  )

  return <CartContext.Provider value={api}>{children}</CartContext.Provider>
}

export function useCart(): CartApi {
  const ctx = useContext(CartContext)
  if (!ctx) throw new Error('useCart must be used inside CartProvider')
  return ctx
}
