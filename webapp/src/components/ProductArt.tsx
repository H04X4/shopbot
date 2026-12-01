import type { CSSProperties } from 'react'
import { ProductIcon } from './ProductIcons'
import s from './ProductArt.module.css'

interface Props {
  icon?: string
  imageUrl?: string
  gradient?: string[]
  size: 'card' | 'sheet' | 'thumb' | 'mini'
  dim?: boolean
  className?: string
}

const FALLBACK = ['#ECEEF1', '#DADEE4']

/** Product "photo": a real image, or a tinted tile with a line icon. */
export function ProductArt({ icon, imageUrl, gradient, size, dim, className }: Props) {
  const [c1, c2] = gradient && gradient.length >= 2 ? gradient : FALLBACK
  const style = { '--c1': c1, '--c2': c2 } as CSSProperties
  return (
    <div className={`${s.art} ${s[size]} ${dim ? s.dim : ''} ${className ?? ''}`} style={style}>
      {imageUrl ? (
        <img className={s.img} src={imageUrl} alt="" loading="lazy" />
      ) : (
        <ProductIcon name={icon} className={s.icon} size="100%" />
      )}
    </div>
  )
}
