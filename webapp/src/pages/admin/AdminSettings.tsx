import { useEffect, useState } from 'react'
import { ApiError, api } from '../../api/client'
import { Button, Section, Skeleton } from '../../components/Controls'
import { ListRow, TextArea } from '../../components/Form'
import { IconLink } from '../../components/Icons'
import { PageHeader } from '../../components/PageHeader'
import { Stepper } from '../../components/Stepper'
import { useToast } from '../../components/Toast'
import { haptic } from '../../lib/telegram'
import { useAsync } from '../../lib/useAsync'
import p from '../Pages.module.css'
import s from './Admin.module.css'
import type { AdminNav } from './routes'

export function AdminSettings({ nav }: { nav: AdminNav }) {
  const toast = useToast()
  const settings = useAsync(() => api.admin.settings(), [])
  const [minutes, setMinutes] = useState(15)
  const [requisites, setRequisites] = useState('')
  const [saving, setSaving] = useState(false)

  useEffect(() => {
    if (settings.data) {
      setMinutes(settings.data.payment_minutes)
      setRequisites(settings.data.default_requisites)
    }
  }, [settings.data])

  const save = async () => {
    setSaving(true)
    try {
      settings.setData(await api.admin.saveSettings({ payment_minutes: minutes, default_requisites: requisites }))
      haptic.notify('success')
      toast('Настройки сохранены', 'success')
    } catch (e) {
      toast(e instanceof ApiError ? e.message : 'Не удалось сохранить', 'error')
    } finally {
      setSaving(false)
    }
  }

  const shopLink = settings.data?.bot_username ? `https://t.me/${settings.data.bot_username}` : ''

  return (
    <div className={`${p.page} ${p.pushed}`}>
      <PageHeader title="Оплата" onBack={nav.back} backLabel="Управление" />
      <div className={p.content}>
        {!settings.data ? (
          <Skeleton className={p.heroSkeleton} />
        ) : (
          <>
            <Section
              title="Время на оплату"
              footer="После отправки реквизитов покупатель должен оплатить и прислать чек за это время, иначе заказ отменится автоматически."
            >
              <div className={s.minutesRow}>
                <span>
                  <strong>{minutes}</strong> мин.
                </span>
                <Stepper value={minutes} min={1} max={1440} onChange={setMinutes} />
              </div>
              <div className={s.presets}>
                {[10, 15, 30, 60].map((m) => (
                  <button key={m} type="button" className={s.badgeChip} data-active={minutes === m} onClick={() => setMinutes(m)}>
                    {m} мин
                  </button>
                ))}
              </div>
            </Section>

            <Section
              title="Реквизиты по умолчанию"
              footer="Подставляются одной кнопкой — в карточке заказа здесь и в чате для заказов."
            >
              <div className={s.formPad}>
                <TextArea
                  rows={4}
                  placeholder={'Например:\nСбербанк 2202 2000 0000 0000\nПолучатель: Иван И.'}
                  value={requisites}
                  onChange={(e) => setRequisites(e.target.value)}
                />
              </div>
            </Section>

            <div className={s.block}>
              <Button onClick={save} loading={saving}>
                Сохранить
              </Button>
            </div>

            {shopLink && (
              <Section title="Ссылка на магазин" footer="Отправьте её покупателям или добавьте в описание канала.">
                <ListRow
                  icon={<IconLink size={18} />}
                  tint="var(--accent)"
                  title={shopLink.replace('https://', '')}
                  onClick={async () => {
                    try {
                      await navigator.clipboard.writeText(shopLink)
                      toast('Ссылка скопирована', 'success')
                    } catch {
                      toast(shopLink)
                    }
                  }}
                />
              </Section>
            )}
          </>
        )}
      </div>
    </div>
  )
}
