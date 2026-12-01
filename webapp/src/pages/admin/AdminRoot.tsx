import { AdminAdmins } from './AdminAdmins'
import { AdminCategories } from './AdminCategories'
import { AdminChat } from './AdminChat'
import { AdminHome } from './AdminHome'
import { AdminImport, AdminImportBulk, AdminImportItem } from './AdminImport'
import { AdminPromoBatch, AdminPromoEdit, AdminPromos } from './AdminPromos'
import { AdminOrder } from './AdminOrder'
import { AdminOrders } from './AdminOrders'
import { AdminProductEdit } from './AdminProductEdit'
import { AdminProducts } from './AdminProducts'
import { AdminSettings } from './AdminSettings'
import type { AdminNav, AdminRoute } from './routes'

/** Renders the top screen of the admin navigation stack. */
export function AdminRoot({ stack, nav }: { stack: AdminRoute[]; nav: AdminNav }) {
  const route = stack[stack.length - 1]
  if (!route) return <AdminHome nav={nav} />

  const key = JSON.stringify(route)
  switch (route.name) {
    case 'orders':
      return <AdminOrders key={key} nav={nav} initial={route.filter ?? 'action'} />
    case 'order':
      return <AdminOrder key={key} nav={nav} id={route.id} />
    case 'products':
      return <AdminProducts key={key} nav={nav} />
    case 'product':
      return <AdminProductEdit key={key} nav={nav} id={route.id} />
    case 'categories':
      return <AdminCategories key={key} nav={nav} />
    case 'chat':
      return <AdminChat key={key} nav={nav} />
    case 'admins':
      return <AdminAdmins key={key} nav={nav} />
    case 'settings':
      return <AdminSettings key={key} nav={nav} />
    case 'import':
      return <AdminImport key={key} nav={nav} />
    case 'importItem':
      return <AdminImportItem key={key} nav={nav} source={route.source} id={route.id} />
    case 'importBulk':
      return <AdminImportBulk key={key} nav={nav} />
    case 'promos':
      return <AdminPromos key={key} nav={nav} />
    case 'promo':
      return <AdminPromoEdit key={key} nav={nav} id={route.id} />
    case 'promoBatch':
      return <AdminPromoBatch key={key} nav={nav} batch={route.batch} />
  }
}
