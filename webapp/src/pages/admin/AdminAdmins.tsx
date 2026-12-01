import { useState } from 'react'
import { ApiError, api } from '../../api/client'
import { Button, Section, Skeleton } from '../../components/Controls'
import { Field, Input, ListRow } from '../../components/Form'
import { IconShield, IconUser } from '../../components/Icons'
import { PageHeader } from '../../components/PageHeader'
import { useToast } from '../../components/Toast'
import { confirm, haptic } from '../../lib/telegram'
import { useAsync } from '../../lib/useAsync'
import { useApp } from '../../store/app'
import p from '../Pages.module.css'
import s from './Admin.module.css'
import type { AdminNav } from './routes'

export function AdminAdmins({ nav }: { nav: AdminNav }) {
  const toast = useToast()
  const { me } = useApp()
  const list = useAsync(() => api.admin.admins(), [])
  const [newId, setNewId] = useState('')
  const [busy, setBusy] = useState(false)

  const add = async () => {
    const id = Number(newId.trim())
    if (!Number.isInteger(id) || id <= 0) {
      toast('Введите числовой Telegram ID', 'error')
      return
    }
    setBusy(true)
    try {
      list.setData(await api.admin.addAdmin(id))
      setNewId('')
      haptic.notify('success')
      toast('Администратор добавлен', 'success')
    } catch (e) {
      toast(e instanceof ApiError ? e.message : 'Не получилось', 'error')
    } finally {
      setBusy(false)
    }
  }

  const remove = async (id: number, name: string) => {
    if (!(await confirm(`Убрать доступ у ${name}?`))) return
    try {
      list.setData(await api.admin.removeAdmin(id))
      toast('Доступ убран', 'success')
    } catch (e) {
      toast(e instanceof ApiError ? e.message : 'Не получилось', 'error')
    }
  }

  return (
    <div className={`${p.page} ${p.pushed}`}>
      <PageHeader title="Администраторы" onBack={nav.back} backLabel="Управление" />
      <div className={p.content}>
        {me && (
          <Section title="Вы">
            <ListRow icon={<IconUser size={18} />} tint="var(--accent)" title={me.first_name} subtitle={`Ваш Telegram ID: ${me.id}`} />
          </Section>
        )}

        {!list.data ? (
          <Skeleton className={p.orderSkeleton} />
        ) : (
          <Section title="С доступом к управлению" footer="Администраторы видят вкладку «Управление»: заказы, каталог, статистику и настройки.">
            {list.data.owners.map((id) => (
              <ListRow key={`o${id}`} icon={<IconShield size={18} />} tint="#8e8e93" title={`ID ${id}`} subtitle="Владелец (из настроек сервера)" />
            ))}
            {list.data.admins.map((a) => {
              const name = a.first_name || (a.username ? `@${a.username}` : `ID ${a.user_id}`)
              return (
                <div key={a.user_id} className={s.chatRow}>
                  <span className={s.chatInfo}>
                    <strong>{name}</strong>
                    <span>
                      {a.username ? `@${a.username} · ` : ''}ID {a.user_id}
                    </span>
                  </span>
                  {a.user_id !== me?.id && (
                    <Button variant="destructive" className={s.smallBtn} onClick={() => remove(a.user_id, name)}>
                      Убрать
                    </Button>
                  )}
                </div>
              )
            })}
          </Section>
        )}

        <Section title="Добавить" footer="Узнать свой ID человек может у @userinfobot. Чтобы бот мог ему писать, он должен один раз нажать /start в боте.">
          <Field label="Telegram ID">
            <Input inputMode="numeric" placeholder="Например, 123456789" value={newId} onChange={(e) => setNewId(e.target.value.replace(/\D/g, ''))} />
          </Field>
          <div className={s.actions}>
            <Button onClick={add} loading={busy} disabled={!newId}>
              Добавить администратора
            </Button>
          </div>
        </Section>
      </div>
    </div>
  )
}
