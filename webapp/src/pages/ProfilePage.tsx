import { useState } from 'react'
import { Button, Section, Skeleton } from '../components/Controls'
import { DeliveryCard, DeliveryForm } from '../components/DeliveryForm'
import { Banner, ListRow } from '../components/Form'
import { IconAlert, IconBox, IconPin, IconUser } from '../components/Icons'
import { PageHeader } from '../components/PageHeader'
import { user } from '../lib/telegram'
import { useApp } from '../store/app'
import { reloadProfile, useProfile } from '../store/profile'
import s from './Pages.module.css'

interface Props {
  ordersCount: number
  onOpenOrders(): void
}

/** The customer's profile: who they are and where to deliver orders. */
export function ProfilePage({ ordersCount, onOpenOrders }: Props) {
  const { me } = useApp()
  const { profile, loading, error } = useProfile()
  const [editing, setEditing] = useState(false)

  const first = user?.first_name ?? me?.first_name ?? 'Покупатель'
  const last = user?.last_name ?? me?.last_name ?? ''
  const username = user?.username ?? me?.username
  const initials = `${first[0] ?? ''}${last[0] ?? ''}`.toUpperCase()
  const photo = user?.photo_url ?? me?.photo_url
  const complete = !!profile?.complete

  return (
    <div className={s.page}>
      <PageHeader title="Профиль" />
      <div className={s.content}>
        <div className={s.profileHero}>
          <span className={s.avatar}>{photo ? <img src={photo} alt="" /> : initials || <IconUser size={34} />}</span>
          <div className={s.profileName}>
            <strong>{[first, last].filter(Boolean).join(' ')}</strong>
            {username && <span>@{username}</span>}
          </div>
        </div>

        {!profile && loading ? (
          <Skeleton className={s.profileSkeleton} />
        ) : !profile && error ? (
          <Banner
            tone="red"
            icon={<IconAlert size={22} />}
            title="Не удалось загрузить профиль"
            text={error}
            action={
              <Button variant="secondary" onClick={() => void reloadProfile()}>
                Повторить
              </Button>
            }
          />
        ) : editing || !complete ? (
          <>
            {!complete && (
              <Banner
                tone="blue"
                icon={<IconPin size={22} />}
                title="Заполните данные для доставки"
                text="Это нужно один раз: без получателя и адреса заказ оформить не получится."
              />
            )}
            <DeliveryForm
              initial={profile}
              submitLabel={complete ? 'Сохранить изменения' : 'Сохранить'}
              onSaved={() => setEditing(false)}
            />
            {editing && (
              <Button variant="plain" onClick={() => setEditing(false)}>
                Отмена
              </Button>
            )}
          </>
        ) : (
          profile && (
            <Section
              title="Данные для доставки"
              footer="Подставляются в каждый новый заказ. Изменения не затронут уже оформленные заказы."
            >
              <DeliveryCard delivery={profile} />
              <div className={s.profileActions}>
                <Button variant="secondary" onClick={() => setEditing(true)}>
                  Изменить
                </Button>
              </div>
            </Section>
          )
        )}

        <Section title="Покупки">
          <ListRow
            icon={<IconBox size={18} />}
            tint="var(--accent)"
            title="Мои заказы"
            value={ordersCount > 0 ? ordersCount : undefined}
            onClick={onOpenOrders}
          />
        </Section>
      </div>
    </div>
  )
}
