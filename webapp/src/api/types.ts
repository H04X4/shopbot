// Mirrors backend/pkg/contracts. Money is in minor units (kopecks).

export interface Category {
  id: number
  slug: string
  title: string
  icon?: string
  sort?: number
  products_count?: number
}

export interface Product {
  id: number
  category_id: number
  name: string
  subtitle?: string
  description?: string
  price: number
  old_price?: number
  icon?: string
  image_url?: string
  gradient?: string[]
  badge?: string
  in_stock: boolean
  is_active?: boolean
  sort?: number
  images?: string[]
  brand?: string
  specs?: SpecGroup[]
  source?: string
}

export interface Spec {
  name: string
  value: string
}

export interface SpecGroup {
  name: string
  items: Spec[]
}

export type OrderStatus =
  | 'awaiting_requisites'
  | 'awaiting_payment'
  | 'payment_review'
  | 'paid'
  | 'completed'
  | 'cancelled'
  | 'expired'

export interface OrderItem {
  product_id: number
  name: string
  icon?: string
  image_url?: string
  gradient?: string[]
  price: number
  quantity: number
  subtotal: number
}

export interface StatusChange {
  status: OrderStatus
  actor: 'client' | 'admin' | 'system'
  note?: string
  at: string
}

export interface Customer {
  id: number
  username?: string
  first_name?: string
  last_name?: string
}

export interface Order {
  id: number
  code: string
  customer: Customer
  items: OrderItem[]
  subtotal?: number
  discount?: number
  promo_code?: string
  total: number
  currency: string
  status: OrderStatus
  comment?: string
  requisites?: string
  payment_deadline?: string
  cancel_reason?: string
  /** Recipient and address the order was placed with. */
  delivery?: Delivery
  history: StatusChange[]
  created_at: string
  updated_at: string
}

/** Who receives the order and where. */
export interface Delivery {
  full_name: string
  phone: string // +79991234567
  city: string
  address: string // street and house
  apartment?: string
  postcode?: string
  comment?: string // for the courier
}

/** Delivery data saved in the profile; required before the first order. */
export interface Profile extends Delivery {
  complete: boolean
  updated_at?: string
}

export interface CartLine {
  product_id: number
  quantity: number
}

// ---- app ----

export interface Me {
  id: number
  first_name: string
  last_name?: string
  username?: string
  photo_url?: string
  is_admin: boolean
}

export interface AppConfig {
  shop_name: string
  payment_minutes: number
  bot_username?: string
}

// ---- admin ----

export interface Period {
  orders: number
  paid: number
  revenue: number
  avg_check: number
  customers: number
  buyers: number
}

export interface UserPeriod {
  new: number
  active: number
}

export interface SeenUser {
  user_id: number
  username?: string
  first_name?: string
  last_name?: string
  is_premium?: boolean
  source?: 'app' | 'bot' | string
  first_seen: string
  last_seen: string
  visits: number
}

export interface UserStats {
  total: number
  today: UserPeriod
  week: UserPeriod
  month: UserPeriod
  daily: { date: string; new: number; active: number }[]
  recent: SeenUser[]
}

export interface DailyStat {
  date: string
  orders: number
  revenue: number
}

export interface TopProduct {
  product_id: number
  name: string
  icon?: string
  gradient?: string[]
  quantity: number
  revenue: number
}

export interface Stats {
  today: Period
  week: Period
  month: Period
  total: Period
  customers: number
  by_status: Partial<Record<OrderStatus, number>>
  daily: DailyStat[]
  top_products: TopProduct[]
}

export interface OrderPage {
  orders: Order[]
  total: number
}

export interface ChatInfo {
  chat_id: number
  title: string
  type: string
  is_forum: boolean
  bot_is_admin: boolean
  can_manage_topics: boolean
}

export interface KnownChat {
  chat_id: number
  title: string
  type: string
  is_forum: boolean
  bot_status: string
  can_manage_topics: boolean
}

export interface ChatState {
  connected: ChatInfo | null
  candidates: KnownChat[]
}

export interface AdminUser {
  user_id: number
  username?: string
  first_name?: string
  added_by?: number
}

export interface AdminList {
  owners: number[]
  admins: AdminUser[]
}

export interface ShopSettings {
  payment_minutes: number
  default_requisites: string
  bot_username: string
  shop_name: string
}

// ---- import from other stores ----

export interface ImportCategory {
  id: string
  title: string
  icon: string
}

export interface ImportSource {
  id: string
  title: string
  /** What the store sells: «Техника», «Инструменты», «Косметика». */
  subtitle?: string
  available: boolean
  note?: string
  categories?: ImportCategory[]
}

export interface ImportItem {
  id: string
  name: string
  brand?: string
  image?: string
  price: number
  old_price: number
  category?: string
  in_catalog?: number
}

export interface ImportResult {
  total: number
  items: ImportItem[]
}

export interface ImportPreview extends ImportItem {
  description: string
  images: string[]
  specs: SpecGroup[]
  key_specs: Spec[]
  url: string
}

// ---- promo codes ----

export type PromoKind = 'percent' | 'fixed'

export interface Promo {
  id: number
  code: string
  title?: string
  kind: PromoKind
  value: number
  max_discount?: number
  min_order?: number
  first_order_only: boolean
  max_uses: number
  per_customer: number
  starts_at?: string | null
  expires_at?: string | null
  is_active: boolean
  show_in_shop: boolean
  batch?: string
  created_at?: string
  uses?: number
  paid_uses?: number
  discount_total?: number
}

export interface PromoBatch {
  batch: string
  count: number
  used: number
  template: Promo
}

export interface PromoCheck {
  code: string
  title?: string
  kind: PromoKind
  value: number
  subtotal: number
  discount: number
  total: number
}

export interface PromoOffer {
  code: string
  title?: string
  kind: PromoKind
  value: number
  min_order?: number
  first_order_only: boolean
  expires_at?: string
}
