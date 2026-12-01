import { useEffect, useMemo, useRef, useState, type CSSProperties } from 'react'
import { ApiError, api } from '../../api/client'
import type { Category, ImportItem } from '../../api/types'
import { Carousel } from '../../components/Carousel'
import { Button, Chips, EmptyState, SearchField, Section, Segmented, Skeleton } from '../../components/Controls'
import { Banner, Field, Input, MoneyInput } from '../../components/Form'
import { IconAlert, IconCheck, IconCheckCircle, IconClose, IconSearch } from '../../components/Icons'
import { PageHeader } from '../../components/PageHeader'
import { Specs } from '../../components/Specs'
import { useToast } from '../../components/Toast'
import { money } from '../../lib/format'
import { haptic, openExternal } from '../../lib/telegram'
import { useAsync } from '../../lib/useAsync'
import p from '../Pages.module.css'
import s from './Admin.module.css'
import {
  MARKUPS,
  cacheResult,
  cachedResult,
  forgetResults,
  markupLabel,
  pickAll,
  pickKey,
  rememberSources,
  resultKey,
  runBulk,
  setImport,
  sourceTitle,
  togglePick,
  unpick,
  useImport,
  withMarkup,
  type Markup,
  type Picked,
} from './importStore'
import type { AdminNav } from './routes'

const PAGE_SIZE = 20

/** Browse a store by section or search; open a product or pick several. */
export function AdminImport({ nav }: { nav: AdminNav }) {
  const st = useImport()
  const sources = useAsync(() => api.admin.importSources().then((list) => (rememberSources(list), list)), [])
  const available = useMemo(() => sources.data?.filter((x) => x.available) ?? [], [sources.data])
  const closed = sources.data?.filter((x) => !x.available) ?? []
  const store = available.find((x) => x.id === st.source) ?? available[0]
  const source = store?.id ?? st.source
  const category = st.category[source] ?? store?.categories?.[0]?.id ?? ''

  // The search box updates the request after a pause in typing.
  const [q, setQ] = useState(st.query.trim())
  useEffect(() => {
    const t = window.setTimeout(() => {
      const next = st.query.trim()
      if (next !== q) {
        setQ(next)
        setImport({ page: 0 })
      }
    }, 500)
    return () => window.clearTimeout(t)
  }, [st.query, q])

  const key = resultKey(source, category, q, st.page)
  const ready = !!store && (!!q || !!category)
  const result = useAsync(
    () => (ready ? api.admin.importSearch(source, { category, q, page: st.page }).then((r) => (cacheResult(key, r), r)) : Promise.resolve(null)),
    [key, ready],
  )
  const data = (result.loading ? cachedResult(key) : undefined) ?? result.data ?? cachedResult(key)
  const items = data?.items ?? []
  const pages = Math.min(Math.ceil((data?.total ?? 0) / PAGE_SIZE), 51)

  // Coming back from a product: return to the same place in the list.
  const restored = useRef(false)
  useEffect(() => {
    if (restored.current || !data || !st.scroll) return
    restored.current = true
    const y = st.scroll
    requestAnimationFrame(() => requestAnimationFrame(() => window.scrollTo({ top: y })))
    setImport({ scroll: 0 })
  }, [data, st.scroll])

  const open = (it: ImportItem) => {
    setImport({ scroll: window.scrollY })
    nav.push({ name: 'importItem', source, id: it.id })
  }
  const picked = new Set(st.picked.map(pickKey))
  const asPicked = (it: ImportItem): Picked => ({ source, id: it.id, name: it.name, image: it.image, price: it.price, old_price: it.old_price })
  const free = items.filter((it) => !it.in_catalog)
  const allPicked = free.length > 0 && free.every((it) => picked.has(pickKey({ source, id: it.id })))

  return (
    <div className={`${p.page} ${p.pushed}`}>
      <PageHeader title="Импорт товаров" subtitle={store ? `${store.title} · ${store.subtitle ?? ''}` : 'Источники'} onBack={nav.back} backLabel="Управление" />
      <div className={p.content}>
        <JobBanner onOpen={() => nav.push({ name: 'importBulk' })} />

        {available.length > 1 && (
          <div className={s.block}>
            <Segmented
              items={available.map((x) => ({ key: x.id, label: x.title }))}
              value={source}
              onChange={(v) => setImport({ source: v, page: 0 })}
            />
            {closed.length > 0 && (
              <p className={s.importNote}>
                Недоступны: {closed.map((x) => x.title).join(', ')} — сайты закрыты защитой от ботов, обходить её мы не будем.
              </p>
            )}
          </div>
        )}

        <div className={s.toolbar}>
          <SearchField value={st.query} onChange={(v) => setImport({ query: v })} />
          {!q && store?.categories && (
            <Chips
              items={store.categories.map((c) => ({ key: c.id, label: c.title, icon: c.icon }))}
              active={category}
              onChange={(c) => setImport((x) => ({ category: { ...x.category, [source]: c }, page: 0 }))}
            />
          )}
          <div className={s.importBar}>
            <span>{data ? `Найдено: ${Math.max(data.total, items.length)}` : ' '}</span>
            {st.selecting && free.length > 0 && (
              <button type="button" onClick={() => (allPicked ? free.forEach((it) => unpick(asPicked(it))) : pickAll(free.map(asPicked)))}>
                {allPicked ? 'Снять на странице' : 'Все на странице'}
              </button>
            )}
            <button type="button" onClick={() => setImport({ selecting: !st.selecting })}>
              {st.selecting ? 'Готово' : 'Выбрать'}
            </button>
          </div>
        </div>

        {sources.error && !sources.data ? (
          <EmptyState
            icon={<IconAlert size={40} />}
            title="Не удалось загрузить"
            text={sources.error.message}
            action={<Button onClick={sources.reload}>Повторить</Button>}
          />
        ) : result.error && !result.loading && !data ? (
          <EmptyState
            icon={<IconAlert size={40} />}
            title="Не удалось загрузить"
            text={result.error.message}
            action={<Button onClick={result.reload}>Повторить</Button>}
          />
        ) : !data ? (
          <div className={p.grid}>
            {[0, 1, 2, 3].map((i) => (
              <Skeleton key={i} className={s.importSkeleton} />
            ))}
          </div>
        ) : items.length === 0 ? (
          <EmptyState icon={<IconSearch size={40} />} title="Ничего не нашлось" text="Попробуйте другой запрос или раздел." />
        ) : (
          <>
            <div className={`${p.grid} ${result.loading ? p.refreshing : ''}`}>
              {items.map((it, i) => (
                <ImportCard
                  key={it.id}
                  item={it}
                  index={i}
                  selecting={st.selecting}
                  selected={picked.has(pickKey({ source, id: it.id }))}
                  onClick={() => {
                    if (!st.selecting) return open(it)
                    if (it.in_catalog) return
                    haptic.select()
                    togglePick(asPicked(it))
                  }}
                />
              ))}
            </div>
            {pages > 1 && (
              <div className={s.pager}>
                <Button variant="gray" className={s.smallBtn} disabled={st.page === 0} onClick={() => setImport({ page: st.page - 1 })}>
                  Назад
                </Button>
                <span>
                  {st.page + 1} из {pages}
                </span>
                <Button variant="gray" className={s.smallBtn} disabled={st.page + 1 >= pages} onClick={() => setImport({ page: st.page + 1 })}>
                  Дальше
                </Button>
              </div>
            )}
          </>
        )}

        {st.picked.length > 0 && !st.job?.running && (
          <div className={s.saveBar}>
            <Button
              onClick={() => {
                setImport({ job: null, scroll: window.scrollY })
                nav.push({ name: 'importBulk' })
              }}
            >
              Добавить выбранные · {st.picked.length}
            </Button>
          </div>
        )}
      </div>
    </div>
  )
}

function ImportCard({
  item,
  index,
  selecting,
  selected,
  onClick,
}: {
  item: ImportItem
  index: number
  selecting: boolean
  selected: boolean
  onClick(): void
}) {
  return (
    <button
      type="button"
      className={s.importCard}
      data-selected={selected || undefined}
      data-dim={(selecting && !!item.in_catalog) || undefined}
      style={{ '--i': index } as CSSProperties}
      onClick={onClick}
    >
      <div className={s.importImg}>
        {item.image && <img src={item.image} alt="" loading="lazy" />}
        {!!item.in_catalog && <span className={s.inCatalog}>В каталоге</span>}
        {selecting && !item.in_catalog && (
          <span className={s.pickMark} data-on={selected || undefined}>
            {selected && <IconCheck size={15} strokeWidth={3} />}
          </span>
        )}
      </div>
      {item.brand && <span className={s.importCardBrand}>{item.brand}</span>}
      <span className={s.importName}>{item.name}</span>
      <span className={s.importPrice}>
        <strong>{money(item.price)}</strong>
        {!!item.old_price && <s>{money(item.old_price)}</s>}
      </span>
    </button>
  )
}

/** Progress of a bulk import, shown while it runs and once it is finished. */
function JobBanner({ onOpen }: { onOpen(): void }) {
  const { job } = useImport()
  if (!job) return null
  if (job.running) {
    return (
      <Banner
        tone="blue"
        title={`Добавляем товары: ${job.done} из ${job.total}`}
        text={<Progress value={job.done} total={job.total} />}
        action={
          <Button variant="secondary" className={s.smallBtn} onClick={onOpen}>
            Подробнее
          </Button>
        }
      />
    )
  }
  return (
    <Banner
      tone={job.failed.length ? 'orange' : 'green'}
      icon={job.failed.length ? <IconAlert size={22} /> : <IconCheckCircle size={22} />}
      title={`Добавлено в каталог: ${job.added} из ${job.total}`}
      text={
        [job.skipped > 0 && `уже были в каталоге: ${job.skipped}`, job.failed.length > 0 && `не добавлены: ${job.failed.length}, они остались выбранными`]
          .filter(Boolean)
          .join(' · ') || undefined
      }
      action={
        <Button variant="secondary" className={s.smallBtn} onClick={() => setImport({ job: null })}>
          Понятно
        </Button>
      }
    />
  )
}

function Progress({ value, total }: { value: number; total: number }) {
  return (
    <span className={s.progress}>
      <span style={{ width: `${total ? (value / total) * 100 : 0}%` }} />
    </span>
  )
}

/** Markup or discount chips, from −10% to +20%. */
function MarkupPicker({ value, onChange }: { value: Markup; onChange(m: Markup): void }) {
  return <Chips items={MARKUPS.map((m) => ({ key: m, label: markupLabel(m) }))} active={value} onChange={(k) => onChange(k as Markup)} />
}

/** Shop category chips plus "create a new one" (preselects «Техника» if there is one). */
function CategoryPicker({ value, onChange }: { value: number | null; onChange(id: number): void }) {
  const toast = useToast()
  const categories = useAsync(() => api.admin.categories(), [])
  const cats = useMemo<Category[]>(() => categories.data ?? [], [categories.data])
  const [title, setTitle] = useState('')

  useEffect(() => {
    if (value || !cats.length) return
    onChange((cats.find((c) => /техник/i.test(c.title)) ?? cats[0]).id)
  }, [cats, value, onChange])

  const create = async () => {
    const t = title.trim()
    if (!t) return
    try {
      const c = await api.admin.saveCategory({ title: t, icon: 'box' })
      setTitle('')
      categories.reload()
      onChange(c.id)
      toast(`Категория «${c.title}» создана`, 'success')
    } catch (e) {
      toast(e instanceof ApiError ? e.message : 'Не удалось создать', 'error')
    }
  }

  return (
    <div className={s.formPad}>
      {cats.length > 0 && (
        <Chips
          items={cats.map((c) => ({ key: String(c.id), label: c.title, icon: c.icon }))}
          active={String(value ?? '')}
          onChange={(k) => onChange(Number(k))}
        />
      )}
      <div className={s.linkRow}>
        <Input value={title} onChange={(e) => setTitle(e.target.value)} placeholder="Новая категория, например «Техника»" maxLength={40} />
        <Button variant="secondary" className={s.smallBtn} onClick={create} disabled={!title.trim()}>
          Создать
        </Button>
      </div>
    </div>
  )
}

const markupFooter = 'Наценка или скидка считается от цены магазина и округляется до рубля.'

/** Product preview: photos, description, characteristics → add to our catalog. */
export function AdminImportItem({ nav, source, id }: { nav: AdminNav; source: string; id: string }) {
  const toast = useToast()
  const preview = useAsync(() => api.admin.importPreview(source, id), [source, id])
  const d = preview.data
  const store = sourceTitle(source)

  const [categoryId, setCategoryId] = useState<number | null>(null)
  const [markup, setMarkup] = useState<Markup>('0')
  const [price, setPrice] = useState(0)
  const [oldPrice, setOldPrice] = useState(0)
  const [busy, setBusy] = useState(false)
  const [addedId, setAddedId] = useState<number | null>(null)

  // Prices follow the store price and the chosen markup.
  useEffect(() => {
    if (!d) return
    setPrice(withMarkup(d.price, Number(markup)))
    setOldPrice(withMarkup(d.old_price, Number(markup)))
  }, [d, markup])

  const add = async () => {
    if (!d || !categoryId) return
    setBusy(true)
    try {
      const created = await api.admin.importProduct(source, d.id, { category_id: categoryId, price, old_price: oldPrice })
      haptic.notify('success')
      toast('Товар добавлен в каталог', 'success')
      setAddedId(created.id)
      unpick({ source, id: d.id, name: d.name, price: d.price, old_price: d.old_price })
      forgetResults()
    } catch (e) {
      haptic.notify('error')
      toast(e instanceof ApiError ? e.message : 'Не удалось добавить', 'error')
    } finally {
      setBusy(false)
    }
  }

  const inCatalog = addedId ?? d?.in_catalog

  return (
    <div className={`${p.page} ${p.pushed}`}>
      <PageHeader title="Товар" subtitle={store} onBack={nav.back} backLabel="Импорт" />
      <div className={p.content}>
        {preview.error && !d ? (
          <EmptyState
            icon={<IconAlert size={40} />}
            title="Не удалось загрузить"
            text={preview.error.message}
            action={<Button onClick={preview.reload}>Повторить</Button>}
          />
        ) : !d ? (
          <Skeleton className={s.importPreviewSkeleton} />
        ) : (
          <>
            {d.images.length > 0 && <Carousel images={d.images} className={s.block} />}

            <div className={s.importHead}>
              {d.brand && <span className={s.importBrand}>{d.brand}</span>}
              <h2>{d.name}</h2>
              <span className={s.importStore}>
                На сайте {store}: <strong>{money(d.price)}</strong>
                {!!d.old_price && <s>{money(d.old_price)}</s>}
                <button type="button" onClick={() => openExternal(d.url)}>
                  Открыть на сайте
                </button>
              </span>
            </div>

            {inCatalog ? (
              <Banner
                tone="green"
                icon={<IconCheckCircle size={22} />}
                title="Товар уже в вашем каталоге"
                action={
                  <Button variant="primary" className={s.smallBtn} onClick={() => nav.push({ name: 'product', id: inCatalog })}>
                    Открыть товар
                  </Button>
                }
              />
            ) : (
              <>
                <Section title="Ваша цена" footer={`${markupFooter} Цену можно поправить вручную.`}>
                  <div className={s.formPad}>
                    <MarkupPicker value={markup} onChange={setMarkup} />
                  </div>
                  <Field label="Цена">
                    <MoneyInput value={price} onChange={setPrice} />
                  </Field>
                  <Field label="Старая цена (зачёркнутая)">
                    <MoneyInput value={oldPrice} onChange={setOldPrice} placeholder="без скидки" />
                  </Field>
                </Section>

                <Section title="Категория в магазине">
                  <CategoryPicker value={categoryId} onChange={setCategoryId} />
                </Section>

                <div className={s.saveBar}>
                  <Button onClick={add} loading={busy} disabled={!categoryId || price <= 0}>
                    Добавить в каталог · {money(price)}
                  </Button>
                </div>
              </>
            )}

            {d.description && (
              <Section title="Описание">
                <p className={s.importDesc}>{d.description}</p>
              </Section>
            )}

            {d.specs.length > 0 && (
              <Section title="Характеристики">
                <div className={s.formPad}>
                  <Specs groups={d.specs} preview={3} />
                </div>
              </Section>
            )}
          </>
        )}
      </div>
    </div>
  )
}

/** Add all picked products at once with one markup and category. */
export function AdminImportBulk({ nav }: { nav: AdminNav }) {
  const { picked, job } = useImport()
  const [categoryId, setCategoryId] = useState<number | null>(null)
  const [markup, setMarkup] = useState<Markup>('0')
  const finished = job && !job.running

  const start = () => {
    if (!categoryId) return
    haptic.impact('medium')
    void runBulk(picked, categoryId, Number(markup))
  }

  const close = () => {
    if (finished) setImport({ job: null })
    nav.back()
  }

  return (
    <div className={`${p.page} ${p.pushed}`}>
      <PageHeader
        title="Добавить в каталог"
        subtitle={job ? `${job.total} ${plural(job.total)}` : `${picked.length} ${plural(picked.length)}`}
        onBack={close}
        backLabel="Импорт"
      />
      <div className={p.content}>
        {job ? (
          <>
            <Section
              title={job.running ? 'Добавляем…' : 'Готово'}
              footer={job.running ? 'Можно вернуться к списку — добавление продолжится.' : undefined}
            >
              <div className={s.formPad}>
                <div className={s.jobStats}>
                  <strong>
                    {job.done} из {job.total}
                  </strong>
                  <span>
                    добавлено {job.added}
                    {job.skipped > 0 && ` · уже были ${job.skipped}`}
                    {job.failed.length > 0 && ` · ошибок ${job.failed.length}`}
                  </span>
                </div>
                <Progress value={job.done} total={job.total} />
              </div>
            </Section>
            {job.failed.length > 0 && (
              <Section title="Не добавлены" footer="Эти товары остались выбранными — можно попробовать ещё раз.">
                {job.failed.map((f, i) => (
                  <div key={i} className={s.bulkRow}>
                    <span className={s.bulkText}>
                      <strong>{f.name}</strong>
                      <span>{f.error}</span>
                    </span>
                  </div>
                ))}
              </Section>
            )}
            {finished && (
              <div className={s.saveBar}>
                <Button onClick={close}>Готово</Button>
              </div>
            )}
          </>
        ) : picked.length === 0 ? (
          <EmptyState icon={<IconSearch size={40} />} title="Ничего не выбрано" text="Вернитесь к списку и отметьте товары." />
        ) : (
          <>
            <Section title="Товары">
              {picked.map((it) => (
                <div key={pickKey(it)} className={s.bulkRow}>
                  <span className={s.bulkImg}>{it.image && <img src={it.image} alt="" loading="lazy" />}</span>
                  <span className={s.bulkText}>
                    <strong>{it.name}</strong>
                    <span>
                      {sourceTitle(it.source)} · {money(it.price)} → <b>{money(withMarkup(it.price, Number(markup)))}</b>
                    </span>
                  </span>
                  <button type="button" className={s.bulkRemove} aria-label="Убрать" onClick={() => unpick(it)}>
                    <IconClose size={16} />
                  </button>
                </div>
              ))}
            </Section>

            <Section title="Ваша цена" footer={`${markupFooter} Берётся свежая цена магазина на момент добавления.`}>
              <div className={s.formPad}>
                <MarkupPicker value={markup} onChange={setMarkup} />
              </div>
            </Section>

            <Section title="Категория в магазине">
              <CategoryPicker value={categoryId} onChange={setCategoryId} />
            </Section>

            <div className={s.saveBar}>
              <Button onClick={start} disabled={!categoryId}>
                Добавить {picked.length} {plural(picked.length)}
              </Button>
            </div>
          </>
        )}
      </div>
    </div>
  )
}

function plural(n: number) {
  const m10 = n % 10
  const m100 = n % 100
  if (m10 === 1 && m100 !== 11) return 'товар'
  if (m10 >= 2 && m10 <= 4 && (m100 < 12 || m100 > 14)) return 'товара'
  return 'товаров'
}
