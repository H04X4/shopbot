import { useRef, useState } from 'react'
import s from './Carousel.module.css'

/** Swipeable photo gallery with page dots. */
export function Carousel({ images, className }: { images: string[]; className?: string }) {
  const track = useRef<HTMLDivElement>(null)
  const [index, setIndex] = useState(0)

  const go = (i: number) => {
    const el = track.current
    if (el) el.scrollTo({ left: i * el.clientWidth, behavior: 'smooth' })
  }

  return (
    <div className={`${s.wrap} ${className ?? ''}`} data-no-drag>
      <div
        ref={track}
        className={s.track}
        onScroll={(e) => {
          const el = e.currentTarget
          setIndex(Math.round(el.scrollLeft / Math.max(1, el.clientWidth)))
        }}
      >
        {images.map((src, i) => (
          <div key={src + i} className={s.slide}>
            <img src={src} alt="" loading={i === 0 ? 'eager' : 'lazy'} draggable={false} />
          </div>
        ))}
      </div>
      {images.length > 1 && (
        <>
          <span className={s.counter}>
            {index + 1} / {images.length}
          </span>
          <div className={s.dots}>
            {images.map((src, i) => (
              <button
                key={src + i}
                type="button"
                className={s.dot}
                data-active={i === index}
                onClick={() => go(i)}
                aria-label={`Фото ${i + 1}`}
              />
            ))}
          </div>
        </>
      )}
    </div>
  )
}
