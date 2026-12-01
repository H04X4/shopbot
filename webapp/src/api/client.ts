import { initData } from '../lib/telegram'
import type {
  AdminList,
  AppConfig,
  CartLine,
  Category,
  ChatState,
  Delivery,
  ImportPreview,
  ImportResult,
  ImportSource,
  Me,
  Order,
  OrderPage,
  Product,
  Profile,
  Promo,
  PromoBatch,
  PromoCheck,
  PromoOffer,
  ShopSettings,
  Stats,
  UserStats,
} from './types'

export class ApiError extends Error {
  constructor(
    public status: number,
    public code: string,
    message: string,
  ) {
    super(message)
  }
}

const friendly: Record<string, string> = {
  unauthorized: 'Откройте магазин через Telegram',
  too_many_orders: 'У вас уже есть несколько неоплаченных заказов. Завершите их, чтобы оформить новый.',
  rate_limited: 'Слишком много попыток. Попробуйте через минуту.',
  upstream: 'Сервис временно недоступен. Попробуйте ещё раз.',
  invalid_transition: 'Статус заказа уже изменился.',
}

async function request<T>(path: string, init: RequestInit = {}): Promise<T> {
  const headers = new Headers(init.headers)
  // Telegram signs launch data; the gateway verifies it with the bot token.
  headers.set('Authorization', `tma ${initData || 'dev'}`)
  // Microsoft Dev Tunnels: never answer API calls with the browser warning page.
  headers.set('X-Tunnel-Skip-AntiPhishing-Page', 'true')
  if (init.body && !headers.has('Content-Type')) headers.set('Content-Type', 'application/json')

  let res: Response
  try {
    res = await fetch(`/api${path}`, { ...init, headers })
  } catch {
    throw new ApiError(0, 'network', 'Нет соединения. Проверьте интернет.')
  }

  const body = res.status === 204 ? null : await res.json().catch(() => null)
  if (!res.ok) {
    const code: string = body?.error?.code ?? 'unknown'
    const message: string = friendly[code] ?? body?.error?.message ?? 'Что-то пошло не так'
    throw new ApiError(res.status, code, message)
  }
  return body as T
}

const json = (method: string, body: unknown): RequestInit => ({ method, body: JSON.stringify(body ?? {}) })

function query(params: Record<string, string | number | undefined>) {
  const qs = new URLSearchParams()
  for (const [k, v] of Object.entries(params)) if (v !== undefined && v !== '') qs.set(k, String(v))
  const s = qs.toString()
  return s ? `?${s}` : ''
}

export const api = {
  config: () => request<AppConfig>('/config'),
  me: () => request<Me>('/me'),
  profile: () => request<Profile>('/profile'),
  saveProfile: (d: Delivery) => request<Profile>('/profile', json('PUT', d)),

  categories: () => request<{ categories: Category[] }>('/catalog/categories').then((r) => r.categories),

  products: (params: { category?: string; q?: string } = {}) =>
    request<{ products: Product[] }>(`/catalog/products${query(params)}`).then((r) => r.products),

  product: (id: number) => request<Product>(`/catalog/products/${id}`),

  /** Prepares a product card for Telegram's share dialog. */
  shareProduct: (id: number) => request<{ prepared_id: string; link: string }>(`/share/products/${id}`, json('POST', {})),

  createOrder: (items: CartLine[], comment: string, promoCode?: string) =>
    request<Order>('/orders', json('POST', { items, comment, promo_code: promoCode || undefined })),

  checkPromo: (code: string, items: CartLine[]) => request<PromoCheck>('/promo/check', json('POST', { code, items })),
  promoOffers: () => request<{ offers: PromoOffer[] }>('/promo/offers').then((r) => r.offers),

  orders: () => request<{ orders: Order[] }>('/orders').then((r) => r.orders),

  order: (id: number) => request<Order>(`/orders/${id}`),

  cancelOrder: (id: number) => request<Order>(`/orders/${id}/cancel`, json('POST', {})),

  admin: {
    stats: () => request<Stats>('/admin/stats'),
    userStats: () => request<UserStats>('/admin/users/stats'),
    orders: (p: { status?: string; q?: string; offset?: number; limit?: number }) =>
      request<OrderPage>(`/admin/orders${query(p)}`),
    order: (id: number) => request<Order>(`/admin/orders/${id}`),
    action: (id: number, action: 'requisites' | 'approve' | 'reject' | 'complete' | 'cancel', body?: object) =>
      request<Order>(`/admin/orders/${id}/${action}`, json('POST', body)),

    categories: () => request<{ categories: Category[] }>('/admin/categories').then((r) => r.categories),
    saveCategory: (c: Partial<Category>) =>
      c.id ? request<Category>(`/admin/categories/${c.id}`, json('PUT', c)) : request<Category>('/admin/categories', json('POST', c)),
    deleteCategory: (id: number) => request<null>(`/admin/categories/${id}`, { method: 'DELETE' }),

    products: () => request<{ products: Product[] }>('/admin/products').then((r) => r.products),
    product: (id: number) => request<Product>(`/admin/products/${id}`),
    saveProduct: (p: Partial<Product>) =>
      p.id ? request<Product>(`/admin/products/${p.id}`, json('PUT', p)) : request<Product>('/admin/products', json('POST', p)),
    deleteProduct: (id: number) => request<null>(`/admin/products/${id}`, { method: 'DELETE' }),

    chat: () => request<ChatState>('/admin/chat'),
    connectChat: (chatId: number) => request<ChatState>('/admin/chat', json('PUT', { chat_id: chatId })),
    disconnectChat: () => request<ChatState>('/admin/chat', { method: 'DELETE' }),

    admins: () => request<AdminList>('/admin/admins'),
    addAdmin: (userId: number) => request<AdminList>('/admin/admins', json('POST', { user_id: userId })),
    removeAdmin: (userId: number) => request<AdminList>(`/admin/admins/${userId}`, { method: 'DELETE' }),

    /** Uploads a photo (already compressed) and returns its URL. */
    uploadPhoto: (photo: Blob) =>
      request<{ url: string }>('/admin/media', { method: 'POST', body: photo, headers: { 'Content-Type': photo.type || 'image/jpeg' } }),

    importSources: () => request<ImportSource[]>('/admin/import/sources'),
    importSearch: (source: string, p: { category?: string; q?: string; page?: number }) =>
      request<ImportResult>(`/admin/import/${source}/search${query(p)}`),
    importPreview: (source: string, id: string) =>
      request<ImportPreview>(`/admin/import/${source}/products/${encodeURIComponent(id)}`),
    /** Without a price the store price is taken, changed by `markup` percent. */
    importProduct: (source: string, id: string, body: { category_id: number; price?: number; old_price?: number; markup?: number }) =>
      request<Product>(`/admin/import/${source}/products/${encodeURIComponent(id)}/import`, json('POST', body)),

    promos: () => request<{ promos: Promo[]; batches: PromoBatch[] }>('/admin/promos'),
    promo: (id: number) => request<Promo>(`/admin/promos/${id}`),
    savePromo: (p: Partial<Promo>) =>
      p.id ? request<Promo>(`/admin/promos/${p.id}`, json('PUT', p)) : request<Promo>('/admin/promos', json('POST', p)),
    deletePromo: (id: number) => request<null>(`/admin/promos/${id}`, { method: 'DELETE' }),
    generatePromos: (body: { count: number; prefix?: string; batch?: string; template: Partial<Promo> }) =>
      request<{ promos: Promo[] }>('/admin/promos/batch', json('POST', body)).then((r) => r.promos),
    promoBatch: (batch: string) =>
      request<{ promos: Promo[] }>(`/admin/promos/batches/${encodeURIComponent(batch)}`).then((r) => r.promos),
    deletePromoBatch: (batch: string) =>
      request<null>(`/admin/promos/batches/${encodeURIComponent(batch)}`, { method: 'DELETE' }),

    settings: () => request<ShopSettings>('/admin/settings'),
    saveSettings: (s: Partial<Pick<ShopSettings, 'payment_minutes' | 'default_requisites'>>) =>
      request<ShopSettings>('/admin/settings', json('PUT', s)),
  },
}
