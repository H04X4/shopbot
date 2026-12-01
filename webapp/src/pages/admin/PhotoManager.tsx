import { useState } from 'react'
import { ApiError, api } from '../../api/client'
import { Button } from '../../components/Controls'
import { Input } from '../../components/Form'
import { IconClose, IconPlus } from '../../components/Icons'
import { useToast } from '../../components/Toast'
import { compressPhoto } from '../../lib/photos'
import { haptic } from '../../lib/telegram'
import s from './Admin.module.css'

const MAX_PHOTOS = 12

/** Upload several photos, pick the main one, remove or add by link. */
export function PhotoManager({ images, onChange }: { images: string[]; onChange(images: string[]): void }) {
  const toast = useToast()
  const [progress, setProgress] = useState<string | null>(null)
  const [link, setLink] = useState('')

  const upload = async (files: FileList | null) => {
    if (!files?.length) return
    const list = Array.from(files).slice(0, MAX_PHOTOS - images.length)
    if (list.length < files.length) toast(`Можно не больше ${MAX_PHOTOS} фото`, 'error')
    let next = [...images]
    for (let i = 0; i < list.length; i++) {
      setProgress(`Загружаем ${i + 1} из ${list.length}…`)
      try {
        const { url } = await api.admin.uploadPhoto(await compressPhoto(list[i]))
        next = [...next, url]
        onChange(next)
      } catch (e) {
        toast(e instanceof ApiError ? e.message : 'Не удалось загрузить фото', 'error')
      }
    }
    setProgress(null)
    haptic.notify('success')
  }

  const makeMain = (i: number) => {
    haptic.select()
    onChange([images[i], ...images.filter((_, j) => j !== i)])
  }

  const remove = (i: number) => {
    haptic.impact('light')
    onChange(images.filter((_, j) => j !== i))
  }

  const addLink = () => {
    const url = link.trim()
    if (!/^https?:\/\/\S+$/.test(url)) {
      toast('Нужна ссылка вида https://…', 'error')
      return
    }
    onChange([...images, url])
    setLink('')
  }

  return (
    <div className={s.photos}>
      <div className={s.photoGrid}>
        {images.map((src, i) => (
          <div key={src + i} className={s.photo}>
            <button type="button" className={s.photoImg} onClick={() => i > 0 && makeMain(i)} aria-label="Сделать главным">
              <img src={src} alt="" loading="lazy" />
            </button>
            {i === 0 && <span className={s.mainBadge}>Главное</span>}
            <button type="button" className={s.photoRemove} onClick={() => remove(i)} aria-label="Удалить фото">
              <IconClose size={12} strokeWidth={3} />
            </button>
          </div>
        ))}
        {images.length < MAX_PHOTOS && (
          <label className={s.addPhoto}>
            <input type="file" accept="image/*" multiple hidden onChange={(e) => upload(e.target.files)} disabled={!!progress} />
            <IconPlus size={22} strokeWidth={2.2} />
            <span>{progress ? '…' : 'Добавить'}</span>
          </label>
        )}
      </div>
      <p className={s.photoHint}>
        {progress ?? 'Можно выбрать сразу несколько. Нажмите на фото, чтобы сделать его главным.'}
      </p>
      <div className={s.linkRow}>
        <Input value={link} onChange={(e) => setLink(e.target.value)} placeholder="Или вставьте ссылку на фото" inputMode="url" />
        <Button variant="secondary" className={s.smallBtn} onClick={addLink} disabled={!link.trim()}>
          Добавить
        </Button>
      </div>
    </div>
  )
}
