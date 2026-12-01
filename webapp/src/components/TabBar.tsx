import type { ComponentType, CSSProperties } from 'react'
import { haptic } from '../lib/telegram'
import { IconBag, IconBox, IconChart, IconGrid, IconUser } from './Icons'
import s from './TabBar.module.css'

export type Tab = 'catalog' | 'cart' | 'orders' | 'profile' | 'admin'

const ALL: Record<Tab, { label: string; Icon: ComponentType<{ size?: number }> }> = {
  catalog: { label: 'Каталог', Icon: IconGrid },
  cart: { label: 'Корзина', Icon: IconBag },
  orders: { label: 'Заказы', Icon: IconBox },
  profile: { label: 'Профиль', Icon: IconUser },
  admin: { label: 'Управление', Icon: IconChart },
}

interface Props {
  tabs: Tab[]
  active: Tab
  onChange(tab: Tab): void
  badges: Partial<Record<Tab, number>>
}

/** Floating "liquid glass" tab bar. */
export function TabBar({ tabs, active, onChange, badges }: Props) {
  const index = Math.max(0, tabs.indexOf(active))
  return (
    <div className={s.wrap}>
      <nav className={s.bar} aria-label="Разделы" style={{ '--n': tabs.length } as CSSProperties}>
        <span className={s.indicator} style={{ transform: `translateX(${index * 100}%)` }} />
        {tabs.map((key) => {
          const { label, Icon } = ALL[key]
          const badge = badges[key] ?? 0
          return (
            <button
              key={key}
              type="button"
              className={s.item}
              data-active={key === active}
              aria-current={key === active ? 'page' : undefined}
              onClick={() => {
                if (key !== active) haptic.select()
                onChange(key)
              }}
            >
              <span className={s.icon}>
                <Icon size={24} />
                {badge > 0 && (
                  <span key={badge} className={s.badge}>
                    {badge > 99 ? '99+' : badge}
                  </span>
                )}
              </span>
              <span className={s.label}>{label}</span>
            </button>
          )
        })}
      </nav>
    </div>
  )
}
