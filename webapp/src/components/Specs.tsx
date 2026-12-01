import { useState } from 'react'
import type { SpecGroup } from '../api/types'
import s from './Specs.module.css'

/** Product characteristics grouped like on marketplaces. */
export function Specs({ groups, preview = 2 }: { groups: SpecGroup[]; preview?: number }) {
  const [all, setAll] = useState(false)
  if (!groups.length) return null
  const shown = all ? groups : groups.slice(0, preview)

  return (
    <div className={s.specs}>
      {shown.map((g) => (
        <div key={g.name} className={s.group}>
          <h4 className={s.groupName}>{g.name}</h4>
          {g.items.map((it) => (
            <div key={it.name} className={s.row}>
              <span className={s.name}>{it.name}</span>
              <span className={s.value}>{it.value}</span>
            </div>
          ))}
        </div>
      ))}
      {groups.length > preview && (
        <button type="button" className={s.more} onClick={() => setAll(!all)}>
          {all ? 'Свернуть' : 'Все характеристики'}
        </button>
      )}
    </div>
  )
}
