import { useEffect, useMemo, useState } from 'react'
import { api } from '../api/client'
import type { Order, Product } from '../api/types'
import { OrderPlaced } from '../components/OrderPlaced'
import { ProductSheet } from '../components/ProductSheet'
import { TabBar, type Tab } from '../components/TabBar'
import { setBackButton, startParam } from '../lib/telegram'
import { useAsync } from '../lib/useAsync'
import { CartPage } from '../pages/CartPage'
import { CatalogPage } from '../pages/CatalogPage'
import { OrderPage } from '../pages/OrderPage'
import { OrdersPage } from '../pages/OrdersPage'
import { ProfilePage } from '../pages/ProfilePage'
import { AdminRoot } from '../pages/admin/AdminRoot'
import type { AdminNav, AdminRoute } from '../pages/admin/routes'
import { useApp } from '../store/app'
import { useCart } from '../store/cart'

/** Product to open on launch: start_param "p_13" (shared link) or ?product=13 (bot button). */
function launchProductId(): number | null {
  const raw =
    new URLSearchParams(window.location.search).get('product') ??
    (startParam?.startsWith('p_') ? startParam.slice(2) : null)
  const id = Number(raw)
  return Number.isInteger(id) && id > 0 ? id : null
}

/** Order to open on launch: ?order=123 (bot buttons) or start_param "order_123". */
function launchOrderId(): number | null {
  const fromQuery = new URLSearchParams(window.location.search).get('order')
  const startParam = window.Telegram?.WebApp?.initDataUnsafe?.start_param
  const raw = fromQuery ?? (startParam?.startsWith('order_') ? startParam.slice(6) : null)
  const id = Number(raw)
  return Number.isInteger(id) && id > 0 ? id : null
}

export function App() {
  const cart = useCart()
  const { me } = useApp()
  const isAdmin = !!me?.is_admin
  const [orderId, setOrderId] = useState<number | null>(launchOrderId)
  const [tab, setTab] = useState<Tab>(() => (orderId ? 'orders' : 'catalog'))
  const [product, setProduct] = useState<Product | null>(null)
  const [placed, setPlaced] = useState<Order | null>(null)
  const [adminStack, setAdminStack] = useState<AdminRoute[]>([])

  // Shared product link: show the product right away.
  useEffect(() => {
    const id = launchProductId()
    if (id) api.product(id).then(setProduct, () => {})
  }, [])

  // Orders that wait for the customer's payment get a badge on the tab.
  const orders = useAsync(() => api.orders(), [], { interval: 15000 })
  const toPay = (orders.data ?? []).filter((o) => o.status === 'awaiting_payment').length

  // Admins see how many orders wait for them (requisites or receipt check).
  const stats = useAsync(() => (isAdmin ? api.admin.stats() : Promise.resolve(null)), [isAdmin], { interval: 20000 })
  const by = stats.data?.by_status ?? {}
  const adminBadge = (by.awaiting_requisites ?? 0) + (by.payment_review ?? 0)

  const nav = useMemo<AdminNav>(
    () => ({
      push: (r) => setAdminStack((s) => [...s, r]),
      back: () => setAdminStack((s) => s.slice(0, -1)),
    }),
    [],
  )

  // Telegram's native back button closes the top-most layer.
  useEffect(() => {
    const handler = product
      ? () => setProduct(null)
      : placed
        ? () => setPlaced(null)
        : tab === 'admin' && adminStack.length
          ? nav.back
          : orderId && tab !== 'admin'
            ? () => setOrderId(null)
            : null
    return setBackButton(handler)
  }, [product, placed, orderId, tab, adminStack.length, nav])

  useEffect(() => {
    window.scrollTo({ top: 0 })
  }, [tab, orderId, adminStack.length])

  const openTab = (t: Tab) => {
    setOrderId(null)
    if (t === 'admin' && tab === 'admin') setAdminStack([]) // tap again → admin home
    setTab(t)
  }

  let page
  if (tab === 'admin' && isAdmin) {
    page = <AdminRoot stack={adminStack} nav={nav} />
  } else if (orderId) {
    page = <OrderPage key={orderId} id={orderId} onBack={() => setOrderId(null)} />
  } else if (tab === 'catalog') {
    page = <CatalogPage onOpenProduct={setProduct} />
  } else if (tab === 'cart') {
    page = (
      <CartPage
        onPlaced={(o) => {
          setPlaced(o)
          orders.reload()
        }}
        onBrowse={() => openTab('catalog')}
      />
    )
  } else if (tab === 'profile') {
    page = <ProfilePage ordersCount={orders.data?.length ?? 0} onOpenOrders={() => openTab('orders')} />
  } else {
    page = <OrdersPage onOpen={setOrderId} onBrowse={() => openTab('catalog')} />
  }

  const tabs: Tab[] = isAdmin ? ['catalog', 'cart', 'orders', 'profile', 'admin'] : ['catalog', 'cart', 'orders', 'profile']

  return (
    <>
      <main>{page}</main>
      <TabBar tabs={tabs} active={tab} onChange={openTab} badges={{ cart: cart.count, orders: toPay, admin: adminBadge }} />
      <ProductSheet product={product} onClose={() => setProduct(null)} />
      <OrderPlaced
        order={placed}
        onTrack={(o) => {
          setPlaced(null)
          setTab('orders')
          setOrderId(o.id)
        }}
        onClose={() => {
          setPlaced(null)
          openTab('catalog')
        }}
      />
    </>
  )
}
