import { useState } from 'react'
import { ApiError, api } from '../../api/client'
import { Button, Section, Skeleton } from '../../components/Controls'
import { Banner, ListRow } from '../../components/Form'
import { IconAlert, IconCheckCircle, IconSend, IconUser, IconUsers } from '../../components/Icons'
import { PageHeader } from '../../components/PageHeader'
import { useToast } from '../../components/Toast'
import { confirm, haptic, openTelegramLink } from '../../lib/telegram'
import { useAsync } from '../../lib/useAsync'
import { useApp } from '../../store/app'
import p from '../Pages.module.css'
import s from './Admin.module.css'
import type { AdminNav } from './routes'

const RIGHTS = 'change_info+delete_messages+pin_messages+invite_users+manage_topics'

export function AdminChat({ nav }: { nav: AdminNav }) {
  const toast = useToast()
  const { me, config } = useApp()
  const state = useAsync(() => api.admin.chat(), [], { interval: 5000 })
  const [busy, setBusy] = useState<number | null>(null)
  const cur = state.data?.connected

  const connect = async (chatId: number) => {
    setBusy(chatId)
    try {
      state.setData(await api.admin.connectChat(chatId))
      haptic.notify('success')
      toast('Чат подключён', 'success')
    } catch (e) {
      haptic.notify('error')
      toast(e instanceof ApiError ? e.message : 'Не получилось подключить', 'error')
    } finally {
      setBusy(null)
    }
  }

  const disconnect = async () => {
    if (!(await confirm('Отключить чат? Новые заказы перестанут туда приходить.'))) return
    state.setData(await api.admin.disconnectChat())
    toast('Чат отключён', 'success')
  }

  const addToGroup = () => {
    if (!config.bot_username) return
    openTelegramLink(`https://t.me/${config.bot_username}?startgroup=connect&admin=${RIGHTS}`)
  }

  const candidates = (state.data?.candidates ?? []).filter((c) => c.chat_id !== cur?.chat_id)

  return (
    <div className={`${p.page} ${p.pushed}`}>
      <PageHeader title="Чат для заказов" onBack={nav.back} backLabel="Управление" />
      <div className={p.content}>
        {!state.data ? (
          <Skeleton className={p.heroSkeleton} />
        ) : cur ? (
          <Section
            title="Подключён"
            footer={
              cur.is_forum
                ? 'У каждого покупателя будет своя тема: пишите в неё — сообщение уйдёт покупателю. Отвечать может любой участник группы.'
                : cur.type === 'private'
                  ? 'Заказы приходят вам в личные сообщения от бота. Чтобы отвечали несколько человек, подключите группу.'
                  : 'Отвечать покупателям может любой участник группы. Совет: включите в группе «Темы» — тогда у каждого покупателя будет отдельная тема.'
            }
          >
            <ListRow
              icon={cur.type === 'private' ? <IconUser size={18} /> : <IconUsers size={18} />}
              tint="var(--green)"
              title={cur.title || `Чат ${cur.chat_id}`}
              subtitle={cur.type === 'private' ? 'Личные сообщения' : cur.is_forum ? 'Группа с темами' : 'Группа'}
            />
            {cur.type !== 'private' && (
              <>
                <Check ok={cur.bot_is_admin} text="Бот — администратор группы" />
                {cur.is_forum && <Check ok={cur.can_manage_topics} text="Есть право «Управление темами»" />}
              </>
            )}
            <div className={s.actions}>
              <Button variant="destructive" onClick={disconnect}>
                Отключить чат
              </Button>
            </div>
          </Section>
        ) : (
          <Banner
            tone="orange"
            icon={<IconAlert size={22} />}
            title="Чат не подключён"
            text="Новые заказы, чеки и сообщения покупателей будут приходить в подключённую группу."
          />
        )}

        <Section
          title="Подключить группу"
          footer="1. Создайте группу в Telegram и включите в её настройках «Темы». 2. Нажмите кнопку и выберите группу — бот попросит права администратора. 3. Группа подключится автоматически."
        >
          <div className={s.actions}>
            <Button onClick={addToGroup} disabled={!config.bot_username}>
              <IconSend size={18} />
              Добавить бота в группу
            </Button>
          </div>
        </Section>

        {candidates.length > 0 && (
          <Section title="Группы с ботом">
            {candidates.map((c) => (
              <div key={c.chat_id} className={s.chatRow}>
                <span className={s.chatInfo}>
                  <strong>{c.title || c.chat_id}</strong>
                  <span>
                    {c.bot_status === 'administrator' ? 'Бот — администратор' : 'Бот без прав администратора'}
                    {c.is_forum ? ' · темы' : ''}
                  </span>
                </span>
                <Button variant="secondary" className={s.smallBtn} loading={busy === c.chat_id} onClick={() => connect(c.chat_id)}>
                  Подключить
                </Button>
              </div>
            ))}
          </Section>
        )}

        {me && cur?.chat_id !== me.id && (
          <Section title="Без группы" footer="Заказы будут приходить вам в личные сообщения от бота. Удобно, если вы работаете один.">
            <div className={s.chatRow}>
              <span className={s.chatInfo}>
                <strong>Личные сообщения</strong>
                <span>{me.username ? `@${me.username}` : `ID ${me.id}`}</span>
              </span>
              <Button variant="secondary" className={s.smallBtn} loading={busy === me.id} onClick={() => connect(me.id)}>
                Подключить
              </Button>
            </div>
          </Section>
        )}
      </div>
    </div>
  )
}

function Check({ ok, text }: { ok: boolean; text: string }) {
  return (
    <div className={`${s.check} ${ok ? s.checkOk : s.checkBad}`}>
      {ok ? <IconCheckCircle size={18} /> : <IconAlert size={18} />}
      <span>{ok ? text : `Нет: ${text.toLowerCase()}`}</span>
    </div>
  )
}
